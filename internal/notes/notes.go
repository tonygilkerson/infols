package notes

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"
)

type Note struct {
	Name        string   `yaml:"Name" json:"name"`
	Tags        []string `yaml:"Tags" json:"tags,omitempty"`
	Description string   `yaml:"Description" json:"description,omitempty"`
	Note        string   `yaml:"Note" json:"note"`
}

// LoadFile reads and parses an infols.yaml file into a slice of Note structs.
func LoadFile(path string) ([]Note, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %q: %w", path, err)
	}

	var notes []Note
	if err := yaml.Unmarshal(data, &notes); err != nil {
		return nil, fmt.Errorf("parsing YAML from %q: %w", path, err)
	}

	return notes, nil
}

// ResolvePath determines the path to use for the infols.yaml configuration file.
// It checks the -file flag first, then the INFOLS_FILE environment variable,
// then looks for infols.yaml in the current directory, and finally
// checks the user config directory (~/.config/infols/infols.yaml).
func ResolvePath(flagPath string) (string, error) {
	if flagPath != "" {
		return flagPath, nil
	}

	if envPath := os.Getenv("INFOLS_FILE"); envPath != "" {
		return envPath, nil
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getting current working directory: %w", err)
	}

	cwdFile := filepath.Join(cwd, "infols.yaml")
	if _, err := os.Stat(cwdFile); err == nil {
		return cwdFile, nil
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		userConfigFile := filepath.Join(home, ".config", "infols", "infols.yaml")
		if _, err := os.Stat(userConfigFile); err == nil {
			return userConfigFile, nil
		}
	}

	return "", fmt.Errorf("no infols.yaml found; check -file flag or INFOLS_FILE env var")
}
