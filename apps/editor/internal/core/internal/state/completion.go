package state

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
)

// CompletionMsg is the language server's completion list.
type CompletionMsg lspui.CompletionReply

// completion asks the language server what can be typed at the cursor of t.
func (a *State) completion(t *desk.Tab) []Effect {
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	if a.embedded != nil {
		a.askField(true)
		return nil
	}
	start := lspui.WordStart(t.Buf)
	pos := t.Buf.Cur
	return a.lspRequest(t, "completionProvider", func(ctx context.Context, c *lsp.Client, t *desk.Tab) Event {
		items, err := c.Completion(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, pos))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return CompletionMsg{Buf: t.Buf, Start: start, Items: items}
	})
}

// afterTyping opens or refreshes the completion and signature popups.
func (a *State) afterTyping(t *desk.Tab, typed rune) []Effect {
	return Batch(a.signatureTyped(t, typed), a.completionTyped(t, typed))
}

func (a *State) completionTyped(t *desk.Tab, r rune) []Effect {
	if a.lspUI.CompletionTyped(r) {
		return nil
	}
	// Typing must not report a missing or starting server; only an explicit
	// request does.
	if a.clientWith(t, "completionProvider") == nil {
		return nil
	}
	cs, _ := a.clientsFor(t)
	for _, c := range cs {
		if c.IsCompletionTrigger(r) {
			return a.completion(t)
		}
	}
	if lspui.WordBegun(t.Buf, r) {
		return a.completion(t)
	}
	return nil
}

// Completing reports whether the completion list is open and can be used on
// what is shown.
func (a *State) Completing() bool { return a.lspUI.Completing(a.shownBuf()) }

// insertCompletion puts the accepted candidate into the current tab, as a step
// that "." repeats.
func (a *State) insertCompletion(in lspui.Insert) {
	b, start := a.CurText().Buf, in.Start
	a.desk.Follow()
	if in.Snippet {
		a.snip.Start(b, start, in.Text)
		return
	}
	a.editKeys.InsertCompletion(b, start, in.Text)
}

// CloseCompletion closes the completion popup.
func (a *State) CloseCompletion() { a.lspUI.CloseCompletion() }
