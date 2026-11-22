package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func getConfigDirPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return dir, nil
}
func getConfigFilePath() (string, error) {
	dir, err := getConfigDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "glotnit", "config.json"), nil
}

func getConfig() (*Config, error) {
	path, err := getConfigDirPath()
	if err != nil {
		return nil, err
	}
	configFile := filepath.Join(path, "glotnit", "config.json")
	data, err := os.ReadFile(configFile)
	extmap := map[string]string{
		".py":    "python $fileName",
		".js":    "node $fileName",
		".mjs":   "node $fileName",
		".ts":    "npx tsx $fileName",
		".go":    "go run $fileName",
		".rs":    "rustc $fileName -o $name && ./$name",
		".c":     "gcc $fileName -o $name && ./$name",
		".cpp":   "g++ $fileName -o $name && ./$name",
		".java":  "java $fileName",
		".kt":    "kotlinc $fileName -include-runtime -d $name.jar && java -jar $name.jar",
		".cs":    "dotnet run $fileName",
		".rb":    "ruby $fileName",
		".php":   "php $fileName",
		".pl":    "perl $fileName",
		".lua":   "lua $fileName",
		".sh":    "bash $fileName",
		".ps1":   "pwsh -File $fileName",
		".swift": "swift $fileName",
		".dart":  "dart run $fileName",
		".zig":   "zig run $fileName",
		".nim":   "nim r $fileName",
		".jl":    "julia $fileName",
		".r":     "Rscript $fileName",
		".ex":    "elixir $fileName",
		".exs":   "elixir $fileName",
		".hs":    "runghc $fileName",
	}
	if errors.Is(err, os.ErrNotExist) {
		defaultConfig := Config{
			Templates: []Template{},
			Settings: Settings{
				Nix: false,
				VersionControlSystem: "git",
			},
			RunnerMap:    make(map[string]string),
			ExtensionMap: extmap,
		}
		b, err := json.MarshalIndent(defaultConfig, "", "\t")
		if err != nil {
			return nil, err
		}
		glotnitConfigDir := filepath.Join(path, "glotnit")
		if err := os.MkdirAll(glotnitConfigDir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(glotnitConfigDir, "config.json"), b, 0o644); err != nil {
			return nil, err
		}

		return &defaultConfig, nil
	}

	var cfg Config
	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, err
		}
	}
	return &cfg, nil
}

func formatFileString(raw string) ([]byte, error) {
	s, err := strconv.Unquote(raw)
	if err != nil {
		return nil, err
	}
	return []byte(s), nil
}

func executeCommand(command string, extra []string) error {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		fullcommand := strings.Join(append([]string{command}, extra...), " ")
		c = exec.Command("cmd", "/C", fullcommand)
	} else {
		args := append([]string{"-c", command + ` "$@"`, "sh"}, extra...)
		c = exec.Command("sh", args...)
	}
	c.Stdout = os.Stdout
	c.Stdin = os.Stdin
	c.Stderr = os.Stderr

	if err := c.Run(); err != nil {
		return fmt.Errorf("%w: From the run command:", err)
	}
	return nil
}
