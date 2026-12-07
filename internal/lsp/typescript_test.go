package lsp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func globalNpm(t *testing.T) (program, lib string) {
	t.Helper()
	prefix := t.TempDir()
	cli := filepath.Join(prefix, "lib", "node_modules", "typescript-language-server", "lib", "cli.mjs")
	lib = filepath.Join(prefix, "lib", "node_modules", "typescript", "lib")
	os.MkdirAll(filepath.Dir(cli), 0o755)
	os.MkdirAll(lib, 0o755)
	os.WriteFile(cli, nil, 0o755)
	os.WriteFile(filepath.Join(lib, "tsserver.js"), nil, 0o644)
	program = filepath.Join(prefix, "bin", "typescript-language-server")
	os.MkdirAll(filepath.Dir(program), 0o755)
	os.Symlink(cli, program)
	return program, lib
}

func TestTheServerIsToldWhereAGlobalTypeScriptIsWhenTheWorkspaceHasNone(t *testing.T) {
	program, lib := globalNpm(t)
	got := WithTypeScript(json.RawMessage(`{"completions":{"completeFunctionCalls":true}}`), t.TempDir(), program, t.TempDir())
	var settings struct {
		Completions map[string]bool   `json:"completions"`
		TSServer    map[string]string `json:"tsserver"`
	}
	lib, _ = filepath.EvalSymlinks(lib)
	if json.Unmarshal(got, &settings) != nil || settings.TSServer["path"] != lib || !settings.Completions["completeFunctionCalls"] {
		t.Fatalf("got %s", got)
	}
}

func TestTheWorkspacesOwnTypeScriptAndAChosenPathAreLeftAlone(t *testing.T) {
	program, _ := globalNpm(t)
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "node_modules", "typescript", "lib"), 0o755)
	if got := WithTypeScript(json.RawMessage(`{}`), root, program, t.TempDir()); string(got) != `{}` {
		t.Fatalf("workspace has its own: %s", got)
	}
	chosen := json.RawMessage(`{"tsserver":{"path":"/mine"}}`)
	if got := WithTypeScript(chosen, t.TempDir(), program, t.TempDir()); string(got) != string(chosen) {
		t.Fatalf("a chosen path stays: %s", got)
	}
}

func TestBunsGlobalTypeScriptIsTheLastResort(t *testing.T) {
	home := t.TempDir()
	lib := filepath.Join(home, ".bun", "install", "global", "node_modules", "typescript", "lib")
	os.MkdirAll(lib, 0o755)
	os.WriteFile(filepath.Join(lib, "tsserver.js"), nil, 0o644)
	got := WithTypeScript(nil, t.TempDir(), filepath.Join(t.TempDir(), "typescript-language-server"), home)
	if want := `{"tsserver":{"path":` + string(must(json.Marshal(lib))) + `}}`; string(got) != want {
		t.Fatalf("got %s", got)
	}
}

func must(b []byte, _ error) []byte { return b }

func TestATypeScriptWithoutTsserverIsPassedOver(t *testing.T) {
	program, lib := globalNpm(t)
	os.Remove(filepath.Join(lib, "tsserver.js"))
	home := t.TempDir()
	bun := filepath.Join(home, ".bun", "install", "global", "node_modules", "typescript", "lib")
	os.MkdirAll(bun, 0o755)
	os.WriteFile(filepath.Join(bun, "tsserver.js"), nil, 0o644)
	if got := WithTypeScript(nil, t.TempDir(), program, home); string(got) != `{"tsserver":{"path":`+string(must(json.Marshal(bun)))+`}}` {
		t.Fatalf("TypeScript 7 has no tsserver.js, so bun's is used: %s", got)
	}
}
