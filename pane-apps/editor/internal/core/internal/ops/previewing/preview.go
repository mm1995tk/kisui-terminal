package previewing

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Preview is whether the Markdown preview of the current file is shown, and how: beside the
// text or in its place.
type Preview struct {
	desk   *desk.State
	keys   *editkeys.State
	popups *lspui.State
	status *statusline.State
}

// NewPreview is the Markdown preview of the current file of desk.
func NewPreview(desk *desk.State, keys *editkeys.State, popups *lspui.State, status *statusline.State) Preview {
	return Preview{desk: desk, keys: keys, popups: popups, status: status}
}

// Toggle cycles off → beside the buffer → full width → off.
func (p Preview) Toggle() []event.Effect {
	t := p.desk.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) {
		p.status.Fail(msg.Err(dict.Dict.PreviewNeedMd))
		return nil
	}
	p.desk.NextPreview(t)
	p.popups.CloseCompletion()
	p.popups.Hover().Close() // popups are anchored to the hidden buffer
	if t.Preview().Mode() == markdown.PreviewFull && p.keys.Mode() == editkeys.Insert {
		p.keys.BackToNormal() // keystrokes must not edit a buffer that is not visible
	}
	return nil
}

// Show shows the preview beside the buffer of the current file, as the
// first press of the preview key does. It is for the start with --preview: a
// file that is not Markdown stays as it is, with no message.
func (p Preview) Show() {
	t := p.desk.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) || t.Preview().Mode() != markdown.PreviewOff {
		return
	}
	p.Toggle()
}
