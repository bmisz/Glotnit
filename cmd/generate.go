package cmd

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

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

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate [folderpath] [name]",
	Short: "Generates a template.",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		initCmd, err := cmd.Flags().GetString("init-command")
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		folderpath := args[0]
		templateName := args[1]
		configPath, err := configFilePath()
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		if templateExists(templateName, cfg) {
			color.RGB(145, 152, 161).Println("Template not created.")
			color.Red("A template with this name already exists!")
			return nil
		}

		newTemplate := Template{
			Name: args[1],
			Files: Files{
				Directories: make(map[string]map[string]string),
				RootFiles:   make(map[string]string),
			},
			InitCmd: initCmd,
		}

		err = filepath.WalkDir(folderpath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			if d.IsDir() {
				//No need to keep going or do any login WalkDir auto walks into subdirectories
				return nil
			}

			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("Error: %w", err)
			}

			rel, err := filepath.Rel(folderpath, path)
			if err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			b, err := json.Marshal(string(content))
			dir := filepath.ToSlash(filepath.Dir(rel))
			if dir == "." {
				newTemplate.Files.RootFiles[d.Name()] = string(b)
			} else {
				if newTemplate.Files.Directories[dir] == nil {
					newTemplate.Files.Directories[dir] = make(map[string]string)
				}
				newTemplate.Files.Directories[dir][d.Name()] = string(b)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		cfg.Templates = append(cfg.Templates, newTemplate)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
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

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// generateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// generateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
