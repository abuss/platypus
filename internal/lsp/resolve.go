package lsp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Resolve(root, program string) (string, error) {
	local := filepath.Join(root, "node_modules", ".bin", program)
	if info, err := os.Stat(local); err == nil && !info.IsDir() {
		return local, nil
	}
	return exec.LookPath(program)
}

func ProjectRoot(file, open string, markers []string) string {
	for dir := filepath.Dir(file); isWithin(dir, open); dir = filepath.Dir(dir) {
		for _, marker := range markers {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				return dir
			}
		}
		if dir == open {
			break
		}
	}
	return open
}

func isWithin(dir, root string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
