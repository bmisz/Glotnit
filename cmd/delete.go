package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [template]",
	Short: "Deletes a template from your config.",
	Long: `Deletes a template from your config.
	See [docsurl] for usage examples.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		name := args[0]

		if err != nil {
			return err
		}

		count := 0
		for _, template := range cfg.Templates {
			if template.Name == name {
				count++
			}
		}
		if count > 1 {
			Failure.Printf("Somehow you have more than one template with the name %q. This shouldn't be possible. You may have to check your\nconfig and manually edit it to fix this. :(", name)
			return nil
		}

		if count == 0 {
			Failure.Printf("Could not find template with name %q to delete.\n", name)
			return nil
		}

		for i, template := range cfg.Templates {
			if template.Name == name {
				cfg.Templates = slices.Delete(cfg.Templates, i, i+1)

				b, err := json.MarshalIndent(cfg, "", "\t")
				if err != nil {
					return err
				}

				configPath, err := getConfigFilePath()
				if err != nil {
					return err
				}
				if err := os.WriteFile(configPath, b, 0o644); err != nil {
					return err
				}
			}
		}

		configDirPath, err := getConfigDirPath()
		if err != nil {
			return err
		}

		if err := os.Remove(filepath.Join(configDirPath, "glotnit", "templates", name+".glot")); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				Info.Println("No .glot file to remove.")
			} else {
				return err
			}
		}

		Success.Printf("Successfully deleted template %q\n", name)
		return nil

	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
