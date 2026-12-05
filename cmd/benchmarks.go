package cmd

import (
	"fmt"
	"os"

	"masbench/internals/config"
	"masbench/internals/models"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func init() {
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(switchCmd)
}

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new benchmark (does not switch to it)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := yaml.Marshal(&models.DefaultConfiguration)
		if err != nil {
			return err
		}
		if err := config.CreateBenchmark(".", args[0], data); err != nil {
			return err
		}
		fmt.Printf("Created benchmark %s in %s\n", args[0], config.BenchmarkDir(".", args[0]))
		return nil
	},
}

var switchCmd = &cobra.Command{
	Use:   "switch <name>",
	Short: "Make a benchmark the active one",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.SwitchBenchmark(".", args[0]); err != nil {
			return err
		}
		fmt.Printf("Switched to benchmark %s\n", args[0])
		return nil
	},
}

func listBenchmarks(base string) error {
	names, err := config.ListBenchmarks(base)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no %s folder found, run 'masbench init' first", config.RootDirName)
		}
		return err
	}
	active, _ := config.ActiveBenchmark(base)
	for _, n := range names {
		if n == active {
			fmt.Printf("* %s\n", n)
		} else {
			fmt.Printf("  %s\n", n)
		}
	}
	return nil
}
