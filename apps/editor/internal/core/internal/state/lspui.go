package state

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

const LspTimeout = 10 * time.Second

// clientsFor returns the running clients of the servers t is open on, starting
// them if needed, and what went wrong (lsp.Manager.Clients).
func (a *State) clientsFor(t *Tab) ([]*lsp.Client, []error) {
	if t.Kind() != TabText || t.Lang == nil || t.Buf.Path == "" {
		return nil, nil
	}
	return a.out.lsp.Clients(t.Lang, t.Buf.Path, t.lspOn.servers)
}

// clientWith returns the first client for t that supports capability.
func (a *State) clientWith(t *Tab, capability string) *lsp.Client {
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
func (a *State) lspDid(outcomes []lspui.Outcome) []Effect { return a.lspAnswered(nil, outcomes) }

// lspAnswered is lspDid for what the server c answered: a code action goes
// back to the server that offered it.
func (a *State) lspAnswered(c *lsp.Client, outcomes []lspui.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case lspui.Dwell:
			effs = append(effs, StartTimer{After: o.After, Fire: HoverDwell{Seq: o.Seq}})
		case lspui.Copied:
			a.CopyText(o.Text)
			effs = append(effs, StartTimer{After: hoverCopiedFor, Fire: HoverCopiedFade{copied: o}})
		case lspui.SelCopied:
			a.CopyText(o.Text)
			a.status.Info(msg.T1(dict.Dict.CopiedHoverSelection, utf8.RuneCountInString(o.Text)))
			a.out.ui.SelectionCopied()
		case lspui.Insert:
			a.insertCompletion(o)
		case lspui.Goto:
			effs = append(effs, a.jumpTo(o.To)...)
		case lspui.MoveCursor:
			b := o.In
			b.Anchor = nil
			b.SetCursor(o.To.Row, buffer.VisualCol(b.Lines[o.To.Row], o.To.Col), false)
			a.follow = true
		case lspui.Pick:
			effs = append(effs, a.pal.Pick(o.Title, rowItems(o.Rows), func(i int) []Effect {
				return a.lspAnswered(c, o.Rows[i].Picked())
			})...)
		case lspui.SymbolsTyped:
			effs = append(effs, StartTimer{After: o.After, Fire: symbolQueryMsg{typed: o}})
		case lspui.SymbolsWanted:
			effs = append(effs, a.pal.onWanted(o)...)
		case lspui.Relist:
			a.pal.Relist(rowItems(o.Rows))
		case lspui.Resolve:
			effs = append(effs, a.lspReq(func(ctx context.Context) Event {
				r, err := c.ResolveCodeAction(ctx, o.Action)
				if err != nil {
					return lspErrMsg{err: err}
				}
				return codeActionResolvedMsg{client: c, action: r}
			})...)
		case lspui.Edit:
			if a.refusedByTour() {
				return effs // what comes after builds on the edit
			}
			a.applyWorkspaceEdit(o.Files)
		case lspui.Execute:
			if a.refusedByTour() {
				return effs
			}
			a.SyncLSP()
			effs = append(effs, a.lspReq(func(ctx context.Context) Event {
				// the command's own edits come back as workspace/applyEdit events
				if err := c.ExecuteCommand(ctx, o.Command); err != nil {
					return lspErrMsg{err: err}
				}
				return nil
			})...)
		case lspui.Notice:
			a.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// rowItems is rows as the palette lists them.
func rowItems(rows []lspui.Row) []palette.Item {
	items := make([]palette.Item, len(rows))
	for i, r := range rows {
		items[i] = palette.Item{
			Label:  r.Label,
			Detail: r.Detail,
			About:  r.About,
		}
	}
	return items
}

// shownBuf is the text of the current tab, or nil when it holds none.
func (a *State) shownBuf() *buffer.Buffer {
	if t := a.CurText(); t != nil {
		return t.Buf
	}
	return nil
}

// attachLSP configures a newly opened text tab for its language and opens
// it on the language servers.
func (a *State) attachLSP(t *Tab) {
	if a.single || t.Kind() != TabText || t.Buf.Path == "" {
		return
	}
	t.Lang = a.cfg.LanguageFor(t.Buf.Path)
	if t.Lang == nil {
		return
	}
	if t.Lang.IndentUnit != "" {
		t.Buf.SetIndentUnit(t.Lang.IndentUnit)
	}
	t.lspOn.servers = a.out.lsp.ServersFor(t.Lang)
	cs, errs := a.clientsFor(t)
	for _, err := range errs {
		a.status.Fail(err)
	}
	for _, c := range cs {
		c.DidOpen(t.Buf.Path, t.Lang.ID(), t.Buf.Text(), t.Buf.Version+1)
	}
	t.lspOn.version = t.Buf.Version
}

// tsgoResolved takes the answer of `tsc --version`: each open tab with a
// waiting slot gets its server, and is opened on it with its text as it is
// now.
func (a *State) tsgoResolved(r lsp.Resolved) {
	if !a.out.lsp.Found(r) {
		return
	}
	for _, t := range a.tabs.All() {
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
			filled, c, err := a.out.lsp.Fill(t.Lang, t.Buf.Path, s)
			t.lspOn.servers[i] = filled
			if err != nil {
				a.status.Fail(err)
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

func (a *State) detachLSP(t *Tab) {
	cs, _ := a.clientsFor(t)
	for _, c := range cs {
		c.DidClose(t.Buf.Path)
	}
}

// SyncLSP sends didChange for buffers edited since the last sync.
func (a *State) SyncLSP() {
	for _, t := range a.tabs.All() {
		a.syncTab(t)
	}
}

// syncTab sends didChange for t if it was edited since the last sync.
func (a *State) syncTab(t *Tab) {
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

type workspaceEditMsg struct{ edit lspdata.WorkspaceEdit }
type lspErrMsg struct{ err error }

// lspReq builds the []Effect that carries out a RunLSP.
func (a *State) lspReq(run func(ctx context.Context) Event) []Effect {
	return []Effect{RunLSP{Run: run}}
}

// lspRequest asks the language server of t that has capability, with f.
func (a *State) lspRequest(t *Tab, capability string, f func(ctx context.Context, c *lsp.Client, t *Tab) Event) []Effect {
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if t.Lang == nil {
		a.status.Fail(msg.Err(dict.Dict.LSPNoServer))
		return nil
	}
	c := a.clientWith(t, capability)
	if c == nil {
		a.status.Fail(msg.Err1(dict.Dict.LSPUnsupported, capability))
		return nil
	}
	a.SyncLSP()
	return a.lspReq(func(ctx context.Context) Event { return f(ctx, c, t) })
}

func (a *State) gotoDefinition(t *Tab) []Effect {
	return a.lspRequest(t, "definitionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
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
			return locationsMsg{title: msg.T(dict.Dict.LSPReferences), locs: lspui.WithoutLocation(refs, t.Buf.Path, pos)}
		}
		return locationsMsg{title: msg.T(dict.Dict.LSPDefinition), locs: locs}
	})
}

func (a *State) references(t *Tab) []Effect {
	return a.lspRequest(t, "referencesProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		locs, err := c.References(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, t.Buf.Cur))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return locationsMsg{title: msg.T(dict.Dict.LSPReferences), locs: locs}
	})
}

func (a *State) rename(t *Tab) []Effect {
	if t == nil || t.Kind() != TabText {
		return nil
	}
	pos := t.Buf.Cur
	old := lspui.WordAt(t.Buf)
	return a.pal.Ask(msg.T(dict.Dict.NewName), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return a.lspRequest(t, "renameProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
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
func (a *State) codeAction() []Effect {
	t := a.editTab()
	if t == nil {
		return nil
	}
	rng, diags := lspui.ActionRange(t.Buf, a.out.lsp.Diagnostics(t.Buf.Path))
	return a.lspRequest(t, "codeActionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		actions, err := c.CodeActions(ctx, t.Buf.Path, rng, diags)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return codeActionsMsg{client: c, actions: actions}
	})
}

func (a *State) applyWorkspaceEdit(we lspdata.WorkspaceEdit) {
	if a.refusedByTour() {
		return
	}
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
	a.status.Info(msg.T2(dict.Dict.LSPApplied, files, n))
}

// lineOf returns line n of a file, from an open buffer when possible.
func (a *State) lineOf(path string, n int) string {
	for _, t := range a.tabs.All() {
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
func (a *State) diagnosticPicker() []Effect {
	paths := slices.Sorted(maps.Keys(a.out.lsp.Diags))
	files := make([]lspui.FileDiagnostics, len(paths))
	for i, p := range paths {
		files[i] = lspui.FileDiagnostics{Path: p, Diags: a.out.lsp.Diagnostics(p)}
	}
	return a.lspDid(lspui.Diagnostics(files, a.Rel))
}

// gotoDiagnostic jumps to the next (dir=1) or previous (dir=-1) diagnostic
// of t.
func (a *State) gotoDiagnostic(t *Tab, dir int) []Effect {
	if !t.IsText() {
		return nil
	}
	return a.lspDid(lspui.StepDiagnostic(t.Buf, a.out.lsp.Diagnostics(t.Buf.Path), dir))
}

// lspStatus is the running servers of the current tab as the status line shows
// them.
func (a *State) lspStatus() string {
	t := a.Cur()
	if t == nil || t.Kind() != TabText || t.Lang == nil {
		return ""
	}
	return a.out.lsp.Running(t.Lang, t.Buf.Path, t.lspOn.servers)
}

// jumpTo opens the file of l and puts the cursor at the start of its range.
func (a *State) jumpTo(l lspdata.Location) []Effect {
	a.pushJump()
	if !a.OpenFile(lspdata.Path(l.URI)) {
		return nil
	}
	t := a.Cur()
	t.Buf.Anchor = nil
	p := lspdata.PosIn(t.Buf, l.Range.Start)
	t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
	a.follow = true
	return a.SetFocus(regions.FocusEditor)
}

// handleLSPReply takes the Events a language server's reply becomes.
func (a *State) handleLSPReply(ev lspReply) []Effect {
	switch in := ev.(type) {
	case HoverMsg:
		t := a.CurText()
		if a.FullPreview(t) {
			return nil // the popup would be anchored to the hidden buffer
		}
		var diags []lspdata.Diagnostic
		if t != nil {
			diags = a.out.lsp.Diagnostics(t.Buf.Path)
		}
		return a.lspDid(a.lspUI.Hover.Take(lspui.HoverReply(in), a.shownBuf(), diags))
	case locationsMsg:
		return a.lspDid(lspui.Locations(in.title, in.locs, a.Rel, a.lineOf))
	case CompletionMsg:
		a.lspUI.TakeCompletion(lspui.CompletionReply(in), a.shownBuf(), a.editKeys.Mode() == editkeys.Insert)
	case signatureMsg:
		return a.lspDid(a.lspUI.Sig.Take(lspui.SignatureReply(in), a.shownBuf(), a.editKeys.Mode() == editkeys.Insert))
	case workspaceEditMsg:
		a.applyWorkspaceEdit(in.edit)
	case symbolsMsg:
		return a.lspDid(lspui.Symbols(in.syms))
	case symbolQueryMsg:
		if a.pal.Live() {
			return a.lspDid(a.lspUI.Symbols.Settled(in.typed))
		}
	case workspaceSymbolsMsg:
		if a.pal.Live() {
			return a.lspDid(a.lspUI.Symbols.Take(in.asked, in.syms, a.Rel))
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
			return shown(a.saveTab(in.tab))
		}
		a.status.Info(msg.T(dict.Dict.Formatted))
	case lspErrMsg:
		a.status.Fail(in.err)
	case SemanticMsg:
		in.H.ApplySemantic(syntax.Semantic(in))
	}
	return nil
}

// LspEvents is where the language servers send what they have to say.
func (a *State) LspEvents() <-chan lsp.Event { return a.out.lsp.Events() }

func (a *State) handleLSPEvent(e lsp.Event) []Effect {
	switch {
	case e.Resolved != nil:
		a.tsgoResolved(*e.Resolved)
	case e.Err != nil:
		a.status.Fail(e.Err)
	case e.Message != "":
		a.status.Info(msg.S(fmt.Sprintf("[%s] %s", e.Server, cells.FirstLine(e.Message))))
	case e.Edit != nil:
		if len(e.Edit) > 0 {
			a.applyWorkspaceEdit(e.Edit)
		}
	case e.Document != "":
		if strings.HasPrefix(e.Document, "file:") {
			if a.OpenFile(lspdata.Path(e.Document)) {
				return a.SetFocus(regions.FocusEditor)
			}
			return nil
		}
		return a.openURL(e.Document)
	case e.URI != "":
		a.out.lsp.Diagnosed(e)
	}
	return nil
}
