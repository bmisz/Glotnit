package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func templateExists(newName string, cfg *Config) bool {
	for _, template := range cfg.Templates {
		if template.Name == newName {
			return true
		}
	}
	return false
}

var generateCmd = &cobra.Command{
	Use:   "generate [folderpath] [name]",
	Short: "Generates a new template.",
	Long: `Generates a new template from a preexisting folder.
(See [docsurl] for usage examples.)`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		folderpath := args[0]
		templateName := args[1]
		configPath, err := getConfigFilePath()
		if err != nil {
			return err
		}
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		if templateExists(templateName, cfg) {
			Note.Println("Template not created.")
			Failure.Println("A template with this name already exists!")
			return nil
		}

		description, err := cmd.Flags().GetString("description")
		if err != nil {
			return err
		}
		initCmd, err := cmd.Flags().GetString("init-command")
		if err != nil {
			return err
		}
		newTemplate := Template{
			Name:        args[1],
			Description: description,
			InitCmd:     initCmd,
		}

		// I should just check if folderpath DOES equal blank and end it with a return to avoid this nesting.
		if folderpath != "blank" {
			if err := saveTemplate(templateName, folderpath); err != nil {
				return fmt.Errorf("problem savingTemplate: %w", err)
			}
		}

		cfg.Templates = append(cfg.Templates, newTemplate)
		if err != nil {
			return err
		}

		b, err := json.MarshalIndent(cfg, "", "\t")
		if err := os.WriteFile(configPath, b, 0o644); err != nil {
			return err
		}

		color.RGB(115, 201, 115).Println("Template successfully written to config!")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)
	generateCmd.Flags().StringP("init-command", "i", "", "Adds an initializer command to generated template")
	generateCmd.Flags().StringP("description", "d", "", "Adds a description to your template.")
}
