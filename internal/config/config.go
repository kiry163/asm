package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Alias struct {
	Name        string `json:"name"`
	Command     string `json:"command"`
	Description string `json:"description"`
}

const configDirName = ".config"
const configFileName = "asm.json"

// GetConfigPath returns the full path to the configuration file
func GetConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configDirName, configFileName), nil
}

// LoadAliases reads the aliases from the JSON config file
func LoadAliases() ([]Alias, error) {
	path, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Alias{}, nil
		}
		return nil, err
	}

	var aliases []Alias
	if err := json.Unmarshal(data, &aliases); err != nil {
		return nil, err
	}

	return aliases, nil
}

// SaveAliases writes the aliases to the JSON config file
func SaveAliases(aliases []Alias) error {
	path, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(aliases, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
