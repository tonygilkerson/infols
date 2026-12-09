package notes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	if found, err := exists(cwdFile); err != nil {
		return "", err
	} else if found {
		return cwdFile, nil
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		userConfigFile := filepath.Join(home, ".config", "infols", "infols.yaml")
		if found, err := exists(userConfigFile); err != nil {
			return "", err
		} else if found {
			return userConfigFile, nil
		}
	}

	return "", fmt.Errorf("no infols.yaml found; check -file flag or INFOLS_FILE env var")
}

// SaveFile writes notes to path as YAML, replacing the file's contents.
// The write is atomic: the data is written to a temp file in the same
// directory and then renamed over path, so a failed write never leaves a
// partially written notes file. The original file's permissions are
// preserved.
func SaveFile(path string, notes []Note) error {
	data, err := yaml.Marshal(notes)
	if err != nil {
		return fmt.Errorf("marshaling YAML for %q: %w", path, err)
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("reading file info for %q: %w", path, err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".infols-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file for %q: %w", path, err)
	}
	tmpName := tmp.Name()
	tmpFile := true
	defer func() {
		if tmpFile {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("writing temp file for %q: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file for %q: %w", path, err)
	}
	if err := os.Chmod(tmpName, info.Mode()); err != nil {
		return fmt.Errorf("setting permissions for %q: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replacing %q: %w", path, err)
	}
	tmpFile = false
	return nil
}

// AddTag appends tag to note.Tags if it is not already present (tags are
// compared case-insensitively). It reports whether the note was changed.
func AddTag(note *Note, tag string) bool {
	for _, existing := range note.Tags {
		if strings.EqualFold(existing, tag) {
			return false
		}
	}
	note.Tags = append(note.Tags, tag)
	return true
}

// RemoveTag removes tag from note.Tags (tags are compared
// case-insensitively). It reports whether the note was changed.
func RemoveTag(note *Note, tag string) bool {
	kept := make([]string, 0, len(note.Tags))
	removed := false
	for _, existing := range note.Tags {
		if strings.EqualFold(existing, tag) {
			removed = true
			continue
		}
		kept = append(kept, existing)
	}
	if removed {
		note.Tags = kept
	}
	return removed
}

// exists reports whether path exists, returning an error for any stat
// failure other than the path not existing.
func exists(path string) (bool, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("checking %q: %w", path, err)
	}
	return true, nil
}
