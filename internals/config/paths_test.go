package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacy(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, LegacyConfigFileName)
	if err := os.WriteFile(legacy, []byte("Timeout: 5\n"), 0644); err != nil {
		t.Fatal(err)
	}
	moved, err := MigrateLegacy(dir)
	if err != nil || !moved {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatal("legacy file still present")
	}
	p, err := ActiveConfigPath(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(p); string(got) != "Timeout: 5\n" {
		t.Fatalf("content %q", got)
	}
	if name, _ := ActiveBenchmark(dir); name != DefaultBenchmark {
		t.Fatalf("active %q", name)
	}
}

func TestMigrateLegacyDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(BenchmarkDir(dir, DefaultBenchmark), ConfigFileName)
	os.MkdirAll(filepath.Dir(dest), 0755)
	os.WriteFile(dest, []byte("new"), 0644)
	os.WriteFile(filepath.Join(dir, LegacyConfigFileName), []byte("old"), 0644)
	if moved, err := MigrateLegacy(dir); moved || err != nil {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "new" {
		t.Fatal("overwritten")
	}
}

func TestMigrateLegacyNone(t *testing.T) {
	if moved, err := MigrateLegacy(t.TempDir()); moved || err != nil {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
}
