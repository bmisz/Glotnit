package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func isDirEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("%w", err)
	}

	defer f.Close()

	_, err = f.Readdirnames(1)
	if err == io.EOF {
		return true, nil
	}

	return false, nil
}

func rootFileInit(initTemplate Template, cfg *Config) error {
	for filename, rfileContents := range initTemplate.Files.RootFiles { //rfileContents stands for raw file contents (since its raw string)
		containsNix := strings.Contains(filename, "nix")
		containsFlake := strings.Contains(filename, "flake")
		if (containsFlake || containsNix) && cfg.Settings.Nix == false {
			continue
		}

		fileContents, err := formatFileString(rfileContents)
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		if err := os.WriteFile(filepath.Join(wd, filename), fileContents, 0o644); err != nil {
			return fmt.Errorf("%w", err)
		}
	}
	return nil
}

func subDirInit(initTemplate Template) error {
	for dir, file := range initTemplate.Files.Directories {
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		subdir := filepath.Join(wd, dir)
		if err := os.MkdirAll(subdir, 0o755); err != nil {
			return fmt.Errorf("%w", err)
		}
		for filename, rfileContents := range file {
			fileContents, err := formatFileString(rfileContents)
			if err != nil {
				return fmt.Errorf("%w", err)
			}

			if err := os.WriteFile(filepath.Join(subdir, filename), fileContents, 0o644); err != nil {
				return fmt.Errorf("%w", err)
			}
		}
	}
	return nil
}

var initCmd = &cobra.Command{
	Use:   "init [template]",
	Short: "Loads a template into current directory.",
	Long: `Loads a template into current directory.
	(See [docsurl] for usage examples.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		templateName := args[0]
		var initTemplate Template
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		noInitCmd, err := cmd.Flags().GetBool("no-init-command")
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return fmt.Errorf("%w", err)
		}

		for _, template := range cfg.Templates {
			if template.Name == templateName {
				initTemplate = template
			}
		}

		dirEmpty, err := isDirEmpty(wd)

		if !dirEmpty && force == false {
			Failure.Println("This directory is not empty!")
			Info.Println("(Use --force to override.)")
			if !force {
				return nil
			}
		}

		if err := rootFileInit(initTemplate, cfg); err != nil {
			return fmt.Errorf("%w", err)
		}

		if err := subDirInit(initTemplate); err != nil {
			return fmt.Errorf("%w", err)
		}

		if noInitCmd || initTemplate.InitCmd == "" {
			Note.Println("Loaded template did not contain an initializer command.")
			Success.Print("Initialized your template! Thanks for initializing with Glotnit ")
			color.Red("\u2665\n\n")
			return nil
		}

		if err != nil {
			return fmt.Errorf("%w", err)
		}

		var c *exec.Cmd
		fmt.Println(initTemplate.InitCmd)
		if runtime.GOOS == "windows" {
			c = exec.Command("cmd", "/C", initTemplate.InitCmd)
		} else {
			c = exec.Command("sh", "-c", initTemplate.InitCmd)
		}
		c.Stdout = os.Stdout
		c.Stdin = os.Stdin
		c.Stderr = os.Stderr

		if err := c.Run(); err != nil {
			return fmt.Errorf("%w: May be from the init command:", err)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().BoolP("no-init-command", "n", false, "Loads a template without executing the init command.")
	initCmd.Flags().BoolP("force", "f", false, "(UNPREDICTABLE) forces initialization even if working directory is not empty (USE AT OWN RISK).")
}
