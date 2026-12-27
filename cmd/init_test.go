package cmd

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"masbench/internals/config"
	"masbench/internals/models"

	"gopkg.in/yaml.v3"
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

func TestInitPipedAnswers(t *testing.T) {
	for _, answers := range []string{"y\nn\n", "y\nn", "\nn\n"} {
		dir := t.TempDir()
		if err := runInit(dir, strings.NewReader(answers)); err != nil {
			t.Fatalf("init with %q: %v", answers, err)
		}
		data, err := os.ReadFile(defaultConfigPath(dir))
		if err != nil {
			t.Fatal(err)
		}
		var cfg models.Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		if cfg != models.DefaultConfiguration {
			t.Fatalf("init with %q: got %+v, want default config", answers, cfg)
		}
	}
}

func TestInitEndOfInput(t *testing.T) {
	dir := t.TempDir()
	jar := filepath.Join(dir, "server.jar")
	if err := os.WriteFile(jar, nil, 0600); err != nil {
		t.Fatal(err)
	}
	// Each prefix ends at a different question, including both directory confirmations.
	answers := []string{"y", "y", jar, filepath.Join(dir, "levels"), "n", dir, filepath.Join(dir, "out"), "n", ""}
	var input string
	for i := 0; i <= len(answers); i++ {
		if err := runInit(dir, strings.NewReader(input)); !errors.Is(err, io.EOF) {
			t.Fatalf("after %d answers: got %v, want EOF", i, err)
		}
		if _, err := os.Stat(defaultConfigPath(dir)); !os.IsNotExist(err) {
			t.Fatalf("after %d answers: unexpected config, stat error = %v", i, err)
		}
		if i < len(answers) {
			input += answers[i] + "\n"
		}
	}
}

func TestInitGuidedAnswers(t *testing.T) {
	dir := t.TempDir()
	jar := filepath.Join(dir, "server.jar")
	if err := os.WriteFile(jar, nil, 0600); err != nil {
		t.Fatal(err)
	}
	levels, out := filepath.Join(dir, "levels"), filepath.Join(dir, "out")
	answers := strings.Join([]string{"yes", "y", jar, levels, "y", out, "yes", "run-client"}, "\n")
	if err := runInit(dir, strings.NewReader(answers)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(defaultConfigPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	var cfg models.Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.LevelsDir != levels || cfg.BenchmarkFolder != out || cfg.ClientCommand != "run-client" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestInitReadFailure(t *testing.T) {
	if err := runInit(t.TempDir(), iotest.ErrReader(io.ErrClosedPipe)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("got %v, want the input error", err)
	}
}
