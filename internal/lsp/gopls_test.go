package lsp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRealGopls(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(undefinedVar)\n}\n"
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte(src), 0o644)

	c, err := Start(dir, []string{"gopls"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.DidOpen(path, "go", src)

	hover, err := c.Hover(path, Position{5, 6})
	if err != nil || !strings.Contains(hover, "Println") {
		t.Fatalf("hover %q err %v", hover, err)
	}
	locs, err := c.Definition(path, Position{5, 6})
	if err != nil || len(locs) == 0 || !strings.HasSuffix(locs[0].Path(), "fmt/print.go") {
		t.Fatalf("definition %+v err %v", locs, err)
	}
	select {
	case d := <-c.Events:
		if len(d.Items) == 0 || !strings.Contains(d.Items[0].Message, "undefinedVar") {
			t.Fatalf("diagnostics %+v", d)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("no diagnostics from gopls")
	}
}
