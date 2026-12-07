package icons

import (
	"testing"

	"platypus/config"
)

func TestIconsComeFromConfig(t *testing.T) {
	Configure(config.Icons{
		Folder:      config.Icon{Glyph: "D", Color: "#111"},
		FolderOpen:  config.Icon{Glyph: "O", Color: "#111"},
		File:        config.Icon{Glyph: "F", Color: "#111"},
		ByName:      map[string]config.Icon{"makefile": {Glyph: "M"}},
		ByExtension: map[string]config.Icon{".go": {Glyph: "G"}},
	})
	defer Configure(config.Default().Icons)

	cases := []struct {
		path      string
		dir, open bool
		want      string
	}{
		{"x/main.go", false, false, "G"},
		{"Makefile", false, false, "M"},
		{"README", false, false, "F"},
		{"src", true, false, "D"},
		{"src", true, true, "O"},
	}
	for _, c := range cases {
		if got := For(c.path, c.dir, c.open).Glyph; got != c.want {
			t.Errorf("%s: got %q want %q", c.path, got, c.want)
		}
	}
}
