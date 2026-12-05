package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"masbench/internals/config"
	"masbench/internals/models"
)

func TestWriteConfigCreatesDefaultBenchmark(t *testing.T) {
	dir := t.TempDir()
	writeConfig(dir, &models.DefaultConfiguration)
	p, err := config.ActiveConfigPath(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, ".massbench", "default", "config.yml"); p != want {
		t.Fatalf("got %s want %s", p, want)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
}
