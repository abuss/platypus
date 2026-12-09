// Package search finds text in every file below a folder.
package search

import (
	"bufio"
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	maxMatches  = 500
	chunkSize   = 50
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

// FoundMsg carries one chunk of results; more chunks follow when Done is false.
type FoundMsg struct {
	Query   string
	Matches []Match
	Done    bool
}

type Search struct {
	root, folder, query string
	cancel              context.CancelFunc
	stream              *matchStream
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
	if cmd, ok := s.rgCommand(ctx, query); ok {
		return s.pump(s.openStream(ctx, cmd))
	}
	root, folder := s.root, s.folder
	return func() tea.Msg { return FoundMsg{query, find(ctx, root, folder, query), true} }
}

// Next asks for the chunk that follows the one just reported.
func (s *Search) Next(query string) tea.Cmd {
	if s.stream == nil || s.stream.query != query {
		return nil
	}
	return s.pump(s.stream)
}

func (s *Search) Stop() {
	s.cancel()
	s.stream = nil
}

// rgCommand builds a ripgrep run rooted at the search folder; rg only needs the
// folder's path relative to the root because the command runs there.
func (s *Search) rgCommand(ctx context.Context, query string) (*exec.Cmd, bool) {
	path, err := exec.LookPath("rg")
	if err != nil {
		return nil, false
	}
	args := []string{"--vimgrep", "--no-heading", "--no-messages", "--color=never", "--sort=path"}
	if query == strings.ToLower(query) {
		args = append(args, "-i", "-F")
	}
	target, err := filepath.Rel(s.root, s.folder)
	if err != nil {
		target = "."
	}
	cmd := exec.CommandContext(ctx, path, append(args, query, target)...)
	cmd.Dir = s.root
	return cmd, true
}

func (s *Search) openStream(ctx context.Context, cmd *exec.Cmd) *matchStream {
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}
	if err := cmd.Start(); err != nil {
		return nil
	}
	scan := bufio.NewScanner(out)
	scan.Buffer(make([]byte, 0, 64<<10), 1<<20)
	return &matchStream{ctx: ctx, cmd: cmd, scan: scan, query: s.query}
}

type matchStream struct {
	ctx      context.Context
	cmd      *exec.Cmd
	scan     *bufio.Scanner
	query    string
	seen     int
	finished bool
}

// pump reports the next chunk of matches, ending the stream when rg runs dry.
func (s *Search) pump(st *matchStream) tea.Cmd {
	if st == nil {
		return func() tea.Msg { return FoundMsg{s.query, nil, true} }
	}
	return func() tea.Msg {
		var got []Match
		for len(got) < chunkSize {
			line, ok := st.next()
			if !ok {
				s.closeStream(st)
				return FoundMsg{st.query, st.report(got), true}
			}
			got = append(got, line)
		}
		if st.seen+len(got) >= maxMatches {
			s.closeStream(st)
			return FoundMsg{st.query, st.report(got), true}
		}
		return FoundMsg{st.query, st.report(got), false}
	}
}

// report drops results from a search that was already replaced.
func (st *matchStream) report(got []Match) []Match {
	if st.ctx.Err() != nil {
		return nil
	}
	st.seen += len(got)
	return got
}

func (s *Search) closeStream(st *matchStream) {
	if st.finished {
		return
	}
	st.finished = true
	st.cmd.Wait()
}

// next returns the next parseable ripgrep match line.
func (st *matchStream) next() (Match, bool) {
	for st.scan.Scan() {
		if m, ok := parseVim(st.scan.Text()); ok {
			return m, true
		}
	}
	return Match{}, false
}

// parseVim reads one "--vimgrep" line: path:line:column:text.
func parseVim(line string) (Match, bool) {
	path, rest, ok := strings.Cut(line, ":")
	if !ok {
		return Match{}, false
	}
	rowText, rest, ok := strings.Cut(rest, ":")
	if !ok {
		return Match{}, false
	}
	colText, text, _ := strings.Cut(rest, ":")
	row, err := strconv.Atoi(rowText)
	if err != nil {
		return Match{}, false
	}
	at, err := strconv.Atoi(colText)
	if err != nil || at < 1 || at > len(text)+1 {
		return Match{}, false
	}
	return Match{
		Path: strings.TrimPrefix(filepath.ToSlash(path), "./"),
		Line: row,
		Col:  utf16Length(text[:at-1]),
		Text: around(text, at-1),
	}, true
}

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
