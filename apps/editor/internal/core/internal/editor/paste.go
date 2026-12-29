package editor

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/clipboard"
)

// HandlePaste sends a bracketed paste to whatever has the keyboard, the same
// way HandleKey routes keys. Overlays that take no text ignore it.
func (a *State) HandlePaste(in keys.Paste) []Effect {
	if a.Trust.Ask != nil || a.leaving != nil {
		// nothing happens until the question is answered (handleTrustKey, handleConfirmKey)
		return nil
	}
	a.Status.Msg = msg.Msg{Key: "", Args: nil}
	switch {
	case a.Search.Open:
		return a.searchInput(in)
	case a.Pal.Open:
		return a.paletteInput(in)
	case a.Review.Composer != nil:
		a.Review.Composer.Ta.InsertString(in.Content)
		return nil
	case a.Confirm != nil:
		return nil
	case a.Proposals.Len() > 0, a.Agent.Context != nil, a.InResizeMode():
		return nil
	case a.Cmd.Open:
		return a.cmdlineInput(in)
	case a.finding():
		return a.onSide(func(*Tab) []Effect { return a.findInput(in) })
	case a.Focus == FocusTerminal:
		s := strings.ReplaceAll(strings.ReplaceAll(in.Content, "\r\n", "\r"), "\n", "\r")
		a.port.TermPaste(s)
		return nil
	case a.Focus != FocusEditor:
		return nil
	}
	return a.onSide(func(t *Tab) []Effect { return a.pasteInEditor(t, in) })
}

// pasteInEditor takes a paste while the editor has the keys: it goes to the
// text of t in insert mode.
func (a *State) pasteInEditor(t *Tab, in keys.Paste) []Effect {
	if !t.IsText() {
		return nil
	}
	if t.Buf.Refuse() || a.EditKeys.Mode != editkeys.Insert {
		return nil
	}
	if a.FullPreview(t) {
		a.Status.InfoText(msg.T("app.fullpreview"))
		return nil
	}
	return a.edited(t, editkeys.Paste(t.Buf, in.Content))
}

// pasted is in as a one-line field takes it: Ctrl+V becomes a paste of the
// clipboard, which the fields do not read.
func (a *State) pasted(in keys.Event) keys.Event {
	if k, ok := in.(keys.Key); ok && k.String() == "ctrl+v" {
		return keys.Paste{Content: a.pasteText()}
	}
	return in
}

// pasteText is the text on the clipboard, or the register of the modal editing
// when the clipboard cannot be read.
func (a *State) pasteText() string {
	if s, ok := clipboard.Read(); ok {
		return s
	}
	return a.EditKeys.Register
}
