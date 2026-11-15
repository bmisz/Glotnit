package cmd

import (
	"encoding/json"
	"fmt"
	"os"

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

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Runs your project",
	Long: `Will call to your runner map saved in your config.json. If it does not
exist it will try to infer the run command from lock files.
	It is advised that you see [docsurl] before using this command. Although,
	it wont mess up your code, so no risk is incurred by attempting to use it
	when you don't know how.`,
	RunE: func(cmd *cobra.Command, args []string) error {

		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.AddCommand(addCmd)
}
