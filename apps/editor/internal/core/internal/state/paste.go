package state

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/clipboard"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// HandlePaste sends a bracketed paste to whatever has the keyboard, the same
// way HandleKey routes keys. Overlays that take no text ignore it.
func (a *State) HandlePaste(in keys.Paste) []Effect {
	to := a.taker()
	if to == takerLeaving || to == takerTrust {
		return nil // nothing happens until the question is answered, and the status line stays
	}
	a.status.Clear()
	if effs, handled := a.pasteTo(to, in); handled {
		return effs
	}
	switch {
	case a.regions.Focus() == regions.FocusTerminal:
		s := strings.ReplaceAll(strings.ReplaceAll(in.Content, "\r\n", "\r"), "\n", "\r")
		a.out.ui.TermPaste(s)
		return nil
	case a.regions.Focus() != regions.FocusEditor:
		return nil
	}
	return a.onSide(func(t *desk.Tab) []Effect { return a.pasteInEditor(t, in) })
}

// pasteInEditor takes a paste while the editor has the keys: it goes to the
// text of t in insert mode.
func (a *State) pasteInEditor(t *desk.Tab, in keys.Paste) []Effect {
	if !t.IsText() {
		return nil
	}
	if t.Buf.Refuse() || a.editKeys.Mode() != editkeys.Insert {
		return nil
	}
	if a.desk.FullPreview(t) {
		a.status.Info(msg.T(dict.Dict.FullPreview))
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
	return a.editKeys.Register()
}
