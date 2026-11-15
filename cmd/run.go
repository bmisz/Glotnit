package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [command]",
	Short: "Adds a run command to runner map. Any already present entry will be overwritten.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%w", err)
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
			return fmt.Errorf("%w", err)
		}

		configFilePath, err := getConfigFilePath()
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
			return fmt.Errorf("%w", err)
		}

		return nil
	},
}

var printCmd = &cobra.Command{
	Use:   "print",
	Short: "Prints the stored run command.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		if cfg.RunnerMap == nil {
			Failure.Println("There is no run command saved for this working directory.\nRun glotnit run add \"command\" to save one.")
			return nil
		}

		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%w", err)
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

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Runs your project",
	Long: `Will call to your runner map saved in your config.json. If it does not
exist it will try to infer the run command from lock files.
	It is advised that you see [docsurl] before using this command. Although,
	it wont mess up your code, so no risk is incurred by attempting to use it
	when you don't know how.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%w", err)
		}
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
		var c *exec.Cmd
		if runtime.GOOS == "windows" {
			c = exec.Command("cmd", "/C", command)
		} else {
			c = exec.Command("sh", "-c", command)
		}
		c.Stdout = os.Stdout
		c.Stdin = os.Stdin
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			return fmt.Errorf("%w: May be from the run command:", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.AddCommand(addCmd, printCmd)
}
