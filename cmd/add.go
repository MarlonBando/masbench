package cmd

import (
	"fmt"
	"os"

	"masbench/internals/config"
	"masbench/internals/levels"

	"github.com/spf13/cobra"
)

var addRecursive bool

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().BoolVarP(&addRecursive, "recursive", "r", false, "Also add .level files from all subfolders")
}

var addCmd = &cobra.Command{
	Use:   "add <path>...",
	Short: "Add levels to the active benchmark",
	Long: `Add .level files to the active benchmark.

Each path is a .level file or a folder. A folder adds only the .level files
directly inside it; use -r to include all its subfolders. Files are copied into
the benchmark folder (.massbench/<name>/). A level whose file name already
exists in the benchmark is skipped.`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !runAdd(".", args, addRecursive) {
			os.Exit(1)
		}
	},
}

// runAdd adds paths to the active benchmark under base and reports the
// outcome. It returns false if any path could not be added.
func runAdd(base string, paths []string, recursive bool) bool {
	name, err := config.ActiveBenchmark(base)
	if err != nil {
		fmt.Printf("%sNo active benchmark found. Run 'masbench init' first.%s\n", colorRed, colorReset)
		return false
	}
	dest := config.BenchmarkDir(base, name)
	res := levels.Add(dest, paths, recursive)

	for _, a := range res.Added {
		fmt.Printf("%sAdded %s%s\n", colorGreen, a, colorReset)
	}
	for _, s := range res.Skipped {
		fmt.Printf("%s%s%s\n", colorYellow, s, colorReset)
	}
	for _, e := range res.Errors {
		fmt.Printf("%s%s%s\n", colorRed, e, colorReset)
	}
	fmt.Printf("Added %d level(s) to benchmark '%s' (%d skipped, %d error(s)).\n",
		len(res.Added), name, len(res.Skipped), len(res.Errors))
	return len(res.Errors) == 0
}
