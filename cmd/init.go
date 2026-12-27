package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"masbench/internals/config"
	"masbench/internals/models"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

const (
	colorReset  = "[0m"
	colorYellow = "[33m"
	colorGreen  = "[32m"
	colorRed    = "[31m"
	colorWhite  = "[37m"
)

func init() {
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize masbench in this repository",
	Long: "This command sets up the necessary configuration files and directories for masbench " +
		"in the current repository.",
	Run: func(cmd *cobra.Command, args []string) {
		currentDir, err := os.Getwd()
		cobra.CheckErr(err)
		cobra.CheckErr(runInit(currentDir, cmd.InOrStdin()))
	},
}

func runInit(currentDir string, input io.Reader) error {
	if _, err := os.Stat(filepath.Join(currentDir, config.RootDirName)); err == nil {
		fmt.Printf("%s%s already exists in %s; leaving it untouched.%s\n", colorYellow, config.RootDirName, currentDir, colorReset)
		return nil
	}
	if migrated, err := config.MigrateLegacy(currentDir); err != nil {
		return fmt.Errorf("migrating %s: %w", config.LegacyConfigFileName, err)
	} else if migrated {
		fmt.Printf("%sMoved %s into %s.%s\n", colorGreen, config.LegacyConfigFileName,
			config.BenchmarkDir(currentDir, config.DefaultBenchmark), colorReset)
		return nil
	}

	fmt.Printf("%smasbench initialization will create %s/%s in %s%s\n", colorWhite, config.RootDirName, config.DefaultBenchmark, currentDir, colorReset)
	reader := bufio.NewReader(input)
	proceed, err := askForConfirmation(reader, "Do you want to continue? [Y/n]\n")
	if err != nil {
		return err
	}
	if !proceed {
		fmt.Printf("%sInitialization cancelled.%s\n", colorRed, colorReset)
		return nil
	}

	prompt := "Do you want to configure the file with an interactive dialog?\n" +
		"(If not, a default file will be created for manual edit) [Y/n]\n"
	guided, err := askForConfirmation(reader, prompt)
	if err != nil {
		return err
	}
	if guided {
		return interactiveConfigCreation(currentDir, reader)
	}
	createDefaultConfig(currentDir)
	return nil
}

func defaultConfigPath(basePath string) string {
	return filepath.Join(config.BenchmarkDir(basePath, config.DefaultBenchmark), config.ConfigFileName)
}

func createDefaultConfig(basePath string) {
	writeConfig(basePath, &models.DefaultConfiguration)
	fmt.Printf("%sCreated default config file at %s. Please edit it manually.%s\n", colorGreen, defaultConfigPath(basePath), colorReset)
}

func interactiveConfigCreation(basePath string, reader *bufio.Reader) error {
	fmt.Printf("%sPlease provide the following configuration values.%s\n", colorWhite, colorReset)

	serverPath, err := askForServerPath(reader)
	if err != nil {
		return err
	}
	levelsDir, err := askForLevelsDir(reader)
	if err != nil {
		return err
	}
	benchmarkFolder, err := askForBenchmarkFolder(reader)
	if err != nil {
		return err
	}
	clientCommand, err := askForClientCommand(reader)
	if err != nil {
		return err
	}

	newConfig := models.Config{
		ServerPath:      serverPath,
		LevelsDir:       levelsDir,
		BenchmarkFolder: benchmarkFolder,
		ClientCommand:   clientCommand,
		Timeout:         180, // Default timeout to simplify initialization
	}

	writeConfig(basePath, &newConfig)
	configPath := defaultConfigPath(basePath)
	fmt.Printf("%sCreated config file at %s.%s\n", colorGreen, configPath, colorReset)
	return nil
}

func writeConfig(basePath string, cfg *models.Config) {
	yamlData, err := yaml.Marshal(cfg)
	if err != nil {
		fmt.Printf("%sError marshalling config: %v%s\n", colorRed, err, colorReset)
		return
	}

	configPath := defaultConfigPath(basePath)
	if err = os.MkdirAll(filepath.Dir(configPath), 0755); err == nil {
		err = os.WriteFile(configPath, yamlData, 0644)
	}
	if err == nil {
		err = config.SetActiveBenchmark(basePath, config.DefaultBenchmark)
	}
	if err != nil {
		fmt.Printf("%sError writing config file: %v%s\n", colorRed, err, colorReset)
	}
}

// readAnswer accepts a final answer without a newline. EOF by itself is
// different from pressing Enter to accept the default.
func readAnswer(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && (err != io.EOF || line == "") {
		return "", fmt.Errorf("reading initialization input: %w", err)
	}
	return strings.TrimSpace(line), nil
}

func askForLevelsDir(reader *bufio.Reader) (string, error) {
	prompt := "Enter the path to your level directory. It's recommended to create a separate folder " +
		"where you place only the levels that you want to benchmark to reduce the benchmark time."
	for {
		fmt.Printf("%s%s%s\n", colorYellow, prompt, colorReset)
		fmt.Printf("%sLevels directory path:%s\n", colorYellow, colorReset)
		input, err := readAnswer(reader)
		if err != nil {
			return "", err
		}

		if input == "" {
			fmt.Printf("%sPath cannot be empty.%s\n", colorRed, colorReset)
			continue
		}

		info, err := os.Stat(input)
		if err != nil {
			if os.IsNotExist(err) {
				confirmationPrompt := fmt.Sprintf("Directory '%s' does not exist. Create it? [Y/n]\n", input)
				create, err := askForConfirmation(reader, confirmationPrompt)
				if err != nil {
					return "", err
				}
				if create {
					if err := os.MkdirAll(input, 0755); err != nil {
						fmt.Printf("%sError creating directory '%s': %v%s\n", colorRed, input, err, colorReset)
						continue
					}
					fmt.Printf("%sCreated directory '%s'.%s\n", colorGreen, input, colorReset)
					return input, nil
				} else {
					fmt.Printf("%sPlease enter a different path.%s\n", colorWhite, colorReset)
					continue
				}
			} else {
				fmt.Printf("%sError checking directory path '%s': %v%s\n", colorRed, input, err, colorReset)
				continue
			}
		}

		if !info.IsDir() {
			fmt.Printf("%sInvalid input: The path '%s' is not a directory.%s\n", colorRed, input, colorReset)
			continue
		}

		return input, nil
	}
}

func askForServerPath(reader *bufio.Reader) (string, error) {
	for {
		fmt.Printf("%sEnter the path to your server executable (.jar file):%s\n", colorYellow, colorReset)
		input, err := readAnswer(reader)
		if err != nil {
			return "", err
		}

		if !strings.HasSuffix(strings.ToLower(input), ".jar") {
			fmt.Printf("%sInvalid input: The path must be for a .jar file.%s\n", colorRed, colorReset)
			continue
		}

		if _, err := os.Stat(input); os.IsNotExist(err) {
			fmt.Printf("%sInvalid input: The file '%s' does not exist.%s\n", colorRed, input, colorReset)
			continue
		} else if err != nil {
			// Handle other potential errors from os.Stat, though for this case, we can just report and loop.
			fmt.Printf("%sError checking file path '%s': %v%s\n", colorRed, input, err, colorReset)
			continue
		}

		return input, nil
	}
}

func askForString(reader *bufio.Reader, prompt, defaultValue string) (string, error) {
	fmt.Printf("%s%s [%s]:%s\n", colorYellow, prompt, defaultValue, colorReset)
	input, err := readAnswer(reader)
	if err != nil {
		return "", err
	}
	if input == "" {
		return defaultValue, nil
	}
	return input, nil
}

func askForConfirmation(reader *bufio.Reader, prompt string) (bool, error) {
	for {
		fmt.Printf("%s%s%s", colorYellow, prompt, colorReset)
		input, err := readAnswer(reader)
		if err != nil {
			return false, err
		}
		input = strings.ToLower(input)
		if input == "y" || input == "yes" || input == "" {
			return true, nil
		}
		if input == "n" || input == "no" {
			return false, nil
		}
		fmt.Printf("%sInvalid input. Please enter y/yes or n/no.%s\n", colorRed, colorReset)
	}
}

func askForBenchmarkFolder(reader *bufio.Reader) (string, error) {
	for {
		fmt.Printf("%sPress Enter to create the benchmark folder in the current directory or provide a custom path:%s\n", colorYellow, colorReset)

		input, err := readAnswer(reader)
		if err != nil {
			return "", err
		}

		if input == "" {
			currentDir, err := os.Getwd()
			if err != nil {
				fmt.Printf("%sError getting current directory: %v%s\n", colorRed, err, colorReset)
				return "benchmarks", nil
			}
			return filepath.Join(currentDir, "benchmarks"), nil
		}

		if _, err := os.Stat(input); os.IsNotExist(err) {
			confirmationPrompt := fmt.Sprintf("Directory '%s' does not exist. Create it? [Y/n]\n", input)
			create, err := askForConfirmation(reader, confirmationPrompt)
			if err != nil {
				return "", err
			}
			if create {
				if err := os.MkdirAll(input, 0755); err != nil {
					fmt.Printf("%sError creating directory '%s': %v%s\n", colorRed, input, err, colorReset)
					continue
				}
				fmt.Printf("%sCreated directory '%s'.%s\n", colorGreen, input, colorReset)
				return input, nil
			} else {
				fmt.Printf("%sPlease enter a different path.%s\n", colorWhite, colorReset)
				continue
			}
		} else if err != nil {
			fmt.Printf("%sError checking directory path '%s': %v%s\n", colorRed, input, err, colorReset)
			continue
		}

		return input, nil
	}
}

func askForClientCommand(reader *bufio.Reader) (string, error) {
	fmt.Printf("%sEnter the command to start your client.\nExample: \"python -m project.src.searchclient -greedy --max-memory 1024\"\n"+
		"Note: This is the command that goes after -c when running the server.\n"+
		"Do not include 'java -jar server.jar' or level path, just your client command:%s\n", colorYellow, colorReset)
	return readAnswer(reader)
}
