package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func (r Range) EndCharacterOnStartLine() int {
	if r.End.Line == r.Start.Line {
		return r.End.Character
	}
	return math.MaxInt
}

type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

func (l Location) Path() string { return uriToPath(l.URI) }

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Tags     []int  `json:"tags"`
}

const (
	TagUnnecessary = 1
	TagDeprecated  = 2
)

func (d Diagnostic) Unnecessary() bool { return slices.Contains(d.Tags, TagUnnecessary) }

type Diagnostics struct {
	Path  string
	Items []Diagnostic
}

type rawMsg struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (m rawMsg) err() error {
	if m.Error == nil {
		return nil
	}
	return m.Error
}

func (e *rpcError) Error() string { return fmt.Sprintf("lsp error %d: %s", e.Code, e.Message) }

func pathToURI(p string) string { return (&url.URL{Scheme: "file", Path: p}).String() }

func uriToPath(u string) string {
	if parsed, err := url.Parse(u); err == nil && parsed.Scheme == "file" {
		return parsed.Path
	}
	return u
}

func writeMessage(w io.Writer, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	headers, err := readHeaders(r)
	if err != nil {
		return nil, err
	}
	length, err := strconv.Atoi(headers["Content-Length"])
	if err != nil {
		return nil, fmt.Errorf("bad Content-Length %q", headers["Content-Length"])
	}
	body := make([]byte, length)
	_, err = io.ReadFull(r, body)
	return body, err
}

func readHeaders(r *bufio.Reader) (map[string]string, error) {
	headers := map[string]string{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		name, value, found := strings.Cut(strings.TrimSpace(line), ":")
		if !found {
			return headers, nil
		}
		headers[name] = strings.TrimSpace(value)
	}
}

func oneOrMany(raw json.RawMessage) []json.RawMessage {
	var many []json.RawMessage
	if json.Unmarshal(raw, &many) == nil {
		return many
	}
	return []json.RawMessage{raw}
}

type markedString string

func (m *markedString) UnmarshalJSON(data []byte) error {
	var plain string
	if json.Unmarshal(data, &plain) == nil {
		*m = markedString(plain)
		return nil
	}
	var markup struct{ Value string }
	err := json.Unmarshal(data, &markup)
	*m = markedString(markup.Value)
	return err
}

func hoverText(raw json.RawMessage) string {
	var hover struct{ Contents json.RawMessage }
	json.Unmarshal(raw, &hover)
	var parts []string
	for _, item := range oneOrMany(hover.Contents) {
		var text markedString
		json.Unmarshal(item, &text)
		parts = append(parts, string(text))
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

type locationOrLink struct {
	URI                  string `json:"uri"`
	Range                Range  `json:"range"`
	TargetURI            string `json:"targetUri"`
	TargetSelectionRange Range  `json:"targetSelectionRange"`
}

func (l locationOrLink) location() Location {
	if l.TargetURI != "" {
		return Location{l.TargetURI, l.TargetSelectionRange}
	}
	return Location{l.URI, l.Range}
}

func locations(raw json.RawMessage) []Location {
	var out []Location
	for _, item := range oneOrMany(raw) {
		var l locationOrLink
		json.Unmarshal(item, &l)
		if loc := l.location(); loc.URI != "" {
			out = append(out, loc)
		}
	}
	return out
}

type Symbol struct {
	Name     string
	Kind     string
	Path     string
	Position Position
	Span     Range
}

var symbolKinds = map[int]string{
	2: "module", 3: "namespace", 4: "package", 5: "class", 6: "method", 7: "property",
	8: "field", 9: "constructor", 10: "enum", 11: "interface", 12: "function",
	13: "variable", 14: "constant", 22: "enum member", 23: "struct", 26: "type parameter",
}

type documentSymbol struct {
	Name           string           `json:"name"`
	Kind           int              `json:"kind"`
	Range          *Range           `json:"range"`
	SelectionRange *Range           `json:"selectionRange"`
	Location       *Location        `json:"location"`
	Children       []documentSymbol `json:"children"`
}

func (d documentSymbol) position() Position {
	if d.SelectionRange != nil {
		return d.SelectionRange.Start
	}
	if d.Location != nil {
		return d.Location.Range.Start
	}
	return Position{}
}

func (d documentSymbol) span() Range {
	if d.Range != nil {
		return *d.Range
	}
	if d.Location != nil {
		return d.Location.Range
	}
	return Range{}
}

func symbols(raw json.RawMessage) []Symbol {
	var found []documentSymbol
	json.Unmarshal(raw, &found)
	var out []Symbol
	var walk func(items []documentSymbol, parent string)
	walk = func(items []documentSymbol, parent string) {
		for _, d := range items {
			name := d.Name
			if parent != "" {
				name = parent + "." + d.Name
			}
			out = append(out, Symbol{Name: name, Kind: symbolKinds[d.Kind], Position: d.position(), Span: d.span()})
			walk(d.Children, name)
		}
	}
	walk(found, "")
	return out
}
