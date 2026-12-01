package cmd

import (
	"errors"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var list = &cobra.Command{
	Use:   "list",
	Short: "List settings and their current values.",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Prints are hardcoded rather than using a for loop in the interest of not having to use the reflect package.
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		s := cfg.Settings

		nixVal := s.Nix
		vcs := s.VersionControlSystem

		v, err := cmd.Flags().GetBool("verbose")
		if err != nil {
			return err
		}
		Heading.Println("Settings")
		if v {
			ListItem.Printf("Nix (loads flakes from templates, if false skips any flakes in a template):\n\t%t\n", nixVal)
			ListItem.Printf("Version Control System (VCS):\n\t%s\n", vcs)
			return nil
		}

		ListItem.Printf("Nix:\n\t%t\n", nixVal)
		ListItem.Printf("Version Control System (VCS):\n\t%s\n", vcs)

		return nil
	},
}

var setCmd = &cobra.Command{
	Use:   "set [setting] [value]",
	Short: "Set a specific setting.",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}
		settingToChange := strings.ToLower(args[0]) // ToLower for smaller cases
		value := args[1]

		switch settingToChange {
		case "nix":
			value, err := strconv.ParseBool(value)
			if err != nil {
				return err
			}
			cfg.Settings.Nix = value
		case "vcs", "version control system":
			cfg.Settings.VersionControlSystem = value
		default:
			Failure.Printf("There is no setting %q\n", settingToChange)
			return errors.New(Failure.Sprint("no setting found:\n\tTry vcs, nix"))
		}

		if err := writeConfig(cfg); err != nil {
			return err
		}

		Success.Printf("%s setting changed.\n", settingToChange)
		return nil
	},
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Edit or access the config.",
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(list, setCmd) // Cannot be listCmd because it is already declared in  list.go

	list.Flags().BoolP("verbose", "v", false, "Shows what settings do as well as their current status (will omit description if self explanatory).")
}
