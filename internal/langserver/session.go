package langserver

import (
	"cmp"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/lsp"
	"platypus/internal/theme"
)

type status int

const (
	notStarted status = iota
	starting
	running
	unavailable
	installing
	failed
)

const installingLabel = "installing"

type server struct {
	status  status
	client  *lsp.Client
	failure string
	name    string
}

type Session struct {
	root       string
	servers    map[string]server
	synced     map[*editor.Model]int
	roots      map[string]string
	diags      map[string][]lsp.Diagnostic
	spinner    spinner.Model
	hover      hover
	md         map[int]*glamour.TermRenderer
	described  struct{ key, text string }
	restarting map[string]bool
}

type Effect struct {
	Status        string
	Jump          *lsp.Location
	Symbols       *Symbols
	Completions   *Completions
	Resolved      *Resolved
	Signature     *Signature
	Missing       *lsp.Server
	Save          *editor.Model
	Actions       *Actions
	WorkspaceEdit *WorkspaceEdit
	Workspace     *WorkspaceSymbols
	// Restarted names a server that is back after a restart, RestartFailed one that did not come back.
	Restarted     string
	RestartFailed string
}

type (
	startedMsg struct {
		srv     lsp.Server
		tried   int
		earlier []string
		client  *lsp.Client
		err     error
	}
	DiagnosticsMsg struct {
		client *lsp.Client
		d      lsp.Diagnostics
	}
	missingMsg   struct{ srv lsp.Server }
	installedMsg struct {
		srv lsp.Server
		out []byte
		err error
	}
)

func New(root string) *Session {
	return &Session{
		root:       root,
		servers:    map[string]server{},
		md:         map[int]*glamour.TermRenderer{},
		synced:     map[*editor.Model]int{},
		roots:      map[string]string{},
		restarting: map[string]bool{},
		diags:      map[string][]lsp.Diagnostic{},
		spinner:    spinner.New(spinner.WithSpinner(spinner.MiniDot)),
	}
}

func (s *Session) client(e *editor.Model) *lsp.Client {
	srv, _ := s.serverFor(e)
	return s.servers[srv.Key()].client
}

func (s *Session) Opened(e *editor.Model) tea.Cmd {
	applyDiags(e, s.diags[e.Path])
	srv, ok := s.serverFor(e)
	if !ok {
		return nil
	}
	switch current := s.servers[srv.Key()]; current.status {
	case running:
		s.didOpen(current.client, srv, e)
	case notStarted:
		return s.start(srv)
	case unavailable:
		return s.Retry(e)
	}
	return nil
}

func (s *Session) Failure(e *editor.Model) (string, bool) {
	srv, ok := s.serverFor(e)
	current := s.servers[srv.Key()]
	return current.failure, ok && current.status == failed
}

// Restart starts a failed or running server again; a running one reopens its files.
func (s *Session) Restart(e *editor.Model) tea.Cmd {
	srv, ok := s.serverFor(e)
	current := s.servers[srv.Key()]
	switch {
	case !ok:
		return nil
	case current.status == failed:
		s.restarting[srv.Key()] = true
		return s.start(srv)
	case current.status == running:
		s.restarting[srv.Key()] = true
		s.unsync(srv)
		return tea.Batch(closeInBackground(current.client), s.start(srv))
	}
	return nil
}

func (s *Session) unsync(srv lsp.Server) {
	for e := range s.synced {
		if other, _ := s.serverFor(e); other.Key() == srv.Key() {
			delete(s.synced, e)
		}
	}
}

// closeInBackground shuts a client down off the update loop, as the server may be slow to answer.
func closeInBackground(c *lsp.Client) tea.Cmd {
	return func() tea.Msg {
		c.Close()
		return nil
	}
}

func (s *Session) serverFor(e *editor.Model) (lsp.Server, bool) {
	if e == nil {
		return lsp.Server{}, false
	}
	srv, ok := lsp.ForPath(e.Path)
	srv.Root = s.projectRoot(e.Path, srv.Markers)
	return srv, ok
}

// projectRoot is remembered per file, as looking it up stats the disk and runs on every redraw.
func (s *Session) projectRoot(path string, markers []string) string {
	root, known := s.roots[path]
	if !known {
		root = lsp.ProjectRoot(path, s.root, markers)
		s.roots[path] = root
	}
	return root
}

func (s *Session) Retry(e *editor.Model) tea.Cmd {
	if e == nil {
		return nil
	}
	srv, ok := s.serverFor(e)
	if !ok || s.servers[srv.Key()].status != unavailable {
		return nil
	}
	for _, argv := range candidates(srv) {
		if _, err := lsp.Resolve(srv.Root, argv[0]); err == nil {
			return s.start(srv)
		}
	}
	return nil
}

func candidates(srv lsp.Server) [][]string {
	if len(srv.Fallback) == 0 {
		return [][]string{srv.Cmd}
	}
	return [][]string{srv.Cmd, srv.Fallback}
}

func (s *Session) start(srv lsp.Server) tea.Cmd { return s.launch(srv, 0, nil) }

const typescriptServer = "typescript-language-server"

func (s *Session) launch(srv lsp.Server, from int, earlier []string) tea.Cmd {
	all := candidates(srv)
	for i := from; i < len(all); i++ {
		program, err := lsp.Resolve(srv.Root, all[i][0])
		if err != nil {
			continue
		}
		s.servers[srv.Key()] = server{status: starting, name: all[i][0]}
		root, argv, settings := srv.Root, append([]string{program}, all[i][1:]...), srv.Settings
		if all[i][0] == typescriptServer {
			home, _ := os.UserHomeDir()
			settings = lsp.WithTypeScript(settings, root, program, home)
		}
		return tea.Batch(s.spinner.Tick, func() tea.Msg {
			c, err := lsp.Start(root, argv, settings)
			return startedMsg{srv: srv, tried: i, earlier: earlier, client: c, err: err}
		})
	}
	if len(earlier) > 0 {
		s.servers[srv.Key()] = server{status: failed, failure: strings.Join(earlier, "\n"), name: srv.Cmd[0]}
		return nil
	}
	s.servers[srv.Key()] = server{status: unavailable}
	return offerInstall(srv)
}

func (s *Session) didOpen(c *lsp.Client, srv lsp.Server, e *editor.Model) {
	if _, open := s.synced[e]; open {
		return
	}
	c.DidOpen(e.Path, srv.Lang, e.Buf.String())
	s.synced[e] = e.Buf.Version
}

func (s *Session) Update(msg tea.Msg, editors []*editor.Model, active *editor.Model) (tea.Cmd, Effect, bool) {
	switch msg := msg.(type) {
	case startedMsg:
		cmd, effect := s.started(msg, editors)
		return cmd, effect, true
	case missingMsg:
		return nil, Effect{Missing: &msg.srv}, true
	case installedMsg:
		cmd, effect := s.installed(msg)
		return cmd, effect, true
	case DiagnosticsMsg:
		return s.gotDiagnostics(msg, editors), Effect{}, true
	case spinner.TickMsg:
		return s.spin(msg), Effect{}, true
	case hoverTickMsg:
		return s.hoverTick(msg, active), Effect{}, true
	case HoverMsg:
		return nil, s.gotHover(msg), true
	case DefinitionMsg:
		return nil, gotDefinition(msg), true
	case FormattedMsg:
		return nil, formatted(msg), true
	case ResolvedMsg:
		return nil, Effect{Resolved: &Resolved{msg.path, msg.item}}, true
	case CompletionMsg:
		return nil, Effect{Completions: &Completions{msg.path, msg.items}}, true
	case SignatureMsg:
		return nil, Effect{Signature: &Signature{msg.path, msg.help}}, true
	case SymbolsMsg:
		applyScopes(editors, msg)
		return nil, Effect{Symbols: &Symbols{msg.path, msg.symbols}}, true
	case CodeActionsMsg:
		return nil, gotCodeActions(msg), true
	case RenameMsg:
		return nil, gotRename(msg), true
	case ActionResolveMsg:
		return nil, gotActionResolve(msg), true
	case WorkspaceSymbolsMsg:
		return nil, gotWorkspaceSymbols(msg), true
	}
	return nil, Effect{}, false
}

func (s *Session) started(msg startedMsg, editors []*editor.Model) (tea.Cmd, Effect) {
	if msg.err != nil {
		cmd := s.launch(msg.srv, msg.tried+1, append(msg.earlier, msg.err.Error()))
		return cmd, s.restartOutcome(msg.srv)
	}
	s.servers[msg.srv.Key()] = server{status: running, client: msg.client, name: s.servers[msg.srv.Key()].name}
	for _, e := range editors {
		if srv, ok := s.serverFor(e); ok && srv.ID == msg.srv.ID {
			s.didOpen(msg.client, srv, e)
		}
	}
	return listen(msg.client), s.restartOutcome(msg.srv)
}

// restartOutcome reports a restart once its server is running or has given up trying.
func (s *Session) restartOutcome(srv lsp.Server) Effect {
	current := s.servers[srv.Key()]
	if !s.restarting[srv.Key()] || current.status == starting {
		return Effect{}
	}
	delete(s.restarting, srv.Key())
	if current.status == running {
		return Effect{Restarted: current.name}
	}
	return Effect{RestartFailed: current.name}
}

func (s *Session) spin(msg spinner.TickMsg) tea.Cmd {
	if !s.anyStarting() {
		return nil
	}
	var cmd tea.Cmd
	s.spinner, cmd = s.spinner.Update(msg)
	return cmd
}

func (s *Session) anyStarting() bool {
	for _, srv := range s.servers {
		if srv.status == starting || srv.status == installing {
			return true
		}
	}
	return false
}

func listen(c *lsp.Client) tea.Cmd {
	return func() tea.Msg { return DiagnosticsMsg{c, <-c.Events} }
}

func (s *Session) gotDiagnostics(msg DiagnosticsMsg, editors []*editor.Model) tea.Cmd {
	if len(msg.d.Items) > 0 || isOpen(editors, msg.d.Path) {
		s.diags[msg.d.Path] = msg.d.Items
	}
	cmds := []tea.Cmd{listen(msg.client)}
	for _, e := range editors {
		if e.Path == msg.d.Path {
			applyDiags(e, msg.d.Items)
			cmds = append(cmds, s.Symbols(e))
		}
	}
	return tea.Batch(cmds...)
}

// shortcut: a closed file keeps its last problems until reopened, so fixes made outside the editor stay stale until then.
func isOpen(editors []*editor.Model, path string) bool {
	return slices.ContainsFunc(editors, func(e *editor.Model) bool { return e.Path == path })
}

func severityOf(d lsp.Diagnostic) editor.Severity {
	severity := editor.Severity(max(d.Severity, int(editor.SevError)))
	if d.Unnecessary() && severity > editor.SevWarning {
		return editor.SevWarning
	}
	return severity
}

func (s *Session) Problems() map[string]editor.ProblemCount {
	problems := map[string]editor.ProblemCount{}
	for path, items := range s.diags {
		severities := make([]editor.Severity, len(items))
		for i, d := range items {
			severities[i] = severityOf(d)
		}
		if count := editor.CountProblems(severities); count.Worst() != 0 {
			problems[path] = count
		}
	}
	return problems
}

func applyDiags(e *editor.Model, items []lsp.Diagnostic) {
	e.Diags = e.Diags[:0]
	for _, d := range items {
		if d.Range.Start.Line < len(e.Buf.Lines) {
			e.Diags = append(e.Diags, toEditorDiag(e.Buf, d))
		}
	}
}

func toEditorDiag(b *buffer.Buffer, d lsp.Diagnostic) editor.Diag {
	row := d.Range.Start.Line
	return editor.Diag{
		Row:      row,
		Start:    b.RuneCol(row, d.Range.Start.Character),
		End:      b.RuneCol(row, d.Range.EndCharacterOnStartLine()),
		Severity: severityOf(d),
		Message:  d.Message,
	}
}

func (s *Session) Sync(editors []*editor.Model) {
	for _, e := range editors {
		v, open := s.synced[e]
		if c := s.client(e); c != nil && open && v != e.Buf.Version {
			c.DidChange(e.Path, e.Buf.Version+1, e.Buf.String())
			s.synced[e] = e.Buf.Version
		}
	}
}

func (s *Session) Forget(e *editor.Model) {
	if c := s.client(e); c != nil {
		if _, open := s.synced[e]; open {
			c.DidClose(e.Path)
		}
	}
	delete(s.synced, e)
	delete(s.roots, e.Path)
}

func (s *Session) State(e *editor.Model) (string, lipgloss.TerminalColor) {
	if e == nil {
		return "", nil
	}
	srv, ok := s.serverFor(e)
	if !ok {
		return "", nil
	}
	switch s.servers[srv.Key()].status {
	case starting:
		return s.spinner.View(), nil
	case installing:
		return s.spinner.View() + " " + installingLabel, nil
	case running:
		return icons.UI().Running, theme.Success
	case unavailable, failed:
		return icons.UI().Running, theme.ErrorFg
	}
	return "", nil
}

func (s *Session) Running(e *editor.Model) bool {
	srv, ok := s.serverFor(e)
	return ok && s.servers[srv.Key()].status == running
}

func (s *Session) Name(e *editor.Model) string {
	srv, ok := s.serverFor(e)
	if !ok {
		return ""
	}
	return cmp.Or(s.servers[srv.Key()].name, srv.Cmd[0])
}

func (s *Session) Missing(e *editor.Model) bool {
	if e == nil {
		return false
	}
	srv, ok := s.serverFor(e)
	return ok && len(srv.Install) > 0 && s.servers[srv.Key()].status == unavailable
}

func (s *Session) Close() {
	for _, srv := range s.servers {
		if srv.status == running {
			srv.client.Close()
		}
	}
}

func lspPos(e *editor.Model, p buffer.Pos) lsp.Position {
	return lsp.Position{Line: p.Row, Character: e.Buf.UTF16Col(p)}
}
