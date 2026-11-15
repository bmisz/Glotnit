package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func getConfigDirPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("%w", err)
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
		return nil, fmt.Errorf("%w", err)
	}
	configFile := filepath.Join(path, "glotnit", "config.json")
	data, err := os.ReadFile(configFile)
	if errors.Is(err, os.ErrNotExist) {
		defaultConfig := Config{
			Templates: []Template{},
			Settings: Settings{
				Nix: false,
			},
			RunnerMap: make(map[string]string),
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
		return nil, fmt.Errorf("%w", err)
	}
	return []byte(s), nil
}
