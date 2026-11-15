package cmd

import (
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Runs your project",
	Long: `run will call to your runner map saved in the same config directory
as your config.json. If it does not exist it will try to infer the run command
from lock files.
	It is advised that you see [docsurl] before using this command. Although,
	it wont mess up your code so no risk is incurred by attempting to use it
	when you don't know how.`,
	RunE: func(cmd *cobra.Command, args []string) error {

		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
