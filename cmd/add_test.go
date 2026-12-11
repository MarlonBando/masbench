package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"masbench/internals/config"
	"masbench/internals/models"
)

func TestRunAddToActiveBenchmark(t *testing.T) {
	base := t.TempDir()
	writeConfig(base, &models.DefaultConfiguration)
	src := t.TempDir()
	lvl := filepath.Join(src, "a.lvl")
	os.WriteFile(lvl, []byte("x"), 0644)

	if !runAdd(base, []string{lvl}, false) {
		t.Fatal("runAdd failed")
	}
	if _, err := os.Stat(filepath.Join(config.BenchmarkDir(base, "default"), "a.lvl")); err != nil {
		t.Fatal(err)
	}
}

func TestRunAddNoActiveBenchmark(t *testing.T) {
	if runAdd(t.TempDir(), []string{"a.lvl"}, false) {
		t.Fatal("expected failure")
	}
}
