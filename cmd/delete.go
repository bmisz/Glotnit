package cmd

import (
	"encoding/json"
	"fmt"
	"os"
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
			return fmt.Errorf("%w", err)
		}

		count := 0
		for _, template := range cfg.Templates {
			if template.Name == name {
				count++
			}
		}

		if count > 1 {
			Failure.Printf("Somehow you have two templates with the name \"%s\". This shouldn't be possible. You may have to check your\nconfig and manually edit it to fix this. :(", name)
			return nil
		}

		if count == 0 {
			Failure.Printf("Could not find template with name \"%s\" to delete.\n", name)
		}

		for i, template := range cfg.Templates {
			if template.Name == name {
				cfg.Templates = slices.Delete(cfg.Templates, i, i+1)

				b, err := json.MarshalIndent(cfg, "", "\t")
				if err != nil {
					return fmt.Errorf("%w", err)
				}

				configPath, err := getConfigFilePath()
				if err != nil {
					return fmt.Errorf("%w", err)
				}
				if err := os.WriteFile(configPath, b, 0o644); err != nil {
					return fmt.Errorf("%w", err)
				}

				Success.Printf("Sucessfully deleted template \"%s\"\n", name)
				return nil
			}
		}

		return nil

	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
