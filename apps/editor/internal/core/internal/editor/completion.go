package editor

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
)

// CompletionMsg is the language server's completion list.
type CompletionMsg lspui.CompletionReply

// completion asks the language server what can be typed at the cursor of t.
func (a *State) completion(t *Tab) []Effect {
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if a.embedded != nil {
		a.askField(true)
		return nil
	}
	start := lspui.WordStart(t.Buf)
	pos := t.Buf.Cur
	return a.lspRequest(t, "completionProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		items, err := c.Completion(ctx, t.Buf.Path, lspdata.PosOf(t.Buf, pos))
		if err != nil {
			return lspErrMsg{err: err}
		}
		return CompletionMsg{Buf: t.Buf, Start: start, Items: items}
	})
}

// afterTyping opens or refreshes the completion and signature popups.
func (a *State) afterTyping(t *Tab, typed rune) []Effect {
	return Batch(a.signatureTyped(t, typed), a.completionTyped(t, typed))
}

func (a *State) completionTyped(t *Tab, r rune) []Effect {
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

func (a *State) handleCompletionKey(msg keys.Key) ([]Effect, bool) {
	if !a.Completing() {
		// Something other than typing moved the cursor (shj point, the IDE
		// connection's openFile, ...): the popup would replace from where it was
		// opened to the cursor. It goes, and the key goes on.
		a.lspUI.Comp = nil
		return nil, false
	}
	switch msg.String() {
	case "up", "ctrl+k", "shift+tab":
		a.lspUI.Comp.Move(-1)
		return nil, true
	case "down", "ctrl+j":
		a.lspUI.Comp.Move(1)
		return nil, true
	case "tab", "enter":
		return a.lspDid(a.lspUI.AcceptCompletion()), true
	case "esc":
		a.lspUI.Comp = nil
		return nil, false
	}
	return nil, false
}

// Completing reports whether the completion list is open and can be used on
// what is shown.
func (a *State) Completing() bool { return a.lspUI.Completing(a.shownBuf()) }

// insertCompletion puts the accepted candidate into the current tab, as a step
// that "." repeats.
func (a *State) insertCompletion(in lspui.Insert) {
	b, start := a.CurText().Buf, in.Start
	a.follow = true
	if in.Snippet {
		a.snip.Start(b, start, in.Text)
		return
	}
	a.editKeys.InsertCompletion(b, start, in.Text)
}

// CloseCompletion closes the completion popup.
func (a *State) CloseCompletion() { a.lspUI.Comp = nil }
