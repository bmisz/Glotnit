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
		initCmd, err := cmd.Flags().GetString("init-command")
		if err != nil {
			return err
		}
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
		newTemplate := Template{
			Name:        args[1],
			Description: description,
			Files: Files{
				Directories: make(map[string]map[string]string),
				RootFiles:   make(map[string]string),
			},
			InitCmd: initCmd,
		}

		// Walks through each file in the directory user provided
		if folderpath != "blank" {
			if err := saveTemplate(templateName, folderpath); err != nil {
				return fmt.Errorf("problem savingTemplate: %w", err)
			}
			// err = filepath.WalkDir(folderpath, func(path string, d fs.DirEntry, err error) error {
			// 	if err != nil {
			// 		return err
			// 	}
			// 	if d.IsDir() {
			// 		//No need to keep going or do any login WalkDir auto walks into subdirectories
			// 		return nil
			// 	}

			// 	content, err := os.ReadFile(path)
			// 	if err != nil {
			// 		return err
			// 	}

			// 	rel, err := filepath.Rel(folderpath, path)
			// 	if err != nil {
			// 		return err
			// 	}
			// 	b, err := json.Marshal(string(content))
			// 	dir := filepath.ToSlash(filepath.Dir(rel))
			// 	if dir == "." {
			// 		newTemplate.Files.RootFiles[d.Name()] = string(b)
			// 	} else {
			// 		if newTemplate.Files.Directories[dir] == nil {
			// 			newTemplate.Files.Directories[dir] = make(map[string]string)
			// 		}
			// 		newTemplate.Files.Directories[dir][d.Name()] = string(b)
			// 	}
			// 	return nil
			// })

			// if err != nil {
			// 	return err
			// }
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
