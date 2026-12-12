//go:build integration

package integration

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestAddFinalboss(t *testing.T) {
	p := newProject(t)
	levels := filepath.Join(finalbossDir, "levels")
	want := levelNames(t, levels)
	if len(want) == 0 {
		t.Fatal("no levels in finalboss")
	}
	want["config.yml"] = true

	// Adding a second time must not change anything.
	for _, round := range []string{"first", "second"} {
		res := p.masbench("add", "-r", levels)
		if res.ExitCode != 0 {
			t.Fatalf("%s add: exit code %d\n%s", round, res.ExitCode, res.Output)
		}
		entries, err := os.ReadDir(p.path(".massbench", "default"))
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, e := range entries {
			got[e.Name()] = true
		}
		if !maps.Equal(got, want) {
			t.Fatalf("%s add: wrong files in the benchmark\ngot  %v\nwant %v", round, got, want)
		}
	}
}

// levelNames returns the names of the .lvl files in dir and its subfolders.
// Files with the same name in different folders count once, as masbench does.
func levelNames(t *testing.T, dir string) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(path) == ".lvl" {
			names[d.Name()] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}
