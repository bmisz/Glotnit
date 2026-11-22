package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [command]",
	Short: "Adds a run command to runner map. Any already present entry will be overwritten.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		wd, err := os.Getwd()
		if err != nil {
			return err
		}

		command := args[0]
		if command == "" {
			Failure.Println("You cannot have an empty run command.")
			return nil
		}

		if cfg.RunnerMap == nil {
			cfg.RunnerMap = make(map[string]string)
		}

		cfg.RunnerMap[wd] = command

		b, err := json.MarshalIndent(cfg, "", "\t")
		if err != nil {
			return err
		}

		configFilePath, err := getConfigFilePath()
		if err != nil {
			return err
		}

		if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
			return err
		}

		return nil
	},
}

var printCmd = &cobra.Command{
	Use:   "print [filename]",
	Short: "Prints the stored run command. Omit filename for project-wide run command",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}

		if len(args) > 0 {
			filename := args[0]
			ext := filename[strings.Index(filename, "."):]
			command, ok := cfg.ExtensionMap[ext]
			if !ok {
				return fmt.Errorf("no run command configured for %q files", ext)
			}
			command = strings.ReplaceAll(command, "$fileName", filename)
			Info.Printf("Stored run command%q\n", command)
			return nil
		}

		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		command, ok := cfg.RunnerMap[wd]

		if cfg.RunnerMap == nil || !ok || command == "" {
			cfg.RunnerMap = make(map[string]string)

			confirmed := false
			err = huh.NewConfirm().
				Title("No run command stored for this working directory. Add one?").
				Value(&confirmed).
				Run()
			if err != nil {
				return err
			}

			if confirmed {
				err = huh.NewInput().
					Title("Enter command to be run by 'glotnit run'").
					Value(&command).
					Run()
			}
			if err != nil {
				return err
			}

			cfg.RunnerMap[wd] = command
			configFilePath, err := getConfigFilePath()
			if err != nil {
				return err
			}

			b, err := json.MarshalIndent(cfg, "", "\t")
			if err != nil {
				return err
			}

			if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
				return err
			}
		}

		Info.Printf("Stored run command: \"%s\"\n", command)

		return nil
	},
}

func inferCommand(wd string) (string, error) {
	/*
		Right now the inferCommand function only tries to infer for JS/TS frameworks.
		This is due to the increased complexity as well as the inferer overstepping its bounds
		on what it thinks the user actually wants to do.
	*/

	entries, err := os.ReadDir(wd)
	if err != nil {
		return "", err
	}

	var filenames []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filenames = append(filenames, entry.Name())
	}
	var packman string
	for _, file := range filenames {
		switch {
		case file == "pnpm-lock.yaml":
			packman = "pnpm"
		case file == "package-lock.json":
			packman = "npm"
		case file == "yarn.lock":
			packman = "yarn"
		case file == "bun.lock":
			packman = "bun"
		}
	}

	type Package struct {
		Scripts map[string]string `json:"scripts"`
	}

	data, err := os.ReadFile("package.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
	}
	var p Package
	if err := json.Unmarshal(data, &p); err != nil {
		return "", err
	}

	var command string

	script, ok := p.Scripts["dev"]
	if !ok {
		return "", nil
	}

	command = packman + " " + script

	confirmed := false
	err = huh.NewConfirm().
		Title("Confirm inferred command?").
		Description(command).
		Value(&confirmed).
		Run()

	if confirmed == false {
		err = huh.NewInput().
			Title("Enter command to be run by 'glotnit run'").
			Value(&command).
			Run()
	}

	return command, nil
}

func runFile(cfg *Config, filename string, extra []string) error {
	if !strings.Contains(filename, ".") {
		return errors.New("filename must include a period. i.e. main.py, main.c, myFile.js...")
	}
	if strings.IndexRune(filename, '.') == 0 {
		return errors.New("filename cannot have a period at index 0.")
	}

	ext := filename[strings.Index(filename, "."):]
	nameNoExt := filename[:strings.Index(filename, ".")]
	command, ok := cfg.ExtensionMap[ext]
	if !ok {
		return fmt.Errorf("no run command configured for %q files", ext)
	}
	command = strings.ReplaceAll(command, "$fileName", filename)
	command = strings.ReplaceAll(command, "$name", nameNoExt)

	err := executeCommand(command, extra)
	if err != nil {
		return err
	}
	return nil
}

func runProject(cfg *Config, wd string, extra []string) error {
	if cfg.RunnerMap == nil {
		cfg.RunnerMap = make(map[string]string)
	}

	command, ok := cfg.RunnerMap[wd]
	if !ok {
		var err error
		command, err = inferCommand(wd) // = not :=
		if err != nil {
			return fmt.Errorf("problem with inferCommand: %w", err)
		}

		cfg.RunnerMap[wd] = command

		b, err := json.MarshalIndent(cfg, "", "\t")
		if err != nil {
			return err
		}
		configFilePath, err := getConfigFilePath()
		if err != nil {
			return err
		}
		if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
			return err
		}
	}
	if command == "" {
		confirmed := false
		err := huh.NewConfirm().
			Title("No run command stored for this working directory. Add one?").
			Value(&confirmed).
			Run()
		if err != nil {
			return err
		}

		if confirmed {
			err = huh.NewInput().
				Title("Enter command to be run by 'glotnit run'").
				Value(&command).
				Run()
			if err != nil {
				return err
			}
			cfg.RunnerMap[wd] = command
			configFilePath, err := getConfigFilePath()
			if err != nil {
				return err
			}

			b, err := json.MarshalIndent(cfg, "", "\t")
			if err != nil {
				return err
			}

			if err := os.WriteFile(configFilePath, b, 0o644); err != nil {
				return err
			}
		} else {
			Failure.Println("There is no run command saved for this working directory.\nRun glotnit run add -h to learn how to add one.")
			return nil
		}
	}

	return executeCommand(command, extra)
}

var runCmd = &cobra.Command{
	Use:   "run [filename]",
	Short: "Runs your project.",
	Long: `If filename omitted, Will call to your runner map saved in your config.json. If it does not
	exist it will try to infer the run command from lock files.
	If the filename is included as an argument, it will call the extension map in your config.
	To change the defaults please edit the config.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getConfig()
		if err != nil {
			return err
		}
		wd, err := os.Getwd()
		if err != nil {
			return err
		}

		positional, extra := args, []string(nil)
		if dash := cmd.ArgsLenAtDash(); dash != -1 { // returns -1 if double dash is not present
			positional, extra = args[:dash], args[dash:]
		}

		if len(positional) > 0 {
			return runFile(cfg, positional[0], extra)
		}

		if err := runProject(cfg, wd, extra); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.AddCommand(addCmd, printCmd)
}
