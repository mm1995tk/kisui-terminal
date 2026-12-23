package core

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/regular"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/syntax"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

const LspTimeout = 10 * time.Second

// clientsFor returns the running clients of the servers t is open on, starting
// them if needed, and what went wrong (lsp.Manager.Clients).
func (a *Core) clientsFor(t *Tab) ([]*lsp.Client, []error) {
	if t.Kind() != TabText || t.Lang == nil || t.Buf.Path == "" {
		return nil, nil
	}
	return a.Lsp.Clients(t.Lang, t.Buf.Path, t.lspOn.servers)
}

// clientWith returns the first client for t that supports capability.
func (a *Core) clientWith(t *Tab, capability string) *lsp.Client {
	cs, _ := a.clientsFor(t)
	for _, c := range cs {
		if c.Supports(capability) {
			return c
		}
	}
	return nil
}

// lspDid does what the outcomes of the language servers' feature ask of the
// editor.
func (a *Core) lspDid(outcomes []lspui.Outcome) []Effect { return a.lspAnswered(nil, outcomes) }

// lspAnswered is lspDid for what the server c answered: a code action goes
// back to the server that offered it.
func (a *Core) lspAnswered(c *lsp.Client, outcomes []lspui.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case lspui.Dwell:
			effs = append(effs, StartTimer{After: o.After, Fire: HoverDwell{Seq: o.Seq}})
		case lspui.Copied:
			a.CopyText(o.Text)
			effs = append(effs, StartTimer{After: hoverCopiedFor, Fire: HoverCopiedFade{copied: o}})
		case lspui.Insert:
			a.insertCompletion(o)
		case lspui.Goto:
			effs = append(effs, a.jumpTo(o.To)...)
		case lspui.MoveCursor:
			b := a.CurText().Buf
			b.Anchor = nil
			b.SetCursor(o.To.Row, buffer.VisualCol(b.Lines[o.To.Row], o.To.Col), false)
			a.Follow = true
		case lspui.Pick:
			effs = append(effs, a.Pal.Pick(o.Title, rowItems(o.Rows), func(i int) []Effect {
				return a.lspAnswered(c, o.Rows[i].Picked())
			})...)
		case lspui.SymbolsTyped:
			effs = append(effs, StartTimer{After: o.After, Fire: symbolQueryMsg{typed: o}})
		case lspui.SymbolsWanted:
			effs = append(effs, a.querySymbols(o)...)
		case lspui.Relist:
			a.Pal.Relist(rowItems(o.Rows))
		case lspui.Resolve:
			effs = append(effs, a.lspReq(func(ctx context.Context) Event {
				r, err := c.ResolveCodeAction(ctx, o.Action)
				if err != nil {
					return lspErrMsg{err: err}
				}
				return codeActionResolvedMsg{client: c, action: r}
			})...)
		case lspui.Edit:
			a.applyWorkspaceEdit(o.Files)
		case lspui.Execute:
			a.SyncLSP()
			effs = append(effs, a.lspReq(func(ctx context.Context) Event {
				// the command's own edits come back as workspace/applyEdit events
				if err := c.ExecuteCommand(ctx, o.Command); err != nil {
					return lspErrMsg{err: err}
				}
				return nil
			})...)
		case lspui.Notice:
			a.Status.Msg, a.Status.Err = o.Msg, o.Bad
		}
	}
	return effs
}

// rowItems is rows as the palette lists them.
func rowItems(rows []lspui.Row) []PaletteItem {
	items := make([]PaletteItem, len(rows))
	for i, r := range rows {
		items[i] = PaletteItem{
			Label:  r.Label,
			Detail: r.Detail,
		}
	}
	return items
}

// shownBuf is the text of the current tab, or nil when it holds none.
func (a *Core) shownBuf() *buffer.Buffer {
	if t := a.CurText(); t != nil {
		return t.Buf
	}
	return nil
}

// attachLSP configures a newly opened text tab for its language and opens
// it on the language servers.
func (a *Core) attachLSP(t *Tab) {
	if a.single || t.Kind() != TabText || t.Buf.Path == "" {
		return
	}
	t.Lang = a.Cfg.LanguageFor(t.Buf.Path)
	if t.Lang == nil {
		return
	}
	if t.Lang.IndentUnit != "" {
		t.Buf.SetIndentUnit(t.Lang.IndentUnit)
	}
	t.lspOn.servers = a.Lsp.ServersFor(t.Lang)
	cs, errs := a.clientsFor(t)
	for _, err := range errs {
		a.Status.Fail(err)
	}
	for _, c := range cs {
		c.DidOpen(t.Buf.Path, t.Lang.ID(), t.Buf.Text(), t.Buf.Version+1)
	}
	t.lspOn.version = t.Buf.Version
}

// tsgoResolved takes the answer of `tsc --version`: each open tab with a
// waiting slot gets its server, and is opened on it with its text as it is
// now.
func (a *Core) tsgoResolved(r lsp.Resolved) {
	if !a.Lsp.Found(r) {
		return
	}
	for _, t := range a.Tabs {
		if t.Kind() != TabText || t.Lang == nil || !t.waitsForServer() {
			continue
		}
		// the servers it has are brought up to date first, so that its
		// version is the one sent with didOpen
		a.syncTab(t)
		for i, s := range t.lspOn.servers {
			if !s.Waiting() {
				continue
			}
			filled, c, err := a.Lsp.Fill(t.Lang, t.Buf.Path, s)
			t.lspOn.servers[i] = filled
			if err != nil {
				a.Status.Fail(err)
			}
			if c != nil {
				c.DidOpen(t.Buf.Path, t.Lang.ID(), t.Buf.Text(), t.Buf.Version+1)
			}
		}
	}
}

// waitsForServer reports whether one of t's server slots is still waiting.
func (t *Tab) waitsForServer() bool {
	return slices.ContainsFunc(t.lspOn.servers, lsp.Slot.Waiting)
}

func (a *Core) detachLSP(t *Tab) {
	cs, _ := a.clientsFor(t)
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
	if t.Kind() != TabText || t.Lang == nil || t.Buf.Version == t.lspOn.version {
		return
	}
	cs, _ := a.clientsFor(t)
	text := t.Buf.Text()
	for _, c := range cs {
		c.DidChange(t.Buf.Path, text, t.Buf.Version+1)
	}
	t.lspOn.version = t.Buf.Version
}

// HoverMsg is the language server's hover text.
type HoverMsg lspui.HoverReply
type locationsMsg struct {
	title msg.Msg
	locs  []lspdata.Location
}

// CompletionMsg is the language server's completion list.
type CompletionMsg lspui.CompletionReply
type workspaceEditMsg struct{ edit lspdata.WorkspaceEdit }
type lspErrMsg struct{ err error }

// lspReq builds the []Effect that carries out a RunLSP.
func (a *Core) lspReq(run func(ctx context.Context) Event) []Effect {
	return []Effect{RunLSP{Run: run}}
}

func (a *Core) lspRequest(capability string, f func(ctx context.Context, c *lsp.Client, t *Tab) Event) []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if t.Lang == nil {
		a.Status.Fail(msg.Err("lspui.noserver"))
		return nil
	}
	c := a.clientWith(t, capability)
	if c == nil {
		a.Status.Fail(msg.Err("lspui.unsupported", capability))
		return nil
	}
	a.SyncLSP()
	return a.lspReq(func(ctx context.Context) Event { return f(ctx, c, t) })
}

func (a *Core) hover() []Effect {
	return a.lspRequest("hoverProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		text, err := c.Hover(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, t.Buf.Cur))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return HoverMsg{Text: text, Mouse: nil}
	})
}

func (a *Core) gotoDefinition() []Effect {
	return a.lspRequest("definitionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		pos := lspdata.PosOf(t.Buf, t.Buf.Cur)
		locs, err := c.Definition(ctx, t.Buf.Path, pos)
		if err != nil {
			return lspErrMsg{err: err}
		}
		// Already on the definition: list the usages instead, like VS Code.
		if lspui.OnLocation(locs, t.Buf.Path, pos) {
			refs, err := c.References(ctx, t.Buf.Path, pos)
			if err != nil {
				return lspErrMsg{err: err}
			}
			return locationsMsg{title: msg.T("lspui.references"), locs: lspui.WithoutLocation(refs, t.Buf.Path, pos)}
		}
		return locationsMsg{title: msg.T("lspui.definition"), locs: locs}
	})
}

func (a *Core) references() []Effect {
	return a.lspRequest("referencesProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		locs, err := c.References(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, t.Buf.Cur))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return locationsMsg{title: msg.T("lspui.references"), locs: locs}
	})
}

func (a *Core) completion() []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	start := lspui.WordStart(t.Buf)
	pos := t.Buf.Cur
	return a.lspRequest("completionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		items, err := c.Completion(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, pos))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return CompletionMsg{Buf: t.Buf, Start: start, Items: items}
	})
}

func (a *Core) rename() []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	pos := t.Buf.Cur
	old := lspui.WordAt(t.Buf)
	return a.Pal.Ask(msg.T("app.newname"), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return a.lspRequest("renameProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
			we, err := c.Rename(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, pos), v)
			if err != nil {
				return lspErrMsg{err: err}
			}
			return workspaceEditMsg{edit: we}
		})
	})
}

type codeActionsMsg struct {
	client  *lsp.Client
	actions []lspdata.CodeAction
}
type codeActionResolvedMsg struct {
	client *lsp.Client
	action lspdata.CodeAction
}

// codeAction lists the quick fixes and refactorings for the selection, or
// for the cursor position when nothing is selected.
func (a *Core) codeAction() []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	rng, diags := lspui.ActionRange(t.Buf, a.Lsp.Diagnostics(t.Buf.Path))
	return a.lspRequest("codeActionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		actions, err := c.CodeActions(ctx, t.Buf.Path, rng, diags)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return codeActionsMsg{client: c, actions: actions}
	})
}

func (a *Core) applyWorkspaceEdit(we lspdata.WorkspaceEdit) {
	files, n := 0, 0
	for uri, edits := range we {
		path := lspdata.Path(uri)
		if !a.OpenFile(path) {
			continue
		}
		t := a.curTab() // the file, not the HEAD view diff mode may show in its place
		if t == nil || t.Kind() != TabText {
			continue
		}
		t.Buf.ApplyEdits(lspdata.EditsIn(t.Buf, edits))
		files++
		n += len(edits)
	}
	a.Status.Info("lspui.applied", files, n)
}

// lineOf returns line n of a file, from an open buffer when possible.
func (a *Core) lineOf(path string, n int) string {
	for _, t := range a.Tabs {
		if t.Kind() == TabText && t.Buf.Path == path && n < len(t.Buf.Lines) {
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

// diagnosticPicker lists the diagnostics of the project, file by file.
func (a *Core) diagnosticPicker() []Effect {
	paths := slices.Sorted(maps.Keys(a.Lsp.Diags))
	files := make([]lspui.FileDiagnostics, len(paths))
	for i, p := range paths {
		files[i] = lspui.FileDiagnostics{Path: p, Diags: a.Lsp.Diagnostics(p)}
	}
	return a.lspDid(lspui.Diagnostics(files, a.Rel))
}

// gotoDiagnostic jumps to the next (dir=1) or previous (dir=-1) diagnostic.
func (a *Core) gotoDiagnostic(dir int) []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	return a.lspDid(lspui.StepDiagnostic(t.Buf, a.Lsp.Diagnostics(t.Buf.Path), dir))
}

// Completing reports whether the completion list is open and can be used on
// what is shown.
func (a *Core) Completing() bool { return a.LspUI.Completing(a.shownBuf()) }

// insertCompletion puts the accepted candidate into the current tab, as a step
// that "." repeats.
func (a *Core) insertCompletion(in lspui.Insert) {
	b, start := a.CurText().Buf, in.Start
	a.Follow = true
	if in.Snippet {
		a.snip.Start(b, start, in.Text)
		return
	}
	a.Helix.InsertCompletion(b, start, in.Text)
}

// lspStatus is the running servers of the current tab as the status line shows
// them.
func (a *Core) lspStatus() string {
	t := a.Cur()
	if t == nil || t.Kind() != TabText || t.Lang == nil {
		return ""
	}
	return a.Lsp.Running(t.Lang, t.Buf.Path, t.lspOn.servers)
}

// jumpTo opens the file of l and puts the cursor at the start of its range.
func (a *Core) jumpTo(l lspdata.Location) []Effect {
	a.pushJump()
	if !a.OpenFile(lspdata.Path(l.URI)) {
		return nil
	}
	t := a.Cur()
	t.Buf.Anchor = nil
	p := lspdata.PosIn(t.Buf, l.Range.Start)
	t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
	a.Follow = true
	return a.SetFocus(FocusEditor)
}

// handleLSPReply takes the Events a language server's reply becomes.
func (a *Core) handleLSPReply(ev lspReply) []Effect {
	switch in := ev.(type) {
	case HoverMsg:
		t := a.CurText()
		if a.FullPreview(t) {
			return nil // the popup would be anchored to the hidden buffer
		}
		var diags []lspdata.Diagnostic
		if t != nil {
			diags = a.Lsp.Diagnostics(t.Buf.Path)
		}
		return a.lspDid(a.LspUI.Hover.Take(lspui.HoverReply(in), a.shownBuf(), diags))
	case locationsMsg:
		return a.lspDid(lspui.Locations(in.title, in.locs, a.Rel, a.lineOf))
	case CompletionMsg:
		a.LspUI.TakeCompletion(lspui.CompletionReply(in), a.shownBuf(), a.Helix.Mode == ModeInsert)
	case signatureMsg:
		return a.lspDid(a.LspUI.Sig.Take(lspui.SignatureReply(in), a.shownBuf(), a.Helix.Mode == ModeInsert))
	case workspaceEditMsg:
		a.applyWorkspaceEdit(in.edit)
	case symbolsMsg:
		return a.lspDid(lspui.Symbols(in.syms))
	case symbolQueryMsg:
		if a.Pal.Live() {
			return a.lspDid(a.LspUI.Symbols.Settled(in.typed))
		}
	case workspaceSymbolsMsg:
		if a.Pal.Live() {
			return a.lspDid(a.LspUI.Symbols.Take(in.asked, in.syms, a.Rel))
		}
	case codeActionsMsg:
		return a.lspAnswered(in.client, lspui.Actions(in.actions))
	case codeActionResolvedMsg:
		return a.lspAnswered(in.client, lspui.Resolved(in.action))
	case formatMsg:
		if len(in.edits) > 0 {
			in.tab.Buf.ApplyEdits(lspdata.EditsIn(in.tab.Buf, in.edits))
		}
		if in.save {
			return a.saveTab(in.tab)
		}
		a.Status.InfoText(msg.T("app.formatted"))
	case lspErrMsg:
		a.Status.Fail(in.err)
	case SemanticMsg:
		in.H.ApplySemantic(syntax.Semantic(in))
	}
	return nil
}

// LspEvents is where the language servers send what they have to say.
func (a *Core) LspEvents() <-chan lsp.Event { return a.Lsp.Events() }

// CloseCompletion closes the completion popup.
func (a *Core) CloseCompletion() { a.LspUI.Comp = nil }
