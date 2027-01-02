package language

import (
	"context"
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/formatter"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// ask.go is what is asked of the servers. Each request first tells them of the edits
// they have not seen, of all the files of d, and carries what its answer is dropped by
// when the person has gone on (reply.go).

// request asks the language server of t that has capability, with f. What stands in the
// way is told: the person asked.
func (s *State) request(d *desk.State, t *desk.Tab, capability string, f func(ctx context.Context, c *lsp.Client) (Reply, error)) []Outcome {
	if !t.IsText() {
		return nil
	}
	if t.Lang() == nil || len(t.Lang().Servers) == 0 {
		return failed(msg.Err(dict.Dict.LSPNoServer))
	}
	c := s.clientWith(t, capability)
	if c == nil {
		return failed(msg.Err1(dict.Dict.LSPUnsupported, capability))
	}
	return []Outcome{s.asked(d, c, f)}
}

// asked asks c with f. When it fails the person is told.
func (s *State) asked(d *desk.State, c *lsp.Client, f func(ctx context.Context, c *lsp.Client) (Reply, error)) Ask {
	s.Sync(d.All())
	return Ask{Run: func(ctx context.Context) Reply {
		r, err := f(ctx, c)
		if err != nil {
			return problem{err: err}
		}
		return r
	}}
}

// quietly is request for what the person did not ask for by name: nothing is told when
// it cannot be asked, nor when it fails.
func (s *State) quietly(d *desk.State, t *desk.Tab, capability string, f func(ctx context.Context, c *lsp.Client) (Reply, error)) []Ask {
	c := s.clientWith(t, capability)
	if c == nil {
		return nil
	}
	s.Sync(d.All())
	return []Ask{{Run: func(ctx context.Context) Reply {
		r, err := f(ctx, c)
		if err != nil {
			return nil
		}
		return r
	}}}
}

// Definition asks where what the cursor of t is on is defined, or on its definition
// already, where it is used.
func (s *State) Definition(d *desk.State, t *desk.Tab) []Outcome {
	return s.request(d, t, "definitionProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		pos := lspdata.PosOf(t.Buf, t.Buf.Cur)
		locs, err := c.Definition(ctx, t.Buf.Path, pos)
		if err != nil {
			return nil, err
		}
		// Already on the definition: list the usages instead, like VS Code.
		if lspui.OnLocation(locs, t.Buf.Path, pos) {
			refs, err := c.References(ctx, t.Buf.Path, pos)
			if err != nil {
				return nil, err
			}
			return locations{title: msg.T(dict.Dict.LSPReferences), locs: lspui.WithoutLocation(refs, t.Buf.Path, pos)}, nil
		}
		return locations{title: msg.T(dict.Dict.LSPDefinition), locs: locs}, nil
	})
}

// References asks where what the cursor of t is on is used.
func (s *State) References(d *desk.State, t *desk.Tab) []Outcome {
	return s.request(d, t, "referencesProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		locs, err := c.References(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, t.Buf.Cur))
		return locations{title: msg.T(dict.Dict.LSPReferences), locs: locs}, err
	})
}

// Rename asks for the edits that give what is at pos of t the name to.
func (s *State) Rename(d *desk.State, t *desk.Tab, pos buffer.Pos, to string) []Outcome {
	return s.request(d, t, "renameProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		we, err := c.Rename(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, pos), to)
		return edits{files: we}, err
	})
}

// Actions asks for the quick fixes and refactorings for the selection of t, or for the
// place of the cursor when nothing is selected.
func (s *State) Actions(d *desk.State, t *desk.Tab) []Outcome {
	if !t.IsText() {
		return nil
	}
	rng, diags := lspui.ActionRange(t.Buf, s.Diagnostics(t.Buf.Path))
	return s.request(d, t, "codeActionProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		found, err := c.CodeActions(ctx, t.Buf.Path, rng, diags)
		return actions{from: c, found: found}, err
	})
}

// Resolve has the server from, which offered the action o, fill in its edit.
func (s *State) Resolve(from Server, o lspui.Resolve) []Outcome {
	return ask(func(ctx context.Context) Reply {
		act, err := from.c.ResolveCodeAction(ctx, o.Action)
		if err != nil {
			return problem{err: err}
		}
		return resolved{from: from.c, action: act}
	})
}

// Execute has the server from run the command of a code action it offered. The edits of
// the command come back as events (TakeEvent).
func (s *State) Execute(d *desk.State, from Server, o lspui.Execute) []Outcome {
	s.Sync(d.All())
	return ask(func(ctx context.Context) Reply {
		if err := from.c.ExecuteCommand(ctx, o.Command); err != nil {
			return problem{err: err}
		}
		return nil
	})
}

// Format has t formatted by the command that the settings name for its language, or
// without one by its server; save says that it is saved after that.
func (s *State) Format(d *desk.State, t *desk.Tab, save bool) []Outcome {
	if !t.IsText() {
		return nil
	}
	if t.Lang() != nil && t.Lang().Formatter != nil {
		by, in, name := t.Lang().Formatter, t.Buf.Text(), s.rel(t.Buf.Path)
		return ask(func(context.Context) Reply { // the command has a time limit of its own
			out, err := formatter.Run(by, s.root, name, in)
			return Rewritten{Tab: t, In: in, Out: out, Err: err, Save: save}
		})
	}
	width, spaces := t.Buf.IndentWidth(), t.Buf.IndentUnit() != "\t"
	return s.request(d, t, "documentFormattingProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		found, err := c.Format(ctx, t.Buf.Path, width, spaces)
		return Formatting{Tab: t, Edits: found, Save: save}, err
	})
}

// ---- the popups ----

// Hover asks about the word under the cursor of t.
func (s *State) Hover(d *desk.State, t *desk.Tab) []Outcome {
	if !t.IsText() {
		return nil
	}
	// The place is taken now: the cursor may move before the request runs.
	asked := lspui.AtCursor(t.Buf)
	path, at := t.Buf.Path, lspdata.PosOf(t.Buf, asked.Pos())
	return s.request(d, t, "hoverProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		text, err := c.Hover(ctx, path, at)
		return Hover{Text: text, Mouse: nil, Cursor: asked}, err
	})
}

// Dwelt asks about the word that the pointer has rested on since the Dwell seq, when it
// is still there.
func (s *State) Dwelt(d *desk.State, seq int) []Ask {
	t := d.CurText()
	asked, ok := s.popups.Hover().Dwelt(seq, text(t))
	if !ok {
		return nil
	}
	path, at := t.Buf.Path, lspdata.PosOf(t.Buf, asked.Pos())
	return s.quietly(d, t, "hoverProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		text, err := c.Hover(ctx, path, at)
		return Hover{Text: text, Mouse: &asked, Cursor: lspui.AtCursor(nil)}, err
	})
}

// Completion asks what can be typed at the cursor of t.
func (s *State) Completion(d *desk.State, t *desk.Tab) []Outcome {
	if !t.IsText() {
		return nil
	}
	return s.request(d, t, "completionProvider", completionAt(t.Buf))
}

// completionAt asks what can be typed where the cursor of b is now.
func completionAt(b *buffer.Buffer) func(ctx context.Context, c *lsp.Client) (Reply, error) {
	start, pos := lspui.WordStart(b), b.Cur
	return func(ctx context.Context, c *lsp.Client) (Reply, error) {
		items, err := c.Completion(ctx, b.Path, lspdata.PosOf(b, pos))
		return Completion{Buf: b, Start: start, Items: items}, err
	}
}

// Signature asks for the signature of the call that the cursor of t is in, because the
// person asked.
func (s *State) Signature(d *desk.State, t *desk.Tab) []Outcome {
	if !t.IsText() {
		return nil
	}
	return s.request(d, t, "signatureHelpProvider", s.signature(t, true))
}

func (s *State) signature(t *desk.Tab, manual bool) func(ctx context.Context, c *lsp.Client) (Reply, error) {
	asked := s.popups.Sig().Ask(t.Buf, manual)
	at := lspdata.PosOf(t.Buf, asked.Pos())
	return func(ctx context.Context, c *lsp.Client) (Reply, error) {
		h, err := c.SignatureHelp(ctx, t.Buf.Path, at)
		return Signature{Asked: asked, Help: h}, err
	}
}

// Typed opens or refreshes the signature help and the completion list after r was typed
// into t. Typing does not report a missing or starting server.
func (s *State) Typed(d *desk.State, t *desk.Tab, r rune) []Ask {
	return append(s.signatureTyped(d, t, r), s.completionTyped(d, t, r)...)
}

// signatureTyped keeps the signature help in step with a typed rune: ")" closes it, a
// trigger character (re)opens it.
func (s *State) signatureTyped(d *desk.State, t *desk.Tab, r rune) []Ask {
	if r == ')' {
		s.popups.Sig().Close()
		return nil
	}
	cs, _ := s.clientsFor(t)
	for _, c := range cs {
		if c.IsSignatureTrigger(r) {
			return s.quietly(d, t, "signatureHelpProvider", s.signature(t, false))
		}
	}
	return nil
}

func (s *State) completionTyped(d *desk.State, t *desk.Tab, r rune) []Ask {
	if s.popups.CompletionTyped(r) {
		return nil
	}
	c := s.clientWith(t, "completionProvider")
	if c == nil {
		return nil
	}
	cs, _ := s.clientsFor(t)
	if slices.ContainsFunc(cs, func(c *lsp.Client) bool { return c.IsCompletionTrigger(r) }) || lspui.WordBegun(t.Buf, r) {
		return []Ask{s.asked(d, c, completionAt(t.Buf))}
	}
	return nil
}

// ---- lists ----

// DocumentSymbols asks for the functions, types and variables of t.
func (s *State) DocumentSymbols(d *desk.State, t *desk.Tab) []Outcome {
	return s.request(d, t, "documentSymbolProvider", func(ctx context.Context, c *lsp.Client) (Reply, error) {
		syms, err := c.DocumentSymbols(ctx, t.Buf.Path)
		return symbols{found: syms}, err
	})
}

// OpenSymbols starts the list of the project's symbols, which the server of t matches
// with what is typed (QuerySymbols). ok is false when there is no such server.
func (s *State) OpenSymbols(d *desk.State, t *desk.Tab) (outs []Outcome, ok bool) {
	if !t.IsText() {
		return nil, false
	}
	if t.Lang() == nil || len(t.Lang().Servers) == 0 {
		return failed(msg.Err(dict.Dict.LSPNoServer)), false
	}
	c := s.clientWith(t, "workspaceSymbolProvider")
	if c == nil {
		return failed(msg.Err(dict.Dict.SymbolsWorkspaceUnsupported)), false
	}
	s.Sync(d.All())
	s.symbols = c
	s.popups.Symbols().Open()
	return nil, true
}

// QuerySymbols asks for the project's symbols that match query, the input when w was
// wanted.
func (s *State) QuerySymbols(w lspui.SymbolsWanted, query string) []Outcome {
	c := s.symbols
	return ask(func(ctx context.Context) Reply {
		syms, err := c.WorkspaceSymbols(ctx, query)
		if err != nil {
			return problem{err: err}
		}
		return projectSymbols{asked: w, found: syms}
	})
}

// ListDiagnostics lists the diagnostics of the project, file by file.
func (s *State) ListDiagnostics() []Outcome {
	paths := s.Diagnosed()
	files := make([]lspui.FileDiagnostics, len(paths))
	for i, p := range paths {
		files[i] = lspui.FileDiagnostics{Path: p, Diags: s.Diagnostics(p)}
	}
	return shown(nil, lspui.Diagnostics(files, s.rel))
}

// StepDiagnostic goes to the next (dir=1) or previous (dir=-1) diagnostic of t.
func (s *State) StepDiagnostic(t *desk.Tab, dir int) []Outcome {
	if !t.IsText() {
		return nil
	}
	return shown(nil, lspui.StepDiagnostic(t.Buf, s.Diagnostics(t.Buf.Path), dir))
}

// rel is how the path of a file is shown.
func (s *State) rel(path string) string { return paths.RelTo(s.root, path) }

// ---- colors ----

// Semantic asks for the semantic tokens of each open text that is behind.
func (s *State) Semantic(tabs []*desk.Tab) []Outcome {
	var outs []Outcome
	for _, t := range tabs {
		outs = append(outs, s.semantic(t)...)
	}
	return outs
}

// semantic asks for the semantic tokens of the text of t as it is now, unless they are
// current, a request is under way, or no server provides them.
func (s *State) semantic(t *desk.Tab) []Outcome {
	if !t.IsText() {
		return nil
	}
	h := t.Syntax()
	if t.Lang() == nil || !h.SemanticBehind(t.Buf) || !t.IsSent() {
		return nil
	}
	c := s.clientWith(t, "semanticTokensProvider")
	if c == nil {
		return nil
	}
	lines, path := h.SemanticAsked(t.Buf), t.Buf.Path
	return ask(func(ctx context.Context) Reply {
		toks, err := c.SemanticTokens(ctx, path)
		var roles [][]string
		ok := err == nil && toks != nil
		if ok {
			roles = lspui.SemanticRoles(lines, toks)
		}
		return Semantic{H: h, Lines: lines, Roles: roles, Ok: ok}
	})
}
