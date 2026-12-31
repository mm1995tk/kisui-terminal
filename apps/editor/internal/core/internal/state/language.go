package state

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The language servers (internal/core/internal/flow/language) in the editor: what follows
// from their answers in the files, the palette, the clipboard and the status line.

// LspTimeout is how long a RunLSP may take.
const LspTimeout = 10 * time.Second

// Language asks the language servers what the person wants to know of the text, and does
// what their answers and their popups ask of the editor.
type Language struct {
	Servers *language.State
	Desk    *desk.State
	Files   stage.Files
	Keys    *editkeys.State // repeats an accepted completion
	Snippet *snippet.State
	Palette *Palette // the lists to pick from, and the new name
	Status  *statusline.State
	Edits   Edits
	Copies  HoverCopies

	// OpenURL opens a web page that a server wants shown. It is the editor's: the hover
	// popup opens its links with it too.
	OpenURL func(url string) []Effect
}

// language is the language servers with what follows from their answers.
func (a *State) language() Language {
	return Language{
		Servers: &a.lang,
		Desk:    &a.desk,
		Files:   a.files(),
		Keys:    &a.editKeys,
		Snippet: &a.snip,
		Palette: a.pal,
		Status:  &a.status,
		Edits:   a.edits(),
		Copies:  HoverCopies{Copy: a.CopyText, UI: a.out.ui, Status: &a.status},
		OpenURL: a.openURL,
	}
}

// HoverCopies is what the person copies from the hover popup.
type HoverCopies struct {
	// Copy is how the editor copies any text: to the history of yanks, the register and
	// the clipboard.
	Copy   func(text string)
	UI     DisplayPort
	Status *statusline.State
}

// section copies a section of the popup. Its icon shows the copy for a moment.
func (x HoverCopies) section(o lspui.Copied) []Effect {
	x.Copy(o.Text)
	return []Effect{StartTimer{After: hoverCopiedFor, Fire: HoverCopiedFade{copied: o}}}
}

// selection copies the text selected in the popup.
func (x HoverCopies) selection(o lspui.SelCopied) {
	x.Copy(o.Text)
	x.Status.Info(msg.T1(dict.Dict.CopiedHoverSelection, utf8.RuneCountInString(o.Text)))
	x.UI.SelectionCopied()
}

// did does what the outcomes of the language servers' part ask of the editor.
func (x Language) did(outcomes []language.Outcome) []Effect {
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
			effs = append(effs, x.answered(o.From, o.Outs)...)
		case language.Formatted:
			x.formatted(o.Tab, o.Save)
		case language.ShowDocument:
			effs = append(effs, x.showDocument(o.URI)...)
		case language.Failed:
			x.Status.Fail(o.Err)
		}
	}
	return effs
}

// popupsDid does what the outcomes of the popups of the language servers ask of the editor.
func (x Language) popupsDid(outcomes []lspui.Outcome) []Effect {
	var none language.Server
	return x.answered(none, outcomes)
}

// answered is popupsDid for what the server from answered: a code action goes
// back to the server that offered it.
func (x Language) answered(from language.Server, outcomes []lspui.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case lspui.Dwell:
			effs = append(effs, StartTimer{After: o.After, Fire: HoverDwell{Seq: o.Seq}})
		case lspui.Copied:
			effs = append(effs, x.Copies.section(o)...)
		case lspui.SelCopied:
			x.Copies.selection(o)
		case lspui.Insert:
			x.insertCompletion(o)
		case lspui.Goto:
			x.jumpTo(o.To)
		case lspui.MoveCursor:
			b := o.In
			b.Anchor = nil
			b.SetCursor(o.To.Row, buffer.VisualCol(b.Lines[o.To.Row], o.To.Col), false)
			x.Desk.Follow()
		case lspui.Pick:
			effs = append(effs, x.Palette.Pick(o.Title, rowItems(o.Rows), func(i int) []Effect {
				return x.answered(from, o.Rows[i].Picked())
			})...)
		case lspui.SymbolsTyped:
			effs = append(effs, StartTimer{After: o.After, Fire: symbolsSettled{typed: o}})
		case lspui.SymbolsWanted:
			effs = append(effs, x.did(x.Servers.QuerySymbols(o, x.Palette.Input().Value()))...)
		case lspui.Relist:
			if x.Palette.Live() {
				x.Palette.Relist(rowItems(o.Rows))
			}
		case lspui.Resolve:
			effs = append(effs, x.did(x.Servers.Resolve(from, o))...)
		case lspui.Edit:
			if x.Edits.refusedByTour() {
				return effs // what comes after builds on the edit
			}
			x.Edits.apply(o.Files)
		case lspui.Execute:
			if x.Edits.refusedByTour() {
				return effs
			}
			effs = append(effs, x.did(x.Servers.Execute(x.Desk, from, o))...)
		case lspui.Notice:
			x.Status.Say(o.Msg, o.Bad)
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

// jumpTo opens the file of l and puts the cursor at the start of its range.
func (x Language) jumpTo(l lspdata.Location) {
	x.Files.GoTo(lspdata.Path(l.URI), func(t *desk.Tab) {
		p := lspdata.PosIn(t.Buf, l.Range.Start)
		t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
		x.Desk.Follow()
	})
}

// showDocument shows the file or the web page at uri, because a server wants it.
func (x Language) showDocument(uri string) []Effect {
	if !strings.HasPrefix(uri, "file:") {
		return x.OpenURL(uri)
	}
	x.Files.Show(lspdata.Path(uri), nil)
	return nil
}

// insertCompletion puts the accepted candidate into the current tab, as a step
// that "." repeats.
func (x Language) insertCompletion(in lspui.Insert) {
	b := x.Desk.CurText().Buf
	x.Desk.Follow()
	if in.Snippet {
		x.Snippet.Start(b, in.Start, in.Text)
		return
	}
	x.Keys.InsertCompletion(b, in.Start, in.Text)
}

// ---- what the person asks for ----

// rename asks for the new name of what the cursor of t is on, and has it renamed.
func (x Language) rename(t *desk.Tab) []Effect {
	if !t.IsText() {
		return nil
	}
	pos := t.Buf.Cur
	old := lspui.WordAt(t.Buf)
	return x.Palette.Ask(msg.T(dict.Dict.NewName), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return x.did(x.Servers.Rename(x.Desk, t, pos, v))
	})
}

// codeAction lists the quick fixes and refactorings for the selection, or
// for the cursor position when nothing is selected.
func (x Language) codeAction() []Effect {
	return x.did(x.Servers.Actions(x.Desk, x.Desk.Editable()))
}

// workspaceSymbols opens a picker over the project's symbols. The language
// server does the matching: the list is asked for again as the input changes.
func (x Language) workspaceSymbols() []Effect {
	outs, ok := x.Servers.OpenSymbols(x.Desk, x.Desk.Cur())
	if !ok {
		return x.did(outs)
	}
	return x.Palette.pickLive(msg.T(dict.Dict.SpaceWorkspaceSymbols), func(i int) []Effect {
		return x.popupsDid(x.Servers.Popups().Symbols().Picked(i))
	})
}

// command carries out what a ":" command asks of the language servers.
func (x Language) command(do excmd.LanguageDo) []Effect {
	switch do {
	case excmd.Format:
		return x.formatNow()
	case excmd.Signature:
		return x.did(x.Servers.Signature(x.Desk, x.Desk.CurText()))
	case excmd.CodeAction:
		return x.codeAction()
	case excmd.Symbols:
		return x.did(x.Servers.DocumentSymbols(x.Desk, x.Desk.Cur()))
	case excmd.AllSymbols:
		return x.workspaceSymbols()
	case excmd.RestartLSP:
		x.restart()
	}
	return nil
}

// restart starts the language servers of the open files again.
func (x Language) restart() {
	x.Servers.Restart()
	for _, t := range x.Desk.All() {
		if t.Kind() == desk.TabText {
			x.Files.Attach(t)
		}
	}
	x.Status.Info(msg.T(dict.Dict.ExLSPRestarted))
}

// formatted is what follows the text of t being formatted: it is saved, or the person is
// told.
func (x Language) formatted(t *desk.Tab, save bool) {
	if save {
		x.Files.Save(t)
		return
	}
	x.Status.Info(msg.T(dict.Dict.Formatted))
}

// formatNow formats the current file, with its formatter or its language server, because the
// person asked for it.
func (x Language) formatNow() []Effect {
	if x.Desk.Editable() == nil {
		return nil
	}
	return x.did(x.Servers.Format(x.Desk, x.Desk.Cur(), false))
}

// ---- the operations ----

// completion asks what can be typed at the cursor of t: the language server, or for a
// field the App it is in.
func (a *State) completion(t *desk.Tab) []Effect {
	if a.embedded != nil && t.IsText() {
		a.askField(true)
		return nil
	}
	return a.language().did(a.lang.Completion(&a.desk, t))
}

// languageOperations is the operations that ask the language servers.
var languageOperations = operations{
	"hover":                   func(a *State) []Effect { return a.language().did(a.lang.Hover(&a.desk, a.desk.Cur())) },
	"goto_definition":         func(a *State) []Effect { return a.language().did(a.lang.Definition(&a.desk, a.desk.Cur())) },
	"goto_reference":          func(a *State) []Effect { return a.language().did(a.lang.References(&a.desk, a.desk.Cur())) },
	"rename_symbol":           func(a *State) []Effect { return a.language().rename(a.desk.Editable()) },
	"code_action":             func(a *State) []Effect { return a.language().codeAction() },
	"symbol_picker":           func(a *State) []Effect { return a.language().did(a.lang.DocumentSymbols(&a.desk, a.desk.Cur())) },
	"workspace_symbol_picker": func(a *State) []Effect { return a.language().workspaceSymbols() },
	"diagnostics_picker":      func(a *State) []Effect { return a.language().did(a.lang.ListDiagnostics()) },
}
