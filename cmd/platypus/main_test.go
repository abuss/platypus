package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"platypus/config"
)

// platypus never parses kitty CSI-u input, so it must not negotiate the
// protocol; otherwise kitty-capable terminals send keys bubbletea drops.
func TestNeverNegotiatesKittyKeyboard(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "[>") {
		t.Fatal("main.go pushes the kitty keyboard protocol but nothing decodes CSI-u input")
	}
}

func TestTargetUsesOnDiskCasing(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "Mixed", "Case")
	os.MkdirAll(real, 0o755)
	os.WriteFile(filepath.Join(real, "Main.go"), nil, 0o644)
	lower := filepath.Join(dir, "mixed", "case", "main.go")
	if _, err := os.Stat(lower); err != nil {
		t.Skip("case-sensitive file system")
	}
	root, file, err := resolveTarget(lower)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(root, "/Mixed/Case") || !strings.HasSuffix(file, "/Mixed/Case/Main.go") {
		t.Fatalf("root %s file %s", root, file)
	}
}

func TestDirectoryTargetHasNoFile(t *testing.T) {
	dir := t.TempDir()
	root, file, err := resolveTarget(dir)
	if err != nil || file != "" || root == "" {
		t.Fatalf("root %q file %q err %v", root, file, err)
	}
}

func TestMissingTargetFails(t *testing.T) {
	if _, _, err := resolveTarget("/definitely/not/here"); err == nil {
		t.Fatal("expected error")
	}
}

func TestStartOpensTheTargetWithTheGivenConfig(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	m, err := start(filepath.Join(dir, "main.go"), t.TempDir())
	if err != nil || m == nil {
		t.Fatalf("start failed: %v", err)
	}
	m.Close()
	if _, err := start("/definitely/not/here", t.TempDir()); err == nil {
		t.Fatal("a missing target should fail")
	}
	broken := t.TempDir()
	os.WriteFile(filepath.Join(broken, "settings.json"), []byte("{not json"), 0o644)
	if _, err := start(dir, broken); err == nil {
		t.Fatal("a broken config should fail")
	}
}

func TestPlatConfigNeedsAConfigDirectory(t *testing.T) {
	t.Setenv("PLATYPUS_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("PLAT_CONFIG", filepath.Join(t.TempDir(), "config.toml"))
	if _, err := start(t.TempDir(), config.UserDir()); err == nil {
		t.Fatal("PLAT_CONFIG without a resolvable config directory should fail")
	}
}
