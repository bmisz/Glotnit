package cmd

import (
	"os"

	"github.com/spf13/cobra"
)



// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "glotnit",
	Short: "Initialize any project!",
	Long: `Glotnit (polyglot initializer) is a template based project initializer.
It is meant to quickly speed up the process of starting projects,
as well as rid the need to memorize so many different init and run
commands from other programs. Glotnit just wraps those init commands
for you.

See usage examples and docs at [docsurl].`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

}
