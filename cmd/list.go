package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Lists currently downloaded templates.",
	Long: `Lists currently downloaded templates.
	(See [docsurl] for usage examples)`,
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		Heading.Println("Stored Templates:")
		for _, template := range cfg.Templates {
			ListItem.Printf("  - %s\n", template.Name)
			if template.Description != "" {
				ListItem.Printf("\t%s\n", template.Description)
			}
		}
		showSettings, err := cmd.Flags().GetBool("settings")
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		if showSettings {
			Heading.Println("\nSettings: ")
			ListItem.Printf("%+v\n", cfg.Settings)
		}
		Info.Println("\nFind more templates on \"github.com/bmisz/glotnit/templates\"!")
		Note.Println("or")
		Info.Println("Generate your own with generate command! (glotnit generate -h)")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolP("settings", "s", false, "Lists current settings as well as templates.")
}
