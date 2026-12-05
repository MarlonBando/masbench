package cmd

import (
	"os"
	"os/exec"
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

// TestAddFinalboss clones the private finalboss repo and adds all its levels
// recursively. It is skipped when the repo cannot be cloned.
func TestAddFinalboss(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	clone := filepath.Join(t.TempDir(), "finalboss")
	c := exec.Command("git", "clone", "--depth", "1", "https://github.com/MarlonBando/finalboss.git", clone)
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := c.CombinedOutput(); err != nil {
		t.Skipf("cannot clone finalboss: %v\n%s", err, out)
	}

	base := t.TempDir()
	writeConfig(base, &models.DefaultConfiguration)
	dest := config.BenchmarkDir(base, "default")
	if !runAdd(base, []string{clone}, true) {
		t.Fatal("runAdd failed")
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".lvl" {
			n++
		}
	}
	if n == 0 {
		t.Fatal("no levels added from finalboss")
	}
	// Re-adding must not duplicate.
	if !runAdd(base, []string{clone}, true) {
		t.Fatal("second runAdd failed")
	}
	entries2, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries2) != len(entries) {
		t.Fatalf("duplicates created: %d -> %d", len(entries), len(entries2))
	}
}
