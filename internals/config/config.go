package config

import (
	"bytes"
	"fmt"
	"io"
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
	updated, err := decodeConfig(data, instance)
	if err != nil {
		fmt.Printf("\033[31mError parsing config file: %v\033[0m\n", err)
		os.Exit(1)
	}
	if isDefaultPath && updated != nil {
		_ = os.WriteFile(configPath, updated, 0644)
	}
}

// decodeConfig returns updated YAML only when the old config needs migrating.
// Edit the YAML nodes so comments and fields outside models.Config survive.
func decodeConfig(data []byte, cfg *models.Config) ([]byte, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&doc); err != nil && err != io.EOF {
		return nil, err
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	if len(doc.Content) != 0 && doc.Content[0].ShortTag() != "!!null" {
		root = doc.Content[0]
	}
	const key = "AlgorithmFlagFormat"
	defaultFormat := models.DefaultConfiguration.AlgorithmFlagFormat
	var format *yaml.Node
	if root.Kind != yaml.MappingNode {
		return nil, root.Decode(cfg)
	}
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value != key {
			continue
		}
		value := root.Content[i+1]
		// Older versions appended the default after an empty value.
		// Leave other duplicate keys for the decoder to reject.
		if format != nil && format.Kind == yaml.ScalarNode &&
			(format.Value == "" || format.ShortTag() == "!!null") && value.Value == defaultFormat {
			root.Content = append(root.Content[:i], root.Content[i+2:]...)
			break
		}
		format = value
	}
	if err := root.Decode(cfg); err != nil {
		return nil, err
	}
	if cfg.AlgorithmFlagFormat != "" {
		return nil, nil
	}

	cfg.AlgorithmFlagFormat = defaultFormat
	// Only the first document is loaded. Never discard a trailing document.
	if dec.Decode(&yaml.Node{}) != io.EOF {
		return nil, nil
	}
	if format == nil {
		format = &yaml.Node{}
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, format)
	}
	format.SetString(defaultFormat)
	return yaml.Marshal(root)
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
