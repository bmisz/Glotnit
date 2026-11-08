package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)



func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("Error: %w", err)
	}
	return dir, nil
}

func getConfig() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, fmt.Errorf("Error: %w", err)
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {

		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var cfg Config
	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, err
		}
	}
	return &cfg, nil
}
