package levels

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(filepath.Base(p)), 0644); err != nil {
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestAddFilesAndFolders(t *testing.T) {
	src, dest := t.TempDir(), t.TempDir()
	write(t, filepath.Join(src, "a.lvl"))
	write(t, filepath.Join(src, "dir", "b.lvl"))
	write(t, filepath.Join(src, "dir", "notes.txt"))
	write(t, filepath.Join(src, "dir", "sub", "c.lvl"))

	res := Add(dest, []string{filepath.Join(src, "a.lvl"), filepath.Join(src, "dir")}, false)
	if len(res.Added) != 2 || len(res.Errors) != 0 {
		t.Fatalf("unexpected result %+v", res)
	}
	if !exists(filepath.Join(dest, "a.lvl")) || !exists(filepath.Join(dest, "b.lvl")) {
		t.Fatal("expected files missing")
	}
	if exists(filepath.Join(dest, "c.lvl")) || exists(filepath.Join(dest, "notes.txt")) {
		t.Fatal("subfolder or non-level file copied")
	}

	res = Add(dest, []string{filepath.Join(src, "dir")}, true)
	if len(res.Added) != 1 || len(res.Skipped) != 1 || !exists(filepath.Join(dest, "c.lvl")) {
		t.Fatalf("recursive: %+v", res)
	}
}

func TestDuplicatesAndErrors(t *testing.T) {
	src, dest := t.TempDir(), t.TempDir()
	write(t, filepath.Join(src, "a", "x.lvl"))
	write(t, filepath.Join(src, "b", "x.lvl"))
	write(t, filepath.Join(src, "readme.md"))
	ok := filepath.Join(src, "a", "x.lvl")

	res := Add(dest, []string{
		ok, filepath.Join(src, "b", "x.lvl"), ok,
		filepath.Join(src, "readme.md"), filepath.Join(src, "missing.lvl"),
	}, false)
	if len(res.Added) != 1 || len(res.Skipped) != 2 || len(res.Errors) != 2 {
		t.Fatalf("unexpected result %+v", res)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "x.lvl")); string(b) != "x.lvl" {
		t.Fatal("content wrong")
	}
}
