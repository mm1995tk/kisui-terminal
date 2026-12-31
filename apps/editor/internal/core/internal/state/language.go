package state

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The language servers (internal/core/internal/flow/language) in the editor: what follows
// from their answers in the files, the palette, the clipboard and the status line.

// LspTimeout is how long a RunLSP may take.
const LspTimeout = 10 * time.Second

// langDid does what the outcomes of the language servers' part ask of the editor.
func (a *State) langDid(outcomes []language.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case language.Ask:
			effs = append(effs, RunLSP{Run: func(ctx context.Context) Event {
				if r := o.Run(ctx); r != nil {
					return LSPReply{Reply: r}
				}
				return nil
			}})
		case language.Show:
			effs = append(effs, a.lspAnswered(o.From, o.Outs)...)
		case language.Formatted:
			effs = append(effs, a.formatted(o.Tab, o.Save)...)
		case language.ShowDocument:
			effs = append(effs, a.showDocument(o.URI)...)
		case language.Failed:
			a.status.Fail(o.Err)
		}
	}
	return effs
}

// lspDid does what the outcomes of the popups of the language servers ask of the editor.
func (a *State) lspDid(outcomes []lspui.Outcome) []Effect {
	var none language.Server
	return a.lspAnswered(none, outcomes)
}

// lspAnswered is lspDid for what the server from answered: a code action goes
// back to the server that offered it.
func (a *State) lspAnswered(from language.Server, outcomes []lspui.Outcome) []Effect {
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
			a.desk.Follow()
		case lspui.Pick:
			effs = append(effs, a.pal.Pick(o.Title, rowItems(o.Rows), func(i int) []Effect {
				return a.lspAnswered(from, o.Rows[i].Picked())
			})...)
		case lspui.SymbolsTyped:
			effs = append(effs, StartTimer{After: o.After, Fire: symbolsSettled{typed: o}})
		case lspui.SymbolsWanted:
			effs = append(effs, a.langDid(a.lang.QuerySymbols(o, a.pal.Input().Value()))...)
		case lspui.Relist:
			if a.pal.Live() {
				a.pal.Relist(rowItems(o.Rows))
			}
		case lspui.Resolve:
			effs = append(effs, a.langDid(a.lang.Resolve(from, o))...)
		case lspui.Edit:
			if a.refusedByTour() {
				return effs // what comes after builds on the edit
			}
			a.applyWorkspaceEdit(o.Files)
		case lspui.Execute:
			if a.refusedByTour() {
				return effs
			}
			effs = append(effs, a.langDid(a.lang.Execute(&a.desk, from, o))...)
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

// applyWorkspaceEdit makes the edits we, each in its file, which is opened for it.
func (a *State) applyWorkspaceEdit(we lspdata.WorkspaceEdit) {
	files, n := 0, 0
	for uri, edits := range we {
		path := lspdata.Path(uri)
		if !a.OpenFile(path) {
			continue
		}
		t := a.desk.CurTab() // the file, not the HEAD view diff mode may show in its place
		if t == nil || t.Kind() != desk.TabText {
			continue
		}
		t.Buf.ApplyEdits(lspdata.EditsIn(t.Buf, edits))
		files++
		n += len(edits)
	}
	a.status.Info(msg.T2(dict.Dict.LSPApplied, files, n))
}

// jumpTo opens the file of l and puts the cursor at the start of its range.
func (a *State) jumpTo(l lspdata.Location) []Effect {
	a.desk.MarkJump(a.desk.Cur())
	if !a.OpenFile(lspdata.Path(l.URI)) {
		return nil
	}
	t := a.desk.Cur()
	p := lspdata.PosIn(t.Buf, l.Range.Start)
	t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
	a.desk.Follow()
	return a.SetFocus(regions.FocusEditor)
}

// showDocument shows the file or the web page at uri, because a server wants it.
func (a *State) showDocument(uri string) []Effect {
	if !strings.HasPrefix(uri, "file:") {
		return a.openURL(uri)
	}
	if a.OpenFile(lspdata.Path(uri)) {
		return a.SetFocus(regions.FocusEditor)
	}
	return nil
}

// insertCompletion puts the accepted candidate into the current tab, as a step
// that "." repeats.
func (a *State) insertCompletion(in lspui.Insert) {
	b, start := a.desk.CurText().Buf, in.Start
	a.desk.Follow()
	if in.Snippet {
		a.snip.Start(b, start, in.Text)
		return
	}
	a.editKeys.InsertCompletion(b, start, in.Text)
}

// attachLSP opens t on the language servers of its language, which single-file mode does
// without.
func (a *State) attachLSP(t *desk.Tab) {
	if a.single {
		return
	}
	for _, err := range a.lang.Attach(t) {
		a.status.Fail(err)
	}
}

// ---- what the person asks for ----

// completion asks what can be typed at the cursor of t: the language server, or for a
// field the App it is in.
func (a *State) completion(t *desk.Tab) []Effect {
	if a.embedded != nil && t.IsText() {
		a.askField(true)
		return nil
	}
	return a.langDid(a.lang.Completion(&a.desk, t))
}

// rename asks for the new name of what the cursor of t is on, and has it renamed.
func (a *State) rename(t *desk.Tab) []Effect {
	if !t.IsText() {
		return nil
	}
	pos := t.Buf.Cur
	old := lspui.WordAt(t.Buf)
	return a.pal.Ask(msg.T(dict.Dict.NewName), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return a.langDid(a.lang.Rename(&a.desk, t, pos, v))
	})
}

// codeAction lists the quick fixes and refactorings for the selection, or
// for the cursor position when nothing is selected.
func (a *State) codeAction() []Effect {
	return a.langDid(a.lang.Actions(&a.desk, a.desk.Editable()))
}

// workspaceSymbols opens a picker over the project's symbols. The language
// server does the matching: the list is asked for again as the input changes.
func (a *State) workspaceSymbols() []Effect {
	outs, ok := a.lang.OpenSymbols(&a.desk, a.desk.Cur())
	if !ok {
		return a.langDid(outs)
	}
	return a.pal.pickLive(msg.T(dict.Dict.SpaceWorkspaceSymbols), func(i int) []Effect {
		return a.lspDid(a.lang.Popups().Symbols().Picked(i))
	})
}

// Completing reports whether the completion list is open and can be used on
// what is shown.
func (a *State) Completing() bool { return a.lang.Completing(&a.desk) }

// CloseCompletion closes the completion popup.
func (a *State) CloseCompletion() { a.lang.Popups().CloseCompletion() }

// shownBuf is the text of the current tab, or nil when it holds none.
func (a *State) shownBuf() *buffer.Buffer {
	if t := a.desk.CurText(); t != nil {
		return t.Buf
	}
	return nil
}

// languageOperations is the operations that ask the language servers.
var languageOperations = operations{
	"hover":                   func(a *State) []Effect { return a.langDid(a.lang.Hover(&a.desk, a.desk.Cur())) },
	"goto_definition":         func(a *State) []Effect { return a.langDid(a.lang.Definition(&a.desk, a.desk.Cur())) },
	"goto_reference":          func(a *State) []Effect { return a.langDid(a.lang.References(&a.desk, a.desk.Cur())) },
	"rename_symbol":           func(a *State) []Effect { return a.rename(a.desk.Editable()) },
	"code_action":             (*State).codeAction,
	"symbol_picker":           func(a *State) []Effect { return a.langDid(a.lang.DocumentSymbols(&a.desk, a.desk.Cur())) },
	"workspace_symbol_picker": (*State).workspaceSymbols,
	"diagnostics_picker":      func(a *State) []Effect { return a.langDid(a.lang.ListDiagnostics()) },
}

// languageCommand carries out what a ":" command asks of the language servers.
func (a *State) languageCommand(do excmd.LanguageDo) []Effect {
	switch do {
	case excmd.Format:
		return a.formatNow()
	case excmd.Signature:
		return a.langDid(a.lang.Signature(&a.desk, a.desk.CurText()))
	case excmd.CodeAction:
		return a.codeAction()
	case excmd.Symbols:
		return a.langDid(a.lang.DocumentSymbols(&a.desk, a.desk.Cur()))
	case excmd.AllSymbols:
		return a.workspaceSymbols()
	case excmd.RestartLSP:
		a.restartLSP()
	}
	return nil
}

// restartLSP starts the language servers of the open files again.
func (a *State) restartLSP() {
	a.lang.Restart()
	for _, t := range a.desk.All() {
		if t.Kind() == desk.TabText {
			a.attachLSP(t)
		}
	}
	a.status.Info(msg.T(dict.Dict.ExLSPRestarted))
}

// formatted is what follows the text of t being formatted: it is saved, or the person is
// told.
func (a *State) formatted(t *desk.Tab, save bool) []Effect {
	if save {
		a.saveTab(t)
		return nil
	}
	a.status.Info(msg.T(dict.Dict.Formatted))
	return nil
}

// formatNow formats the current file because the person asked for it.
func (a *State) formatNow() []Effect {
	if a.desk.Editable() == nil {
		return nil
	}
	return a.Format(false)
}

// Format formats the current file with its formatter or language server; save
// saves it afterwards.
func (a *State) Format(save bool) []Effect {
	return a.langDid(a.lang.Format(&a.desk, a.desk.Cur(), save))
}
