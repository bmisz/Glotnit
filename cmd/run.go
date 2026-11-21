package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [command]",
	Short: "Adds a run command to runner map. Any already present entry will be overwritten.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		wd, err := os.Getwd()
		if err != nil {
			return err
		}

		command := args[0]
		if command == "" {
			Failure.Println("You cannot have an empty run command.")
		}

		if cfg.RunnerMap == nil {
			cfg.RunnerMap = make(map[string]string)
		}

		cfg.RunnerMap[wd] = command

		b, err := json.MarshalIndent(cfg, "", "\t")
		if err != nil {
			return err
		}

		configFilePath, err := getConfigFilePath()
		if err != nil {
			return err
		}

		if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
			return err
		}

		return nil
	},
}

var printCmd = &cobra.Command{
	Use:   "print [filename]",
	Short: "Prints the stored run command. Omit filename for project-wide run command",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		if len(args) > 0 {
			filename := args[0]
			ext := filename[strings.Index(filename, "."):]
			command, ok := cfg.ExtensionMap[ext]
			if !ok {
				return fmt.Errorf("no run command configured for %q files", ext)
			}
			command = strings.ReplaceAll(command, "$fileName", filename)
			Info.Printf("Stored run command%q\n", command)
			return nil
		}

		if cfg.RunnerMap == nil {
			Failure.Println("There is no run command saved for this working directory.\nRun glotnit run add \"command\" to save one.")
			return nil
		}

		wd, err := os.Getwd()
		if err != nil {
			return err
		}

		command, ok := cfg.RunnerMap[wd]
		if ok == false {
			Failure.Println("There is no run command saved for this working directory.\nRun glotnit run add \"command\" to save one.")
			return nil
		}

		Info.Printf("Stored run command: \"%s\"\n", command)

		return nil
	},
}

func inferCommand() string {
	// TODO: Implement
	return ""
}

func runFile(cfg *Config, filename string, extra []string) error {
	ext := filename[strings.Index(filename, "."):]
	command, ok := cfg.ExtensionMap[ext]
	if !ok {
		return fmt.Errorf("no run command configured for %q files", ext)
	}
	command = strings.ReplaceAll(command, "$fileName", filename)

	err := executeCommand(command, extra)
	if err != nil {
		return err
	}
	return nil
}

func runProject(cfg *Config, wd string, extra []string) error {
	var command string
	if cfg.RunnerMap == nil {
		Failure.Println("There is no run command saved for this working directory.\nRun glotnit run add \"command\" to save one.")
		return nil
	} else if _, ok := cfg.RunnerMap[wd]; ok == false {
		command = inferCommand()
		if command == "" {
			Failure.Println("There is no run command saved for this working directory.\nRun glotnit run add \"command\" to save one.")
		}
		return nil
	}

	command = cfg.RunnerMap[wd]
	err := executeCommand(command, extra)
	if err != nil {
		return err
	}
	return nil
}

var runCmd = &cobra.Command{
	Use:   "run [filename]",
	Short: "Runs your project",
	Long: `If filename omitted, Will call to your runner map saved in your config.json. If it does not
	exist it will try to infer the run command from lock files.
	If the filename is included as an argument, it will call the extension map in your config.
	To change the defaults please edit the config.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}
		wd, err := os.Getwd()
		if err != nil {
			return err
		}

		positional, extra := args, []string(nil)
		if dash := cmd.ArgsLenAtDash(); dash != -1 { // returns -1 if double dash is not present
			positional, extra = args[:dash], args[dash:]
		}

		if len(positional) > 0 {
			return runFile(cfg, positional[0], extra)
		}

		if err := runProject(cfg, wd, extra); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.AddCommand(addCmd, printCmd)
}
