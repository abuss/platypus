// Package search finds text in every file below a folder.
package search

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	maxMatches  = 500
	binaryProbe = 8000
	leadRunes   = 30
	shownLead   = 12
	cut         = "…"
)

type Match struct {
	Path      string
	Line, Col int
	Text      string
}

type FoundMsg struct {
	Query   string
	Matches []Match
}

type Search struct {
	root, folder, query string
	cancel              context.CancelFunc
}

func New(root, folder string) *Search {
	if folder == "" {
		folder = root
	}
	return &Search{root: root, folder: folder, cancel: func() {}}
}

// For starts a search for query, stopping the one before; nil when nothing new is asked.
func (s *Search) For(query string) tea.Cmd {
	if query == s.query {
		return nil
	}
	s.Stop()
	s.query = query
	if query == "" {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	root, folder := s.root, s.folder
	return func() tea.Msg { return FoundMsg{query, find(ctx, root, folder, query)} }
}

func (s *Search) Stop() { s.cancel() }

func find(ctx context.Context, root, folder, query string) []Match {
	needle := []byte(strings.ToLower(query))
	var matches []Match
	filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case ctx.Err() != nil || len(matches) >= maxMatches:
			return filepath.SkipAll
		case err != nil:
			return nil
		case entry.IsDir() && entry.Name() == ".git":
			return filepath.SkipDir
		case !entry.IsDir():
			relative, _ := filepath.Rel(root, path)
			matches = append(matches, inFile(path, relative, needle)...)
		}
		return nil
	})
	if ctx.Err() != nil {
		return nil
	}
	return matches[:min(len(matches), maxMatches)]
}

func inFile(path, relative string, needle []byte) []Match {
	data, err := os.ReadFile(path)
	if err != nil || bytes.IndexByte(data[:min(len(data), binaryProbe)], 0) >= 0 || !bytes.Contains(bytes.ToLower(data), needle) {
		return nil
	}
	var matches []Match
	for i, line := range strings.Split(string(data), "\n") {
		at := strings.Index(strings.ToLower(line), string(needle))
		if at >= 0 {
			matches = append(matches, Match{relative, i + 1, utf16Length(line[:at]), around(line, at)})
		}
	}
	return matches
}

func utf16Length(text string) int { return len(utf16.Encode([]rune(text))) }

// around trims a line so the match stays in view when the line is long.
func around(line string, at int) string {
	lead := strings.TrimLeft(line[:at], " \t")
	rest := strings.TrimRight(line[at:], " \t\r")
	if runes := []rune(lead); len(runes) > leadRunes {
		lead = cut + string(runes[len(runes)-shownLead:])
	}
	return lead + rest
}
