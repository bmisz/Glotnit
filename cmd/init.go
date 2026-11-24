package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func isDirEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}

	defer f.Close()

	_, err = f.Readdirnames(1)
	if err == io.EOF {
		return true, nil
	}

	return false, nil
}

func initVersionControl(vcs string) error {
	vcs = strings.ToLower(vcs)
	switch vcs {
	case "git":
		if err := executeCommand("git init && git add .", nil); err != nil {
			return err
		}
		return nil
	case "jj", "jujutsu":
		if err := executeCommand("jj git init", nil); err != nil {
			return err
		}
		return nil
	case "hg", "mercurial":
		if err := executeCommand("hg init && hg add", nil); err != nil {
			return err
		}
		return nil
	case "none":
		return nil
	}
	Failure.Printf("VCS init failure. VCS: %q, is not allowed in glotnit.\n", vcs)

	return nil
}

func isVcs(vcs string) bool {
	vcs = strings.ToLower(vcs)
	switch vcs {
	case "git":
		return true
	case "jj", "jujutsu":
		return true
	case "hg", "mercurial":
		return true
	case "none":
		return true
	case "": //This case is for when the user omits the --vcs flag and defaults to their settings.
		return true
	default:
		return false
	}
}

func initVersionControl(vcs string) error {
	vcs = strings.ToLower(vcs)
	switch vcs {
	case "git":
		if err := executeCommand("git init && git add .", nil); err != nil {
			return err
		}
		return nil
	case "jj", "jujutsu":
		if err := executeCommand("jj git init", nil); err != nil {
			return err
		}
		return nil
	case "hg", "mercurial":
		if err := executeCommand("hg init && hg add", nil); err != nil {
			return err
		}
		return nil
	case "none":
		return nil
	}
	Failure.Printf("VCS init failure. VCS: %q, is not allowed in glotnit.\n", vcs)

	return nil
}

func isVcs(vcs string) bool {
	vcs = strings.ToLower(vcs)
	switch vcs {
	case "git":
		return true
	case "jj", "jujutsu":
		return true
	case "hg", "mercurial":
		return true
	case "none":
		return true
	case "": //This case is for when the user omits the --vcs flag and defaults to their settings.
		return true
	default:
		return false
	}
}

var initCmd = &cobra.Command{
	Use:   "init [template]",
	Short: "Loads a template into current directory.",
	Long: `Loads a template into current directory.
	(See [docsurl] for usage examples)`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}
		templateName := args[0]
		var initTemplate Template
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		noInitCmd, err := cmd.Flags().GetBool("no-init-command")
		if err != nil {
			return err
		}

		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}

		vcs, err := cmd.Flags().GetString("vcs")
		if err != nil {
			return err
		}
		if !isVcs(vcs) {
			Failure.Printf("Version control system: %q is not supported by Glotnit.\nSupported Version control systems:\n\tGit\n\tJujutsu\n\tMercurial\n\t\"none\"\n", vcs)
			return nil
		}

		// This can be optimized into a hash map instead of a for loop if instead of a list of
		// template structs I store a map[string]Template where string is the template name.
		for _, template := range cfg.Templates {
			if template.Name == templateName {
				initTemplate = template
			}
		}

		dirEmpty, err := isDirEmpty(wd)
		if err != nil {
			return err
		}

		if !dirEmpty && force == false {
			Failure.Println("This directory is not empty!")
			Info.Println("(Use --force to override.)")
			if !force {
				return nil
			}
		}

		if err := loadTemplate(templateName, wd); err != nil {
			return fmt.Errorf("error loading template: %w", err)
		}

		if err := executeCommand(initTemplate.InitCmd, nil); err != nil {
			return fmt.Errorf("problem with init command: %w", err)
		}

		if vcs == "" {
			vcs = cfg.Settings.VersionControlSystem
		}

		if err := initVersionControl(vcs); err != nil {
			return fmt.Errorf("problem with version control system initialization: %w", err)
		}

		if err := executeCommand(initTemplate.InitCmd, nil); err != nil {
			return fmt.Errorf("problem with init command: %w", err)
		}

		if vcs == "" {
			vcs = cfg.Settings.VersionControlSystem
		}

		if err := initVersionControl(vcs); err != nil {
			return fmt.Errorf("problem with version control system initialization: %w", err)
		}

		if noInitCmd || initTemplate.InitCmd == "" {
			Note.Println("Loaded template did not contain an initializer command.")
			Success.Print("Initialized your template! Thanks for initializing with Glotnit ")
			color.Red("\u2665\n\n")
			return nil
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().BoolP("no-init-command", "n", false, "Loads a template without executing the init command.")
	initCmd.Flags().BoolP("force", "f", false, "(UNPREDICTABLE) forces initialization even if working directory is not empty (USE AT OWN RISK).")
	initCmd.Flags().String("vcs", "", "Change the version control system or use none.")
}
