package lsp

import (
	"bufio"
	"encoding/json"
	"io"
	"reflect"
	"testing"
)

type fakeServer struct {
	t       *testing.T
	in      *bufio.Reader
	out     io.Writer
	results map[string]string
	got     chan rawMsg
}

func newPair(t *testing.T, results map[string]string) (*Client, *fakeServer) {
	cr, sw := io.Pipe()
	sr, cw := io.Pipe()
	s := &fakeServer{t, bufio.NewReader(sr), sw, results, make(chan rawMsg, 32)}
	go s.loop()
	c := NewClient(cr, cw)
	t.Cleanup(func() { cw.Close(); sw.Close() })
	return c, s
}

func (s *fakeServer) loop() {
	for {
		body, err := readMessage(s.in)
		if err != nil {
			return
		}
		var m rawMsg
		json.Unmarshal(body, &m)
		s.got <- m
		if m.ID != nil && m.Method != "" {
			res, ok := s.results[m.Method]
			if !ok {
				res = "null"
			}
			writeMessage(s.out, map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": json.RawMessage(res)})
		}
	}
}

func (s *fakeServer) send(v any) { writeMessage(s.out, v) }

func (s *fakeServer) next(method string) rawMsg {
	for m := range s.got {
		if m.Method == method {
			return m
		}
	}
	s.t.Fatalf("no %s", method)
	return rawMsg{}
}

func TestHoverFormats(t *testing.T) {
	cases := map[string]string{
		`{"contents":{"kind":"markdown","value":"func Foo()"}}`: "func Foo()",
		`{"contents":"plain"}`:                             "plain",
		`{"contents":["a",{"language":"go","value":"b"}]}`: "a\n\nb",
		`null`: "",
	}
	for raw, want := range cases {
		c, _ := newPair(t, map[string]string{"textDocument/hover": raw})
		got, err := c.Hover("/x/a.go", Position{1, 2})
		if err != nil || got != want {
			t.Errorf("%s: got %q err %v", raw, got, err)
		}
	}
}

func TestDefinitionFormats(t *testing.T) {
	loc := `{"uri":"file:///x/b.go","range":{"start":{"line":3,"character":4},"end":{"line":3,"character":7}}}`
	link := `{"targetUri":"file:///x/b.go","targetRange":{"start":{"line":0,"character":0},"end":{"line":9,"character":0}},"targetSelectionRange":{"start":{"line":3,"character":4},"end":{"line":3,"character":7}}}`
	for _, raw := range []string{loc, "[" + loc + "]", "[" + link + "]"} {
		c, _ := newPair(t, map[string]string{"textDocument/definition": raw})
		locs, err := c.Definition("/x/a.go", Position{})
		if err != nil || len(locs) != 1 || locs[0].Path() != "/x/b.go" || locs[0].Range.Start != (Position{3, 4}) {
			t.Errorf("%s: %+v %v", raw, locs, err)
		}
	}
}

func TestDiagnosticsAndServerRequests(t *testing.T) {
	c, s := newPair(t, nil)

	s.send(map[string]any{"jsonrpc": "2.0", "id": 7, "method": "workspace/configuration",
		"params": map[string]any{"items": []any{map[string]any{}, map[string]any{}}}})
	s.send(map[string]any{"jsonrpc": "2.0", "method": "textDocument/publishDiagnostics",
		"params": map[string]any{"uri": "file:///x/a.go", "diagnostics": []any{
			map[string]any{"range": map[string]any{"start": map[string]any{"line": 2, "character": 1}}, "severity": 1, "message": "boom"},
		}}})
	ev := <-c.Events
	if ev.Path != "/x/a.go" || len(ev.Items) != 1 || ev.Items[0].Message != "boom" || ev.Items[0].Range.Start.Line != 2 {
		t.Fatalf("diagnostics %+v", ev)
	}
	reply := <-s.got
	if string(reply.ID) != "7" || string(reply.Result) != "[null,null]" {
		t.Fatalf("config reply id=%s result=%s", reply.ID, reply.Result)
	}
}

func TestDocumentSync(t *testing.T) {
	c, s := newPair(t, nil)
	c.DidOpen("/x/a.go", "go", "package a")
	c.DidChange("/x/a.go", 2, "package b")
	open := s.next("textDocument/didOpen")
	change := s.next("textDocument/didChange")
	var p struct {
		TextDocument struct {
			URI     string
			Version int
		}
		ContentChanges []struct{ Text string }
	}
	json.Unmarshal(change.Params, &p)
	if p.TextDocument.URI != "file:///x/a.go" || p.TextDocument.Version != 2 || p.ContentChanges[0].Text != "package b" {
		t.Fatalf("change %s", change.Params)
	}
	if len(open.Params) == 0 {
		t.Fatal("didOpen without params")
	}
}

func TestForPath(t *testing.T) {
	if s, ok := ForPath("a/main.go"); !ok || s.Lang != "go" || s.Cmd[0] != "gopls" {
		t.Fatalf("go: %+v", s)
	}
	if s, _ := ForPath("x.tsx"); s.Lang != "typescriptreact" || s.ID != "typescript" {
		t.Fatalf("tsx: %+v", s)
	}
	if _, ok := ForPath("notes.txt"); ok {
		t.Fatal("txt has no server")
	}
}

func TestSymbolsFlattenTheHierarchyAndAcceptFlatLists(t *testing.T) {
	nested := json.RawMessage(`[{"name":"Server","kind":23,"range":{"start":{"line":3},"end":{"line":20}},"selectionRange":{"start":{"line":3,"character":5}},"children":[{"name":"Start","kind":6,"selectionRange":{"start":{"line":7,"character":1}}}]}]`)
	got := symbols(nested)
	if len(got) != 2 || got[1].Name != "Server.Start" || got[1].Kind != "method" || got[1].Position.Line != 7 || got[0].Span.End.Line != 20 {
		t.Fatalf("nested %+v", got)
	}
	flat := json.RawMessage(`[{"name":"main","kind":12,"location":{"uri":"file:///x.go","range":{"start":{"line":2,"character":5}}}}]`)
	if got := symbols(flat); len(got) != 1 || got[0].Kind != "function" || got[0].Position.Line != 2 || got[0].Span.Start.Line != 2 {
		t.Fatalf("flat %+v", got)
	}
}

func TestCompletionsAcceptAListOrBareItemsAndPreferTheEditText(t *testing.T) {
	list := json.RawMessage(`{"isIncomplete":false,"items":[
		{"label":"Println","kind":3,"detail":"func(a ...any)","sortText":"0002","textEdit":{"range":{},"newText":"Println"}},
		{"label":"Printf","kind":3,"sortText":"0001","insertText":"Printf"},
		{"label":"snippet","kind":15,"insertText":"for ${1:i} := range ${2:x}","insertTextFormat":2}]}`)
	got := completions(list)
	want := []CompletionItem{
		{Label: "Printf", Kind: "function", Insert: "Printf"},
		{Label: "Println", Kind: "function", Detail: "func(a ...any)", Insert: "Println", From: &Position{}},
		{Label: "snippet", Kind: "snippet", Insert: "for ${1:i} := range ${2:x}", Snippet: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if bare := completions(json.RawMessage(`[{"label":"x"}]`)); len(bare) != 1 || bare[0].Insert != "x" {
		t.Fatalf("bare %+v", bare)
	}
}

func TestServerSettingsGoOutAtStartAndOnRequest(t *testing.T) {
	c, s := newPair(t, nil)
	settings := json.RawMessage(`{"usePlaceholders":true}`)
	go c.initialize("/r", settings)
	var init struct {
		InitializationOptions json.RawMessage `json:"initializationOptions"`
		Capabilities          struct {
			TextDocument struct {
				Completion struct {
					CompletionItem struct {
						SnippetSupport bool `json:"snippetSupport"`
					} `json:"completionItem"`
				} `json:"completion"`
			} `json:"textDocument"`
		} `json:"capabilities"`
	}
	json.Unmarshal(s.next("initialize").Params, &init)
	if string(init.InitializationOptions) != string(settings) || !init.Capabilities.TextDocument.Completion.CompletionItem.SnippetSupport {
		t.Fatalf("initialize %+v", init)
	}
	var changed struct{ Settings json.RawMessage }
	json.Unmarshal(s.next("workspace/didChangeConfiguration").Params, &changed)
	if string(changed.Settings) != string(settings) {
		t.Fatalf("didChangeConfiguration %s", changed.Settings)
	}
	s.send(map[string]any{"jsonrpc": "2.0", "id": 99, "method": "workspace/configuration", "params": map[string]any{"items": []any{map[string]any{"section": "gopls"}}}})
	for m := range s.got {
		if m.ID != nil && m.Method == "" {
			if string(m.Result) != `[{"usePlaceholders":true}]` {
				t.Fatalf("configuration answer %s", m.Result)
			}
			return
		}
	}
}

func TestItemsWithDataAreResolvedForTheirFullInsertText(t *testing.T) {
	c, s := newPair(t, map[string]string{
		"textDocument/completion": `{"items":[{"label":"filter","kind":2,"data":{"cacheId":7}},{"label":"plain","kind":6}]}`,
		"completionItem/resolve":  `{"label":"filter","kind":2,"insertText":"filter(${1:predicate})","insertTextFormat":2}`,
	})
	items, _ := c.Completion("/x/a.ts", Position{})
	if !items[0].NeedsResolve() || items[1].NeedsResolve() {
		t.Fatalf("only items carrying data need resolving: %+v", items)
	}
	resolved, err := c.ResolveCompletion(items[0])
	if err != nil || resolved.Insert != "filter(${1:predicate})" || !resolved.Snippet || resolved.NeedsResolve() {
		t.Fatalf("resolved %+v err %v", resolved, err)
	}
	var sent struct{ Data json.RawMessage }
	json.Unmarshal(s.next("completionItem/resolve").Params, &sent)
	if string(sent.Data) != `{"cacheId":7}` {
		t.Fatalf("the original item goes back to the server, got data %s", sent.Data)
	}
}

func TestEditRangesSayWhereTheReplacementStarts(t *testing.T) {
	raw := json.RawMessage(`{"items":[
		{"label":"a","textEdit":{"range":{"start":{"line":1,"character":2},"end":{"line":1,"character":7}},"newText":".filter($1)"}},
		{"label":"b","textEdit":{"insert":{"start":{"line":4,"character":5},"end":{"line":4,"character":6}},"replace":{"start":{"line":4,"character":5},"end":{"line":4,"character":9}},"newText":"b"}},
		{"label":"c","insertText":"c"}]}`)
	items := completions(raw)
	if items[0].From == nil || *items[0].From != (Position{1, 2}) || items[1].From == nil || *items[1].From != (Position{4, 5}) || items[2].From != nil {
		t.Fatalf("from %v %v %v", items[0].From, items[1].From, items[2].From)
	}
}

func TestDocumentationComesAsTextOrMarkup(t *testing.T) {
	items := completions(json.RawMessage(`[
		{"label":"a","documentation":"plain words"},
		{"label":"b","documentation":{"kind":"markdown","value":"**bold** words"}},
		{"label":"c"}]`))
	if items[0].Documentation != "plain words" || items[1].Documentation != "**bold** words" || items[2].Documentation != "" {
		t.Fatalf("%q %q %q", items[0].Documentation, items[1].Documentation, items[2].Documentation)
	}
}
