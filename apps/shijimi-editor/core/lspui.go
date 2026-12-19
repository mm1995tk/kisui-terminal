package core

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/internal/regular"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

const LspTimeout = 10 * time.Second

// lspManager starts language servers on demand and keeps diagnostics.
type lspManager struct {
	cfg     *config.Config
	root    string
	clients map[string]*lsp.Client // key: server name + "\x00" + root
	failed  map[string]bool
	events  chan lsp.Event
	Diags   map[string]map[string][]lsp.Diagnostic // path -> server -> diags

	tsgo tsgoState // the command of tsgo (tsgo.go)
	env  tsgoEnv
	// start starts a server; the tests replace it.
	start func(s *config.Server, root string, events chan<- lsp.Event) (*lsp.Client, error)
}

func newLSPManager(cfg *config.Config, root string) *lspManager {
	lspManager2 := lspManager{
		cfg: cfg, root: root,
		clients: map[string]*lsp.Client{},
		failed:  map[string]bool{},
		events:  make(chan lsp.Event, 256),
		Diags:   map[string]map[string][]lsp.Diagnostic{},
		env:     defaultTSGoEnv(),
		start:   lsp.Start,
		tsgo: tsgoState{
			resolved: false,
			path:     "",
			running:  false,
			cancel:   nil,
			gen:      0,
		},
	}
	return &lspManager2
}

// clientsFor returns running clients for a tab, starting them if needed.
// Errors (e.g. server binary missing) are returned once per server. A slot
// still waiting for tsgo to resolve has no client.
func (m *lspManager) clientsFor(t *Tab) ([]*lsp.Client, []error) {
	if t.Kind != TabText || t.Lang == nil || t.Buf.Path == "" {
		return nil, nil
	}
	var out []*lsp.Client
	var errs []error
	root := t.Lang.FindRoot(t.Buf.Path, m.root)
	for _, s := range t.lspOn.servers {
		if s.wait != slotReady {
			continue
		}
		c, err := m.clientFor(s.name, root)
		if err != nil {
			errs = append(errs, err)
		}
		if c != nil {
			out = append(out, c)
		}
	}
	return out, errs
}

// clientFor returns the running server name for root, starting it if needed.
// The error is returned only the first time it fails; after that it is nil,
// as is the client.
func (m *lspManager) clientFor(name, root string) (*lsp.Client, error) {
	key := name + "\x00" + root
	if c, ok := m.clients[key]; ok {
		return c, nil
	}
	if m.failed[key] {
		return nil, nil
	}
	s := m.cfg.Servers[name]
	if s == nil {
		m.failed[key] = true
		return nil, msg.Err("lspui.noconfig", name)
	}
	if name == tsgoServer && !s.CommandChosen && m.tsgo.path != "" {
		found := *s
		found.Command = m.tsgo.path
		s = &found
	}
	c, err := m.start(s, root, m.events)
	if err != nil {
		m.failed[key] = true
		return nil, err
	}
	m.clients[key] = c
	return c, nil
}

// client returns the first client for t that supports capability.
func (m *lspManager) client(t *Tab, capability string) *lsp.Client {
	cs, _ := m.clientsFor(t)
	for _, c := range cs {
		if c.Supports(capability) {
			return c
		}
	}
	return nil
}

func (m *lspManager) diagnostics(path string) []lsp.Diagnostic {
	var out []lsp.Diagnostic
	for _, ds := range m.Diags[path] {
		out = append(out, ds...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Range.Start, out[j].Range.Start
		return a.Line < b.Line || (a.Line == b.Line && a.Character < b.Character)
	})
	return out
}

func (m *lspManager) stopAll() {
	for _, c := range m.clients {
		c.Stop()
	}
}

func (m *lspManager) restart() {
	m.stopAll()
	m.clients = map[string]*lsp.Client{}
	m.failed = map[string]bool{}
	m.Diags = map[string]map[string][]lsp.Diagnostic{}
	m.forgetTSGo()
}

// ---- app integration ----

func lspPos(b *buffer.Buffer, p buffer.Pos) lsp.Position {
	return lsp.Position{Line: p.Row, Character: lsp.ToUTF16(b.Lines[p.Row], p.Col)}
}

func bufPos(b *buffer.Buffer, p lsp.Position) buffer.Pos {
	row := Clamp(p.Line, 0, len(b.Lines)-1)
	return buffer.Pos{Row: row, Col: lsp.FromUTF16(b.Lines[row], p.Character)}
}

func toEdits(b *buffer.Buffer, tes []lsp.TextEdit) []buffer.Edit {
	out := make([]buffer.Edit, len(tes))
	for i, te := range tes {
		out[i] = buffer.Edit{Start: bufPos(b, te.Range.Start), End: bufPos(b, te.Range.End), Text: te.NewText}
	}
	return out
}

// attachLSP configures a newly opened text tab for its language and opens
// it on the language servers.
func (a *Core) attachLSP(t *Tab) {
	if a.single || t.Kind != TabText || t.Buf.Path == "" {
		return
	}
	t.Lang = a.Cfg.LanguageFor(t.Buf.Path)
	if t.Lang == nil {
		return
	}
	if t.Lang.IndentUnit != "" {
		t.Buf.SetIndentUnit(t.Lang.IndentUnit)
	}
	t.lspOn.servers = a.Lsp.serversFor(t.Lang)
	cs, errs := a.Lsp.clientsFor(t)
	for _, err := range errs {
		a.Status.Fail(err)
	}
	for _, c := range cs {
		c.DidOpen(t.Buf.Path, t.Lang.ID(), t.Buf.Text(), t.Buf.Version+1)
	}
	t.lspOn.version = t.Buf.Version
}

func (a *Core) detachLSP(t *Tab) {
	cs, _ := a.Lsp.clientsFor(t)
	for _, c := range cs {
		c.DidClose(t.Buf.Path)
	}
}

// SyncLSP sends didChange for buffers edited since the last sync.
func (a *Core) SyncLSP() {
	for _, t := range a.Tabs {
		a.syncTab(t)
	}
}

// syncTab sends didChange for t if it was edited since the last sync.
func (a *Core) syncTab(t *Tab) {
	if t.Kind != TabText || t.Lang == nil || t.Buf.Version == t.lspOn.version {
		return
	}
	cs, _ := a.Lsp.clientsFor(t)
	text := t.Buf.Text()
	for _, c := range cs {
		c.DidChange(t.Buf.Path, text, t.Buf.Version+1)
	}
	t.lspOn.version = t.Buf.Version
}

// HoverMsg is the language server's hover text.
type HoverMsg struct {
	Text  string
	Mouse *MouseHover // set when the pointer, not the cursor, asked for it
}
type locationsMsg struct {
	title msg.Msg
	locs  []lsp.Location
}

// CompletionMsg is the language server's completion list for Tab.
type CompletionMsg struct {
	Tab     *Tab
	version int
	Start   buffer.Pos
	Items   []lsp.CompletionItem
}
type workspaceEditMsg struct{ edit lsp.WorkspaceEdit }
type formatMsg struct {
	tab   *Tab
	edits []lsp.TextEdit
	save  bool
}
type lspErrMsg struct{ err error }

// lspReq builds the []Effect that carries out a RunLSP.
func (a *Core) lspReq(run func(ctx context.Context) Event) []Effect {
	return []Effect{RunLSP{Run: run}}
}

func (a *Core) lspRequest(capability string, f func(ctx context.Context, c *lsp.Client, t *Tab) Event) []Effect {
	t := a.Cur()
	if t == nil || t.Kind != TabText {
		return nil
	}
	if t.Lang == nil {
		a.Status.Fail(msg.Err("lspui.noserver"))
		return nil
	}
	c := a.Lsp.client(t, capability)
	if c == nil {
		a.Status.Fail(msg.Err("lspui.unsupported", capability))
		return nil
	}
	a.SyncLSP()
	return a.lspReq(func(ctx context.Context) Event { return f(ctx, c, t) })
}

func (a *Core) hover() []Effect {
	return a.lspRequest("hoverProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		text, err := c.Hover(ctx, t.Buf.Path, lspPos(t.Buf, t.Buf.Cur))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return HoverMsg{Text: text, Mouse: nil}
	})
}

func (a *Core) gotoDefinition() []Effect {
	return a.lspRequest("definitionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		pos := lspPos(t.Buf, t.Buf.Cur)
		locs, err := c.Definition(ctx, t.Buf.Path, pos)
		if err != nil {
			return lspErrMsg{err: err}
		}
		// Already on the definition: list the usages instead, like VS Code.
		if onLocation(locs, t.Buf.Path, pos) {
			refs, err := c.References(ctx, t.Buf.Path, pos)
			if err != nil {
				return lspErrMsg{err: err}
			}
			return locationsMsg{title: msg.T("lspui.references"), locs: withoutLocation(refs, t.Buf.Path, pos)}
		}
		return locationsMsg{title: msg.T("lspui.definition"), locs: locs}
	})
}

// withoutLocation returns locs minus those containing pos in the file at path.
func withoutLocation(locs []lsp.Location, path string, pos lsp.Position) []lsp.Location {
	var out []lsp.Location
	for _, l := range locs {
		if !onLocation([]lsp.Location{l}, path, pos) {
			out = append(out, l)
		}
	}
	return out
}

// onLocation reports whether pos in the file at path lies within one of locs.
func onLocation(locs []lsp.Location, path string, pos lsp.Position) bool {
	atOrAfter := func(a, b lsp.Position) bool {
		return a.Line > b.Line || (a.Line == b.Line && a.Character >= b.Character)
	}
	for _, l := range locs {
		if lsp.Path(l.URI) == path && atOrAfter(pos, l.Range.Start) && atOrAfter(l.Range.End, pos) {
			return true
		}
	}
	return false
}

func (a *Core) references() []Effect {
	return a.lspRequest("referencesProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		locs, err := c.References(ctx, t.Buf.Path, lspPos(t.Buf, t.Buf.Cur))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return locationsMsg{title: msg.T("lspui.references"), locs: locs}
	})
}

func (a *Core) completion() []Effect {
	t := a.Cur()
	if t == nil || t.Kind != TabText {
		return nil
	}
	start := wordStart(t.Buf)
	version := t.Buf.Version
	pos := t.Buf.Cur
	return a.lspRequest("completionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		items, err := c.Completion(ctx, t.Buf.Path, lspPos(t.Buf, pos))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return CompletionMsg{Tab: t, version: version, Start: start, Items: items}
	})
}

func (a *Core) rename() []Effect {
	t := a.Cur()
	if t == nil || t.Kind != TabText {
		return nil
	}
	pos := t.Buf.Cur
	s := wordStart(t.Buf)
	e := s
	for line := t.Buf.Lines[s.Row]; e.Col < len(line) && isIdent(line[e.Col]); e.Col++ {
	}
	old := t.Buf.TextRange(s, e)
	return a.Pal.Ask(msg.T("app.newname"), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return a.lspRequest("renameProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
			we, err := c.Rename(ctx, t.Buf.Path, lspPos(t.Buf, pos), v)
			if err != nil {
				return lspErrMsg{err: err}
			}
			return workspaceEditMsg{edit: we}
		})
	})
}

// Format formats the current file with its formatter or language server; save
// saves it afterwards.
func (a *Core) Format(save bool) []Effect {
	t := a.Cur()
	if t == nil || t.Kind != TabText {
		return nil
	}
	if t.Lang != nil && t.Lang.Formatter != nil {
		return a.runFormatter(t, t.Lang.Formatter, save)
	}
	unit := t.Buf.IndentUnit()
	return a.lspRequest("documentFormattingProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		edits, err := c.Format(ctx, t.Buf.Path, max(1, len(unit)), unit != "\t")
		if err != nil {
			return lspErrMsg{err: err}
		}
		return formatMsg{tab: t, edits: edits, save: save}
	})
}

type codeActionsMsg struct {
	client  *lsp.Client
	actions []lsp.CodeAction
}
type codeActionResolvedMsg struct {
	client *lsp.Client
	action lsp.CodeAction
}

// codeAction lists the quick fixes and refactorings for the selection, or
// for the cursor position when nothing is selected.
func (a *Core) codeAction() []Effect {
	t := a.Cur()
	if t == nil || t.Kind != TabText {
		return nil
	}
	rng, diags := codeActionRange(t.Buf, a.Lsp.diagnostics(t.Buf.Path))
	return a.lspRequest("codeActionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		actions, err := c.CodeActions(ctx, t.Buf.Path, rng, diags)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return codeActionsMsg{client: c, actions: actions}
	})
}

// codeActionRange returns the range to ask code actions for and the
// diagnostics overlapping it. With no selection and the cursor outside every
// diagnostic, a diagnostic on the cursor's line is used, so its fix is
// offered without first moving onto the underlined span.
func codeActionRange(b *buffer.Buffer, all []lsp.Diagnostic) (lsp.Range, []lsp.Diagnostic) {
	s, e, sel := b.Selection()
	if !sel {
		s, e = b.Cur, b.Cur
	}
	rng := lsp.Range{Start: lspPos(b, s), End: lspPos(b, e)}
	le := func(p, q lsp.Position) bool {
		return p.Line < q.Line || p.Line == q.Line && p.Character <= q.Character
	}
	var diags []lsp.Diagnostic
	for _, d := range all {
		if le(d.Range.Start, rng.End) && le(rng.Start, d.Range.End) {
			diags = append(diags, d)
		}
	}
	if len(diags) > 0 || sel {
		return rng, diags
	}
	for _, d := range all {
		if d.Range.Start.Line <= s.Row && s.Row <= d.Range.End.Line {
			diags = append(diags, d)
		}
	}
	if len(diags) > 0 {
		rng = diags[0].Range
	}
	return rng, diags
}

func (a *Core) showCodeActions(m codeActionsMsg) []Effect {
	if len(m.actions) == 0 {
		a.Status.InfoText(msg.T("lspui.noactions"))
		return nil
	}
	actions := slices.Clone(m.actions)
	// Preferred fixes first, then the other quick fixes, then refactorings.
	rank := func(act lsp.CodeAction) int {
		switch {
		case act.IsPreferred:
			return 0
		case act.Kind == "quickfix" || strings.HasPrefix(act.Kind, "quickfix."):
			return 1
		}
		return 2
	}
	sort.SliceStable(actions, func(i, j int) bool { return rank(actions[i]) < rank(actions[j]) })
	items := make([]PaletteItem, len(actions))
	for i, act := range actions {
		items[i] = PaletteItem{
			Label:   msg.S(act.Title),
			Detail:  msg.S(act.Kind),
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("lspui.codeactions"), items, func(i int) []Effect {
		act := actions[i]
		return a.lspReq(func(ctx context.Context) Event {
			r, err := m.client.ResolveCodeAction(ctx, act)
			if err != nil {
				return lspErrMsg{err: err}
			}
			return codeActionResolvedMsg{client: m.client, action: r}
		})
	})
}

// runCodeAction applies the action's edit, then runs its command; the
// command's own edits come back as workspace/applyEdit events.
func (a *Core) runCodeAction(m codeActionResolvedMsg) []Effect {
	if len(m.action.Edit) > 0 {
		a.applyWorkspaceEdit(m.action.Edit)
	}
	cmd := m.action.Command
	if cmd == nil {
		if len(m.action.Edit) == 0 {
			a.Status.InfoText(msg.T("lspui.noedit"))
		}
		return nil
	}
	a.SyncLSP()
	return a.lspReq(func(ctx context.Context) Event {
		if err := m.client.ExecuteCommand(ctx, *cmd); err != nil {
			return lspErrMsg{err: err}
		}
		return nil
	})
}

func (a *Core) applyWorkspaceEdit(we lsp.WorkspaceEdit) {
	files, n := 0, 0
	for uri, edits := range we {
		path := lsp.Path(uri)
		if !a.OpenFile(path) {
			continue
		}
		t := a.curTab() // the file, not the HEAD view diff mode may show in its place
		if t == nil || t.Kind != TabText {
			continue
		}
		t.Buf.ApplyEdits(toEdits(t.Buf, edits))
		files++
		n += len(edits)
	}
	a.Status.Info("lspui.applied", files, n)
}

func (a *Core) showLocations(m locationsMsg) []Effect {
	if len(m.locs) == 0 {
		a.Status.Fail(msg.Err("lspui.notfound", m.title))
		return nil
	}
	jump := a.jumpTo
	if len(m.locs) == 1 {
		return jump(m.locs[0])
	}
	items := make([]PaletteItem, len(m.locs))
	for i, l := range m.locs {
		p := lsp.Path(l.URI)
		items[i] = PaletteItem{
			Label:   msg.S(fmt.Sprintf("%s:%d", a.Rel(p), l.Range.Start.Line+1)),
			Detail:  msg.S(strings.TrimSpace(lineAt(a, p, l.Range.Start.Line))),
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(m.title, items, func(i int) []Effect { return jump(m.locs[i]) })
}

// lineAt returns line n of a file, from an open buffer when possible.
func lineAt(a *Core, path string, n int) string {
	for _, t := range a.Tabs {
		if t.Kind == TabText && t.Buf.Path == path && n < len(t.Buf.Lines) {
			return string(t.Buf.Lines[n])
		}
	}
	data, err := regular.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if n < len(lines) {
		return lines[n]
	}
	return ""
}

func (a *Core) diagnosticPicker() []Effect {
	type entry struct {
		path string
		d    lsp.Diagnostic
	}
	var all []entry
	paths := make([]string, 0, len(a.Lsp.Diags))
	for p := range a.Lsp.Diags {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		for _, d := range a.Lsp.diagnostics(p) {
			all = append(all, entry{path: p, d: d})
		}
	}
	if len(all) == 0 {
		a.Status.InfoText(msg.T("lspui.nodiag"))
		return nil
	}
	items := make([]PaletteItem, len(all))
	sevName := diagSeverity()
	for i, e := range all {
		items[i] = PaletteItem{
			Label:   msg.S(fmt.Sprintf("%s:%d %s", a.Rel(e.path), e.d.Range.Start.Line+1, FirstLine(e.d.Message))),
			Detail:  sevName[sevRank(e.d.Severity)],
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("ctx.diagnostics"), items, func(i int) []Effect {
		return a.showLocations(locationsMsg{title: msg.T("ctx.diagnostics"), locs: []lsp.Location{{URI: lsp.URI(all[i].path), Range: all[i].d.Range}}})
	})
}

// gotoDiagnostic jumps to the next (dir=1) or previous (dir=-1) diagnostic.
func (a *Core) gotoDiagnostic(dir int) {
	t := a.Cur()
	if t == nil || t.Kind != TabText {
		return
	}
	ds := a.Lsp.diagnostics(t.Buf.Path)
	if len(ds) == 0 {
		a.Status.InfoText(msg.T("lspui.nodiagfile"))
		return
	}
	cur := t.Buf.Cur
	var target *lsp.Diagnostic
	if dir > 0 {
		for i := range ds {
			p := bufPos(t.Buf, ds[i].Range.Start)
			if cur.Less(p) {
				target = &ds[i]
				break
			}
		}
		if target == nil {
			target = &ds[0]
		}
	} else {
		for i := len(ds) - 1; i >= 0; i-- {
			p := bufPos(t.Buf, ds[i].Range.Start)
			if p.Less(cur) {
				target = &ds[i]
				break
			}
		}
		if target == nil {
			target = &ds[len(ds)-1]
		}
	}
	p := bufPos(t.Buf, target.Range.Start)
	t.Buf.Anchor = nil
	t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
	a.Follow = true
	a.Status.InfoText(msg.S(FirstLine(target.Message)))
}

// ---- completion popup ----

// CompletionPopup is the open completion list.
type CompletionPopup struct {
	Tab   *Tab
	start buffer.Pos
	All   []lsp.CompletionItem
	Items []lsp.CompletionItem
	Sel   int
}

func (c *CompletionPopup) filter() {
	b := c.Tab.Buf
	prefix := ""
	if c.start.Row == b.Cur.Row && c.start.Col <= b.Cur.Col {
		prefix = strings.ToLower(string(b.Lines[b.Cur.Row][c.start.Col:b.Cur.Col]))
	}
	c.Items = c.Items[:0]
	for _, it := range c.All {
		key := it.FilterText
		if key == "" {
			key = it.Label
		}
		if strings.HasPrefix(strings.ToLower(key), prefix) || (prefix != "" && strings.Contains(strings.ToLower(key), prefix)) {
			c.Items = append(c.Items, it)
		}
	}
	isPrefix := func(it lsp.CompletionItem) bool {
		key := it.FilterText
		if key == "" {
			key = it.Label
		}
		return strings.HasPrefix(strings.ToLower(key), prefix)
	}
	sort.SliceStable(c.Items, func(i, j int) bool {
		if pi, pj := isPrefix(c.Items[i]), isPrefix(c.Items[j]); pi != pj {
			return pi
		}
		ki, kj := c.Items[i].SortText, c.Items[j].SortText
		if ki == "" {
			ki = c.Items[i].Label
		}
		if kj == "" {
			kj = c.Items[j].Label
		}
		return ki < kj
	})
	c.Sel = Clamp(c.Sel, 0, max(0, len(c.Items)-1))
}

// leftCompletionWord reports whether the cursor of b has left the word a
// completion was asked for at start: it is before start or on another line. A
// popup is only shown, kept and accepted while it has not.
func leftCompletionWord(b *buffer.Buffer, start buffer.Pos) bool {
	return b.Cur.Less(start) || b.Cur.Row != start.Row
}

// completionApplies reports whether the completion popup is open and can be
// used: it is the current tab's, with the cursor still on its word. Something
// other than typing (shj point, the IDE connection's openFile, ...) may have
// moved the cursor away; such a popup is not drawn, and goes at the next key.
func (a *Core) completionApplies() bool {
	c := a.Comp
	return c != nil && a.CurText() == c.Tab && !leftCompletionWord(c.Tab.Buf, c.start)
}

func (a *Core) acceptCompletion() {
	c := a.Comp
	a.Comp = nil
	if c == nil || len(c.Items) == 0 {
		return
	}
	it := c.Items[c.Sel]
	b := c.Tab.Buf
	start := c.start
	text := it.InsertText
	if text == "" {
		text = it.Label
	}
	if it.TextEdit != nil {
		start = bufPos(b, it.TextEdit.Range.Start)
		text = it.TextEdit.NewText
	}
	if b.Cur.Less(start) {
		start = b.Cur
	}
	a.Follow = true
	if it.InsertTextFormat == 2 {
		a.startSnippet(c.Tab, start, text)
		return
	}
	if r := a.Helix.dot.rec; r != nil && !a.Helix.dot.replaying && start.Row == b.Cur.Row {
		r.steps = append(r.steps, insertStep{
			completion: true,
			text:       text,
			back:       b.Cur.Col - start.Col,
			key: input.Key{
				Code:        0,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			},
		})
	}
	b.SelectRange(start, b.Cur)
	b.InsertBlock(text)
}

func wordStart(b *buffer.Buffer) buffer.Pos {
	p := b.Cur
	line := b.Lines[p.Row]
	for p.Col > 0 && isIdent(line[p.Col-1]) {
		p.Col--
	}
	return p
}

func isIdent(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

var completionKinds = map[int]string{
	1: "text", 2: "method", 3: "func", 4: "ctor", 5: "field", 6: "var", 7: "class", 8: "iface",
	9: "module", 10: "prop", 12: "value", 13: "enum", 14: "keyword", 15: "snippet", 21: "const", 22: "struct", 25: "type",
}

// Overlay is the completion popup as a screen.Overlay: the candidates in view
// (maxH of them at most, ten at most, scrolled so that the selected one shows)
// with Active the selected one among them, anchored at the cursor. It changes
// nothing. Drawing it as cells is drawCompletion's work.
func (c *CompletionPopup) Overlay(maxH int) screen.Overlay {
	n := min(len(c.Items), maxH, 10)
	start := 0
	if c.Sel >= n {
		start = c.Sel - n + 1
	}
	at := ToScreenPos(c.Tab.Buf.Cur)
	var items []screen.Item
	for _, it := range c.Items[start : start+n] {
		items = append(items, screen.Item{
			Label:   msg.S(it.Label),
			Detail:  msg.S(it.Detail),
			Kind:    msg.S(completionKinds[it.Kind]),
			Matched: nil,
			Group:   false,
		})
	}
	return screen.Overlay{
		Kind:      screen.OverlayCompletion,
		Pane:      c.Tab.Path(),
		At:        &at,
		Active:    c.Sel - start,
		Title:     msg.Msg{Key: "", Args: nil},
		Lines:     nil,
		Items:     items,
		Field:     nil,
		View:      nil,
		Hint:      msg.Msg{Key: "", Args: nil},
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}

func (a *Core) lspStatus() string {
	t := a.Cur()
	if t == nil || t.Kind != TabText || t.Lang == nil {
		return ""
	}
	var names []string
	root := t.Lang.FindRoot(t.Buf.Path, a.Root)
	for _, s := range t.lspOn.servers {
		n := s.name
		if s.wait != slotReady {
			continue // not shown until it is chosen
		}
		if c, ok := a.Lsp.clients[n+"\x00"+root]; ok {
			select {
			case <-c.Ready():
				names = append(names, n)
			default:
				names = append(names, n+"…")
			}
		}
	}
	return strings.Join(names, ",")
}

// jumpTo opens the file of l and puts the cursor at the start of its range.
func (a *Core) jumpTo(l lsp.Location) []Effect {
	a.pushJump()
	if !a.OpenFile(lsp.Path(l.URI)) {
		return nil
	}
	t := a.Cur()
	t.Buf.Anchor = nil
	p := bufPos(t.Buf, l.Range.Start)
	t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
	a.Follow = true
	return a.SetFocus(FocusEditor)
}

// handleLSPReply takes the Events a language server's reply becomes.
func (a *Core) handleLSPReply(ev lspReply) []Effect {
	switch in := ev.(type) {
	case HoverMsg:
		a.showHover(in)
	case locationsMsg:
		return a.showLocations(in)
	case CompletionMsg:
		t := a.CurText()
		if t == nil || t != in.Tab || a.Helix.Mode != ModeInsert || len(in.Items) == 0 {
			return nil
		}
		if leftCompletionWord(t.Buf, in.Start) {
			// The cursor left the word the request was made at (shj point moved it,
			// for one): the popup would replace from there to the cursor.
			return nil
		}
		completionPopup := CompletionPopup{
			Tab:   t,
			start: in.Start,
			All:   in.Items,
			Items: nil,
			Sel:   0,
		}
		a.Comp = &completionPopup
		a.Comp.filter()
		if len(a.Comp.Items) == 0 {
			a.Comp = nil
		}
	case signatureMsg:
		a.showSignature(in)
	case workspaceEditMsg:
		a.applyWorkspaceEdit(in.edit)
	case symbolsMsg:
		return a.showSymbols(in)
	case symbolQueryMsg:
		return a.runSymbolQuery(in)
	case workspaceSymbolsMsg:
		a.showWorkspaceSymbols(in)
	case codeActionsMsg:
		return a.showCodeActions(in)
	case codeActionResolvedMsg:
		return a.runCodeAction(in)
	case formatMsg:
		if len(in.edits) > 0 {
			in.tab.Buf.ApplyEdits(toEdits(in.tab.Buf, in.edits))
		}
		if in.save {
			return a.saveTab(in.tab)
		}
		a.Status.InfoText(msg.T("app.formatted"))
	case lspErrMsg:
		a.Status.Fail(in.err)
	case SemanticMsg:
		in.h.Sem.Apply(in)
	}
	return nil
}

func (a *Core) showHover(in HoverMsg) {
	if t := a.CurText(); a.FullPreview(t) {
		return // the popup would be anchored to the hidden buffer
	}
	if m := in.Mouse; m != nil {
		if m.Seq != a.Hover.Seq || m.Tab != a.Cur() {
			return
		}
		diags := a.hoverDiagsAt(m.Tab, m.pos)
		if strings.TrimSpace(in.Text) == "" && len(diags) == 0 {
			return
		}
		a.Hover.show(in.Text, diags)
		a.Hover.At, a.Hover.Word = &m.pos, m.word
		return
	}
	t := a.CurText()
	var diags []HoverDiag
	if t != nil {
		diags = a.hoverDiagsAt(t, t.Buf.Cur)
	}
	if strings.TrimSpace(in.Text) == "" && len(diags) == 0 {
		a.Status.InfoText(msg.T("app.nohover"))
	} else {
		a.Hover.show(in.Text, diags)
		a.Hover.At = nil
	}
}
