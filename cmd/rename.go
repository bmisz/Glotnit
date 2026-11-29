package cmd

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func renameGlotfile(oldName string, newName string) error {
	configDirPath, err := getConfigDirPath()
	if err != nil {
		return err
	}

	glotFilePath := filepath.Join(configDirPath, "templates", oldName+".glot")
	newGlotfilePath := filepath.Join(configDirPath, "templates", newName+".glot")
	err = os.Rename(glotFilePath, newGlotfilePath)
	if err != nil {
		return err
	}

	return nil
}

var renameCmd = &cobra.Command{
	Use:   "rename [old name][new name]",
	Args:  cobra.ExactArgs(2),
	Short: "Renames a template",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		oldName := args[0]
		newName := args[1]
		for _, template := range cfg.Templates {
			if template.Name == oldName {
				template.Name = newName

				if err := writeConfig(cfg); err != nil {
					return err
				}

				err = renameGlotfile(oldName, newName)
				if err != nil {
					if errors.Is(err, os.ErrNotExist) {
						Failure.Printf("Template %q was found in the config. But the Glotfile for it wasn't found and may\nhave been manually deleted.\n", oldName)
						Note.Println("See [docsurl] for potential solutions.")
						return nil
					}
					return err
				}

				Success.Printf("Renamed: %q --> %q\n", oldName, newName)
				return nil
			}
		}
		Failure.Printf("Could not find a template with the name %q\n", oldName)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(renameCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// renameCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// renameCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
