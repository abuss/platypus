// Package recent keeps the list of files platypus opened last.
package recent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Cap is how many files the picker remembers, newest first.
const Cap = 25

// Path is where the list lives, under $XDG_DATA_HOME/platypus.
func Path() string {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "platypus", "recent.json")
}

// Load reads the list, or nothing if there is no list yet.
func Load(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// Save writes the list, newest first, at most Cap entries.
func Save(path string, list []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Remember puts path at the front of the list, without duplicates.
func Remember(list []string, path string) []string {
	kept := make([]string, 0, len(list)+1)
	kept = append(kept, path)
	for _, other := range list {
		if other != path {
			kept = append(kept, other)
		}
	}
	if len(kept) > Cap {
		kept = kept[:Cap]
	}
	return kept
}
