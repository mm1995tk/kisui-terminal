package language

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Reply is what a server answered to an Ask, for Take. It carries what the request was
// made for (the file, a sequence number), so that a stale one is dropped.
//
//sumtype:decl
type Reply interface{ isReply() }

type (
	// Hover is the text about a word.
	Hover lspui.HoverReply
	// Completion is the candidates for the word being typed.
	Completion lspui.CompletionReply
	// Signature is the signature of the call the cursor is in.
	Signature lspui.SignatureReply
	// Semantic is the semantic tokens of a text.
	Semantic syntax.Semantic
	// Formatting is the edits that format Tab, to be saved after them when Save is set.
	Formatting struct {
		Tab   *desk.Tab
		Edits []lspdata.TextEdit
		Save  bool
	}
	// Rewritten is what a formatter command made of In, the text of Tab, or Err; Save as in
	// Formatting.
	Rewritten struct {
		Tab     *desk.Tab
		In, Out string
		Err     error
		Save    bool
	}

	locations struct {
		title msg.Msg
		locs  []lspdata.Location
	}
	symbols        struct{ found []lspdata.Symbol }
	projectSymbols struct {
		asked lspui.SymbolsWanted
		found []lspdata.Symbol
	}
	actions struct {
		from  *lsp.Client
		found []lspdata.CodeAction
	}
	resolved struct {
		from   *lsp.Client
		action lspdata.CodeAction
	}
	edits   struct{ files lspdata.WorkspaceEdit }
	problem struct{ err error }
)

func (Hover) isReply()          {}
func (Completion) isReply()     {}
func (Signature) isReply()      {}
func (Semantic) isReply()       {}
func (Formatting) isReply()     {}
func (Rewritten) isReply()      {}
func (locations) isReply()      {}
func (symbols) isReply()        {}
func (projectSymbols) isReply() {}
func (actions) isReply()        {}
func (resolved) isReply()       {}
func (edits) isReply()          {}
func (problem) isReply()        {}

// Take takes an answer of a server. d is the open files as they are now, and typing says
// that what is typed goes into the text.
func (s *State) Take(r Reply, d *desk.State, typing bool) []Outcome {
	t := d.CurText()
	switch r := r.(type) {
	case Hover:
		if d.FullPreview(t) {
			return nil // the popup would be anchored to the hidden text
		}
		var diags []lspdata.Diagnostic
		if t != nil {
			diags = s.Diagnostics(t.Buf.Path)
		}
		return shown(nil, s.popups.Hover().Take(lspui.HoverReply(r), text(t), diags))
	case Completion:
		s.popups.TakeCompletion(lspui.CompletionReply(r), text(t), typing)
	case Signature:
		return shown(nil, s.popups.Sig().Take(lspui.SignatureReply(r), text(t), typing))
	case Semantic:
		r.H.ApplySemantic(syntax.Semantic(r))
	case Formatting:
		if len(r.Edits) > 0 {
			r.Tab.Buf.ApplyEdits(lspdata.EditsIn(r.Tab.Buf, r.Edits))
		}
		return []Outcome{Formatted{Tab: r.Tab, Save: r.Save}}
	case Rewritten:
		return rewritten(r)
	case locations:
		return shown(nil, lspui.Locations(r.title, r.locs, s.rel, func(path string, n int) string { return lineOf(d.All(), path, n) }))
	case symbols:
		return shown(nil, lspui.Symbols(r.found))
	case projectSymbols:
		return shown(nil, s.popups.Symbols().Take(r.asked, r.found, s.rel))
	case actions:
		return shown(r.from, lspui.Actions(r.found))
	case resolved:
		return shown(r.from, lspui.Resolved(r.action))
	case edits:
		return shown(nil, []lspui.Outcome{lspui.Edit{Files: r.files}})
	case problem:
		return failed(r.err)
	}
	return nil
}

// rewritten replaces only the lines that the formatter changed, as one undo step, so the
// cursor and the scroll stay where they were. A text that was edited meanwhile is left.
func rewritten(r Rewritten) []Outcome {
	b := r.Tab.Buf
	switch {
	case r.Err != nil:
		return failed(r.Err)
	case b.Text() != r.In:
		return failed(msg.Err(dict.Dict.FormatterStale))
	}
	if edit, ok := b.EditTo(r.Out); ok {
		b.ApplyEdits([]buffer.Edit{edit})
	}
	return []Outcome{Formatted{Tab: r.Tab, Save: r.Save}}
}

// TakeEvent takes something a server sent on its own: a diagnostic, a message, an edit
// it wants applied, a document it wants shown. tabs is the open files.
func (s *State) TakeEvent(e lsp.Event, tabs []*desk.Tab) []Outcome {
	switch {
	case e.Resolved != nil:
		return s.resolved(*e.Resolved, tabs)
	case e.Err != nil:
		return failed(e.Err)
	case e.Message != "":
		said := msg.S(fmt.Sprintf("[%s] %s", e.Server, cells.FirstLine(e.Message)))
		return shown(nil, []lspui.Outcome{lspui.Notice{Msg: said, Bad: false}})
	case e.Edit != nil:
		if len(e.Edit) > 0 {
			return shown(nil, []lspui.Outcome{lspui.Edit{Files: e.Edit}})
		}
	case e.Document != "":
		return []Outcome{ShowDocument{URI: e.Document}}
	case e.URI != "":
		s.servers.Diagnosed(e)
	}
	return nil
}

// lineOf returns line n of a file, from one of the open tabs when possible.
func lineOf(tabs []*desk.Tab, path string, n int) string {
	for _, t := range tabs {
		if t.IsText() && t.Buf.Path == path && n < len(t.Buf.Lines) {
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
