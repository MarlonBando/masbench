package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

// ValidateBenchmarkName rejects names that cannot be used as a folder name
// directly under .massbench/.
func ValidateBenchmarkName(name string) error {
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) ||
		name == ActiveFileName {
		return fmt.Errorf("invalid benchmark name %q", name)
	}
	return nil
}

// BenchmarkExists reports whether the named benchmark exists under base.
func BenchmarkExists(base, name string) bool {
	if ValidateBenchmarkName(name) != nil {
		return false
	}
	info, err := os.Stat(BenchmarkDir(base, name))
	return err == nil && info.IsDir()
}

// CreateBenchmark creates a new benchmark folder under base with the given
// config content. It fails, changing nothing, if the benchmark already exists.
func CreateBenchmark(base, name string, configData []byte) error {
	if err := ValidateBenchmarkName(name); err != nil {
		return err
	}
	dir := BenchmarkDir(base, name)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("benchmark %q already exists", name)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ConfigFileName), configData, 0644); err != nil {
		os.RemoveAll(dir)
		return err
	}
	return nil
}

// SwitchBenchmark makes the named benchmark the active one.
func SwitchBenchmark(base, name string) error {
	if !BenchmarkExists(base, name) {
		return fmt.Errorf("benchmark %q does not exist", name)
	}
	return SetActiveBenchmark(base, name)
}

// ListBenchmarks returns the sorted benchmark names under base.
func ListBenchmarks(base string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(base, RootDirName))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}
