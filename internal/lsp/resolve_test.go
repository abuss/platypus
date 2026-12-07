package lsp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectToolsComeBeforePATH(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "node_modules", ".bin")
	os.MkdirAll(bin, 0o755)
	local := filepath.Join(bin, "sh")
	os.WriteFile(local, []byte("#!/bin/sh\n"), 0o755)
	if got, err := Resolve(root, "sh"); err != nil || got != local {
		t.Fatalf("got %q %v, want the project's own %q", got, err, local)
	}
	if got, err := Resolve(t.TempDir(), "sh"); err != nil || got == local {
		t.Fatalf("without a project copy, PATH should be used: %q %v", got, err)
	}
	if _, err := Resolve(root, "platypus-test-no-such-program"); err == nil {
		t.Fatal("a program found nowhere should be an error")
	}
}

func TestProjectRootIsTheNearestFolderWithAMarker(t *testing.T) {
	open := t.TempDir()
	app := filepath.Join(open, "examples", "api")
	os.MkdirAll(filepath.Join(app, "src", "deep"), 0o755)
	os.WriteFile(filepath.Join(app, "package.json"), []byte("{}"), 0o644)
	markers := []string{"tsconfig.json", "package.json"}
	cases := map[string]string{
		filepath.Join(app, "src", "deep", "x.ts"): app,
		filepath.Join(app, "index.ts"):            app,
		filepath.Join(open, "loose.ts"):           open,
	}
	for file, want := range cases {
		if got := ProjectRoot(file, open, markers); got != want {
			t.Errorf("%s: root %s, want %s", file, got, want)
		}
	}
	os.WriteFile(filepath.Join(filepath.Dir(open), "package.json"), []byte("{}"), 0o644)
	if got := ProjectRoot(filepath.Join(open, "loose.ts"), open, markers); got != open {
		t.Fatalf("never climb above the opened folder, got %s", got)
	}
}
