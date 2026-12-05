package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// RootDirName is the folder holding all benchmarks of a project.
	RootDirName = ".massbench"
	// ActiveFileName records the name of the active benchmark inside RootDirName.
	ActiveFileName = "active"
	// ConfigFileName is the config file inside each benchmark folder.
	ConfigFileName = "config.yml"
	// DefaultBenchmark is the name of the benchmark created by init.
	DefaultBenchmark = "default"
	// LegacyConfigFileName is the old root-level config file.
	LegacyConfigFileName = "masbench_config.yml"
)

// BenchmarkDir returns the folder of the named benchmark under base.
func BenchmarkDir(base, name string) string {
	return filepath.Join(base, RootDirName, name)
}

// ActiveBenchmark returns the name of the active benchmark under base.
func ActiveBenchmark(base string) (string, error) {
	data, err := os.ReadFile(filepath.Join(base, RootDirName, ActiveFileName))
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(string(data))
	if name == "" {
		return "", fmt.Errorf("%s is empty", ActiveFileName)
	}
	return name, nil
}

// SetActiveBenchmark records name as the active benchmark under base.
func SetActiveBenchmark(base, name string) error {
	return os.WriteFile(filepath.Join(base, RootDirName, ActiveFileName), []byte(name+"\n"), 0644)
}

// ActiveConfigPath returns the config path of the active benchmark under base.
func ActiveConfigPath(base string) (string, error) {
	name, err := ActiveBenchmark(base)
	if err != nil {
		return "", err
	}
	return filepath.Join(BenchmarkDir(base, name), ConfigFileName), nil
}

// MigrateLegacy moves a root-level masbench_config.yml into
// .massbench/default/config.yml and makes default the active benchmark.
// It returns true if a migration happened. It never overwrites an existing
// .massbench/default/config.yml.
func MigrateLegacy(base string) (bool, error) {
	legacy := filepath.Join(base, LegacyConfigFileName)
	if _, err := os.Stat(legacy); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	dest := filepath.Join(BenchmarkDir(base, DefaultBenchmark), ConfigFileName)
	if _, err := os.Stat(dest); err == nil {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return false, err
	}
	if err := os.Rename(legacy, dest); err != nil {
		return false, err
	}
	if _, err := ActiveBenchmark(base); err != nil {
		if err := SetActiveBenchmark(base, DefaultBenchmark); err != nil {
			return true, err
		}
	}
	return true, nil
}
