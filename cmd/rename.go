package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func renameGlotfile(oldName string, newName string) error {
	configDirPath, err := getConfigDirPath()
	if err != nil {
		return err
	}

	oldGlotFilePath := filepath.Join(configDirPath, "glotnit", "templates", oldName+".glot")
	newGlotfilePath := filepath.Join(configDirPath, "glotnit", "templates", newName+".glot")
	err = os.Rename(oldGlotFilePath, newGlotfilePath)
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
		for i := range cfg.Templates {
			if cfg.Templates[i].Name == oldName {
				cfg.Templates[i].Name = newName

				if err := writeConfig(cfg); err != nil {
					return err
				}

				err = renameGlotfile(oldName, newName)
				if err != nil {
					if errors.Is(err, os.ErrNotExist) {
						fmt.Println(err)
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
}
