package lsp

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"platypus/config"
)

type Server struct {
	ID       string
	Lang     string
	Cmd      []string
	Install  []string
	Fallback []string
	Markers  []string
	Root     string
	Settings json.RawMessage
}

func (s Server) Key() string { return s.ID + "\x00" + s.Root }

var languages config.Languages

func init() { Configure(config.Builtin().Languages) }

func Configure(l config.Languages) { languages = l }

func ForPath(path string) (Server, bool) {
	fileType, ok := languages.Extensions[strings.ToLower(filepath.Ext(path))]
	command := languages.Servers[fileType.Server]
	srv := Server{ID: fileType.Server, Lang: fileType.LanguageID, Cmd: command, Install: languages.Install[fileType.Server], Fallback: languages.Fallback[fileType.Server], Markers: languages.Roots[fileType.Server], Settings: languages.Settings[fileType.Server]}
	return srv, ok && len(command) > 0
}
