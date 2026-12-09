package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

const callTimeout = 5 * time.Second

type Client struct {
	Events chan Diagnostics

	wmu sync.Mutex
	w   io.Writer

	mu      sync.Mutex
	next    int
	pending map[int]chan rawMsg

	closeFn    func()
	settings   json.RawMessage
	formatting formatting
}

func NewClient(r io.Reader, w io.Writer) *Client {
	c := &Client{Events: make(chan Diagnostics, 64), w: w, pending: map[int]chan rawMsg{}, closeFn: func() {}}
	go c.readLoop(bufio.NewReader(r))
	return c
}

func Start(root string, argv []string, settings json.RawMessage) (*Client, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root
	cmd.Stderr = io.Discard
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := NewClient(out, in)
	c.closeFn = func() { in.Close(); cmd.Process.Kill(); cmd.Wait() }
	if err := c.initialize(root, settings); err != nil {
		c.closeFn()
		return nil, fmt.Errorf("%s: %w", argv[0], err)
	}
	return c, nil
}

func (c *Client) initialize(root string, settings json.RawMessage) error {
	c.settings = settings
	params := map[string]any{
		"processId": os.Getpid(),
		"rootUri":   pathToURI(root),
		"workspaceFolders": []any{
			map[string]any{"uri": pathToURI(root), "name": "root"},
		},
		"capabilities": map[string]any{
			"textDocument": map[string]any{
				"hover":          map[string]any{"contentFormat": []string{"markdown", "plaintext"}},
				"definition":     map[string]any{"linkSupport": true},
				"documentSymbol": map[string]any{"hierarchicalDocumentSymbolSupport": true},
				"completion":     map[string]any{"completionItem": map[string]any{"snippetSupport": true}},
				"codeAction": map[string]any{
					"dataSupport":    true,
					"resolveSupport": map[string]any{"properties": []string{"edit"}},
				},
				"publishDiagnostics": map[string]any{"tagSupport": map[string]any{"valueSet": []int{TagUnnecessary, TagDeprecated}}},
				"synchronization":    map[string]any{"didSave": true},
				"formatting":         map[string]any{},
				"onTypeFormatting":   map[string]any{},
			},
			"workspace": map[string]any{"configuration": true, "workspaceFolders": true},
		},
	}
	if settings != nil {
		params["initializationOptions"] = settings
	}
	reply, err := c.call("initialize", params)
	if err != nil {
		return err
	}
	c.formatting = readFormatting(reply)
	if err := c.notify("initialized", map[string]any{}); err != nil || settings == nil {
		return err
	}
	return c.notify("workspace/didChangeConfiguration", map[string]any{"settings": settings})
}

func (c *Client) Close() {
	c.call("shutdown", nil)
	c.notify("exit", nil)
	c.closeFn()
}

func (c *Client) send(v any) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return writeMessage(c.w, v)
}

func (c *Client) notify(method string, params any) error {
	return c.send(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

var errServerExited = errors.New("language server exited")

func (c *Client) call(method string, params any) (json.RawMessage, error) {
	id, replies := c.register()
	defer c.unregister(id)
	if err := c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return nil, err
	}
	return awaitReply(method, replies)
}

func (c *Client) register() (int, chan rawMsg) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	replies := make(chan rawMsg, 1)
	c.pending[c.next] = replies
	return c.next, replies
}

func (c *Client) unregister(id int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending, id)
}

func awaitReply(method string, replies chan rawMsg) (json.RawMessage, error) {
	select {
	case reply, open := <-replies:
		if !open {
			return nil, errServerExited
		}
		return reply.Result, reply.err()
	case <-time.After(callTimeout):
		return nil, fmt.Errorf("%s timed out", method)
	}
}

func (c *Client) readLoop(r *bufio.Reader) {
	defer c.failPending()
	for {
		body, err := readMessage(r)
		if err != nil {
			return
		}
		var m rawMsg
		if json.Unmarshal(body, &m) != nil {
			continue
		}
		switch {
		case m.Method != "" && m.ID != nil:
			c.answerServer(m)
		case m.Method == "textDocument/publishDiagnostics":
			c.publish(m.Params)
		case m.Method == "":
			c.deliver(m)
		}
	}
}

func (c *Client) deliver(m rawMsg) {
	id, err := strconv.Atoi(string(m.ID))
	if err != nil {
		return
	}
	c.mu.Lock()
	ch := c.pending[id]
	c.mu.Unlock()
	if ch != nil {
		ch <- m
	}
}

func (c *Client) failPending() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
}

func (c *Client) publish(params json.RawMessage) {
	var p struct {
		URI         string       `json:"uri"`
		Diagnostics []Diagnostic `json:"diagnostics"`
	}
	if json.Unmarshal(params, &p) == nil {
		c.Events <- Diagnostics{uriToPath(p.URI), p.Diagnostics}
	}
}

func (c *Client) answerServer(m rawMsg) {
	var result any
	if m.Method == "workspace/configuration" {
		var p struct{ Items []json.RawMessage }
		json.Unmarshal(m.Params, &p)
		answers := make([]any, len(p.Items))
		for i := range answers {
			answers[i] = c.settings
		}
		result = answers
	}
	c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result})
}

func doc(path string) map[string]any { return map[string]any{"uri": pathToURI(path)} }

func (c *Client) DidOpen(path, lang, text string) error {
	return c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": pathToURI(path), "languageId": lang, "version": 1, "text": text,
	}})
}

func (c *Client) DidChange(path string, version int, text string) error {
	return c.notify("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": pathToURI(path), "version": version},
		"contentChanges": []any{map[string]any{"text": text}},
	})
}

func (c *Client) DidClose(path string) error {
	return c.notify("textDocument/didClose", map[string]any{"textDocument": doc(path)})
}

func (c *Client) Hover(path string, pos Position) (string, error) {
	raw, err := c.call("textDocument/hover", map[string]any{"textDocument": doc(path), "position": pos})
	return hoverText(raw), err
}

func (c *Client) Symbols(path string) ([]Symbol, error) {
	raw, err := c.call("textDocument/documentSymbol", map[string]any{"textDocument": doc(path)})
	return symbols(raw), err
}

func (c *Client) Definition(path string, pos Position) ([]Location, error) {
	raw, err := c.call("textDocument/definition", map[string]any{"textDocument": doc(path), "position": pos})
	return locations(raw), err
}
