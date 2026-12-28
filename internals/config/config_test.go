package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"masbench/internals/models"
)

func TestDecodeConfigAlgorithmFlagFormat(t *testing.T) {
	for _, tc := range []struct {
		name, fields, want string
		migrate            bool
	}{
		{"missing", "", "-%s", true},
		{"guided", `AlgorithmFlagFormat: ""`, "-%s", true},
		{"null", "AlgorithmFlagFormat:", "-%s", true},
		{"already duplicated", "AlgorithmFlagFormat: \"\"\nAlgorithmFlagFormat: -%s", "-%s", true},
		{"custom", "AlgorithmFlagFormat: '--algorithm %s'", "--algorithm %s", false},
		{"multiple documents", "AlgorithmFlagFormat: \"\"\n---\nKeep: this", "-%s", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte("# keep\nTimeout: 42\nExtra: value\n" + tc.fields)
			var cfg models.Config
			updated, err := decodeConfig(data, &cfg)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.AlgorithmFlagFormat != tc.want || cfg.Timeout != 42 {
				t.Fatalf("unexpected config: %+v", cfg)
			}
			if !tc.migrate {
				if updated != nil {
					t.Fatalf("unexpected rewrite: %s", updated)
				}
				return
			}

			var saved models.Config
			if err := yaml.Unmarshal(updated, &saved); err != nil {
				t.Fatal(err)
			}
			if saved != cfg || !strings.Contains(string(updated), "# keep") || !strings.Contains(string(updated), "Extra: value") {
				t.Fatalf("unexpected migrated config: %s", updated)
			}
			if again, err := decodeConfig(updated, &models.Config{}); err != nil || again != nil {
				t.Fatalf("second load: updated=%s err=%v", again, err)
			}
		})
	}
}

func TestDecodeConfigRejectsInvalidConfig(t *testing.T) {
	for _, data := range []string{
		"AlgorithmFlagFormat: --algo %s\nAlgorithmFlagFormat: -%s",
		"AlgorithmFlagFormat: \"\"\nAlgorithmFlagFormat: --algo %s",
		"Timeout: 1\nTimeout: 2",
		"Timeout: [",
		"- not a mapping",
	} {
		if _, err := decodeConfig([]byte(data), &models.Config{}); err == nil {
			t.Errorf("accepted invalid config %q", data)
		}
	}
}
