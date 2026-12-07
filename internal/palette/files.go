package palette

import (
	"io/fs"
	"path/filepath"
)

const maxFiles = 20000

func ProjectFiles(root string, skip func(name, path string) bool) []string {
	var found []string
	filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil || len(found) >= maxFiles:
			return fs.SkipDir
		case path != root && skip(entry.Name(), path):
			return skipEntry(entry)
		case !entry.IsDir():
			relative, _ := filepath.Rel(root, path)
			found = append(found, relative)
		}
		return nil
	})
	return found
}

func skipEntry(entry fs.DirEntry) error {
	if entry.IsDir() {
		return fs.SkipDir
	}
	return nil
}
