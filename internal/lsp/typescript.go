package lsp

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var typescriptLib = filepath.Join("typescript", "lib")

// tsserver is what typescript-language-server drives; TypeScript 7, the
// native rewrite, no longer ships it.
const tsserver = "tsserver.js"

// WithTypeScript adds tsserver.path to typescript-language-server's settings
// when the workspace has no TypeScript of its own, since the server will not
// look for a global one: first the TypeScript installed beside the server,
// then bun's global one, passing over any without tsserver.js.
func WithTypeScript(settings json.RawMessage, root, program, home string) json.RawMessage {
	if exists(filepath.Join(root, "node_modules", typescriptLib)) {
		return settings
	}
	options := map[string]any{}
	if len(settings) > 0 && json.Unmarshal(settings, &options) != nil {
		return settings
	}
	if _, chosen := options["tsserver"]; chosen {
		return settings
	}
	for _, lib := range []string{besideServer(program), filepath.Join(home, ".bun", "install", "global", "node_modules", typescriptLib)} {
		if lib != "" && exists(filepath.Join(lib, tsserver)) {
			options["tsserver"] = map[string]string{"path": lib}
			added, _ := json.Marshal(options)
			return added
		}
	}
	return settings
}

// besideServer is the TypeScript in the node_modules folder the server itself was installed into.
func besideServer(program string) string {
	real, err := filepath.EvalSymlinks(program)
	if err != nil {
		return ""
	}
	for dir := filepath.Dir(real); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if filepath.Base(dir) == "node_modules" {
			return filepath.Join(dir, typescriptLib)
		}
	}
	return ""
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
