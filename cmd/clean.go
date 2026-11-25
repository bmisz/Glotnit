package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// cleanCmd represents the clean command
var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Cleans orphaned glot files from the template directory.",
	Long: `Theoretically this command should never have to be called, but if you're
ever manually editing the config.json and delete a template in it the delete
command will no longer work to delete the orphaned template.glot file. That
is what this clean command is for.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}
		configDirPath, err := getConfigDirPath()
		if err != nil {
			return err
		}
		templatePath := filepath.Join(configDirPath, "glotnit", "templates")

		entries, err := os.ReadDir(templatePath)

		orphansRemoved := 0
		for _, entry := range entries {
			if entry.IsDir() { //Theoretically this shouldn't be possible. Unless a user manually creates a dir in /templates (for some reason)
				continue
			}

			orphan := true //Assume the glotfile is an orphan, then prove it wrong.
			glotfileName := entry.Name()

			for _, template := range cfg.Templates {
				if template.Name+".glot" == glotfileName {
					orphan = false
					break
				}
			}

			if orphan == false {
				continue
			}

			if err := os.Remove(filepath.Join(templatePath, glotfileName)); err != nil {
				return err
			}
			orphansRemoved++
			Success.Printf("Deleted orphan %q\n", glotfileName)
		}

		if orphansRemoved == 0 {
			Note.Println("There was no orphans to remove.")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
