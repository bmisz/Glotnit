/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate [folderpath] [name]",
	Short: "Generates a template.",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, err := configFilePath()
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}

		folderpath := args[0]
		newTemplate := Template{
			Name: args[1],
			Files: Files{
				Directories: make(map[string]map[string]string),
				RootFiles:   make(map[string]string),
			},
		}

		err = filepath.WalkDir(folderpath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf("Error: %w", err)
			}
			if d.IsDir() {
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
			}

			return nil
		})
		cfg.Templates = append(cfg.Templates, newTemplate)
		if err != nil {
			return fmt.Errorf("Error: %w", err)
		}
		b, err := json.MarshalIndent(cfg, "", "\t")
		if err := os.WriteFile(configPath, b, 0o644); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// generateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// generateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
