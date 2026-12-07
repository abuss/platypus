package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var errEmptyName = errors.New("name is empty")

func resolve(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if strings.Trim(name, "/") == "" {
		return "", errEmptyName
	}
	return filepath.Join(dir, name), nil
}

func CreateFile(dir, name string) (string, error) {
	path, err := resolve(dir, name)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	return path, file.Close()
}

func CreateFolder(dir, name string) (string, error) {
	path, err := resolve(dir, name)
	if err != nil {
		return "", err
	}
	return path, os.MkdirAll(path, 0o755)
}

func Rename(path, newName string) (string, error) {
	target, err := resolve(filepath.Dir(path), newName)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("%s already exists", filepath.Base(target))
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	return target, os.Rename(path, target)
}

func MoveToTrash(path, trashDir string) error {
	if err := os.MkdirAll(trashDir, 0o755); err != nil {
		return err
	}
	return os.Rename(path, freeName(trashDir, filepath.Base(path)))
}

func freeName(dir, name string) string {
	candidate := filepath.Join(dir, name)
	if _, err := os.Lstat(candidate); err != nil {
		return candidate
	}
	ext := filepath.Ext(name)
	return filepath.Join(dir, fmt.Sprintf("%s %s%s", strings.TrimSuffix(name, ext), time.Now().Format("15.04.05.000"), ext))
}

func TrashDir() string {
	home, _ := os.UserHomeDir()
	if mac := filepath.Join(home, ".Trash"); isDir(mac) {
		return mac
	}
	return filepath.Join(home, ".local", "share", "Trash", "files")
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// FolderOf is the path itself when it is a folder, else the folder holding it.
func FolderOf(path string) string {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return path
	}
	return filepath.Dir(path)
}

// Moved is where path ends up when from is renamed to to, if path is from or inside it.
func Moved(path, from, to string) (string, bool) {
	rest, ok := strings.CutPrefix(path, from)
	if !ok || rest != "" && !strings.HasPrefix(rest, string(filepath.Separator)) {
		return "", false
	}
	return to + rest, true
}
