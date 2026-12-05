package config

import (
	"fmt"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
	"masbench/internals/models"
)

var (
	instance *models.Config
	once     sync.Once
)

// GetConfig returns the singleton configuration instance.
// It loads the configuration from a file on the first call.
func GetConfig() *models.Config {
	once.Do(func() {
		loadConfig()
	})
	return instance
}

func loadConfig(filePath ...string) {
	var configPath string
	isDefaultPath := true
	if len(filePath) > 0 && filePath[0] != "" {
		configPath = filePath[0]
		isDefaultPath = false
	} else {
		var err error
		configPath, err = resolveActivePath()
		if err != nil {
			fmt.Printf("\033[31m%v\033[0m\n", err)
			fmt.Println("Run 'masbench init' to create a benchmark.")
			os.Exit(1)
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) && isDefaultPath {
			fmt.Printf("\033[31mNo config found at %s!\033[0m\n", configPath)
			fmt.Println("Run 'masbench init' to create one.")
			os.Exit(1)
		}
		fmt.Printf("\033[31mError reading config file %s: %v\033[0m\n", configPath, err)
		os.Exit(1)
	}

	instance = &models.Config{}
	if err := yaml.Unmarshal(data, instance); err != nil {
		fmt.Printf("\033[31mError parsing config file: %v\033[0m\n", err)
		os.Exit(1)
	}

	// This is necessary for people that already initialize their masbench
	// prior the algo update, this will automatically add the AlgorithmFlagFormat
	// to their configuration
	if instance.AlgorithmFlagFormat == "" {
		defaultFormat := models.DefaultConfiguration.AlgorithmFlagFormat
		instance.AlgorithmFlagFormat = defaultFormat

		if isDefaultPath {
			appendLine := fmt.Sprintf("AlgorithmFlagFormat: %s\n", defaultFormat)
			// Ensure there's a newline before the new field
			if len(data) > 0 && data[len(data)-1] != '\n' {
				appendLine = "\n" + appendLine
			}
			_ = os.WriteFile(configPath, append(data, []byte(appendLine)...), 0644)
		}
	}
}

// resolveActivePath finds the active benchmark's config in the current
// directory, migrating a legacy root config file first if needed.
func resolveActivePath() (string, error) {
	if _, err := MigrateLegacy("."); err != nil {
		return "", fmt.Errorf("error migrating %s: %v", LegacyConfigFileName, err)
	}
	path, err := ActiveConfigPath(".")
	if err != nil {
		return "", fmt.Errorf("no active benchmark found in %s/", RootDirName)
	}
	return path, nil
}
