package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// Language is the popups of the language servers, which hang from the current text: the
// candidates for the word being typed, the signature of a call and the hover.
type Language struct {
	Texts Texts
	Lang  *language.State
	Field bool // the editor is a field of an App
	Icons bool // files have icons
}

// fieldListRows is how many candidates a field shows at once.
const fieldListRows = 8

// Completion is the candidates for the word being typed.
func (x Language) Completion(r frame.PaneRoom) (p view.Popup, ok bool) {
	d := x.Texts.desk
	t := d.CurText()
	if t == nil || d.FullPreview(t) || !x.Lang.Completing(d) {
		return p, false
	}
	c := x.Lang.Popups().Completion()
	if x.Field {
		// a field is only a few rows high, and its list goes beyond it
		return shape.Completion(c, x.Texts.At(t, c.Start()), fieldListRows, t.Buf.Cur.Col-c.Start().Col), true
	}
	return shape.Completion(c, x.Texts.At(t, t.Buf.Cur), max(3, r.Rows/2), 0), true
}

// Signature is the signature of the call the cursor is in. A completion or a
// hover takes its place.
func (x Language) Signature() (p view.Popup, ok bool) {
	d, up := x.Texts.desk, x.Lang.Popups()
	if up.CompletionOpen() || up.Hover().Open() || !x.Lang.SignatureShown(d) {
		return p, false
	}
	return shape.Signature(up.Sig(), x.Texts.Cursor(d.CurText())), true
}

// HoverIn is the hover popup, which is shown, laid out in the room r. Its height is that of
// the larger free side of what it hangs from, so that it hides none of it; the
// zoomed one takes about two thirds of the pane whatever the text is, and is
// never narrower than it was.
func (x Language) HoverIn(r frame.PaneRoom) lspui.HoverView {
	hover, pad := x.Lang.Popups().Hover(), x.Texts.sizes.PopupPad/2
	w, h := min(80, r.Width-2), r.Rows*2/3-pad
	if hover.Zoomed() {
		return hover.View(max(r.Width*2/3, w, 20), max(h, 8))
	}
	t := x.Texts.desk.CurText()
	above := x.Texts.At(t, x.Lang.Popups().Anchor(t.Buf)).Row - x.Texts.desk.TextTop(t, x.Texts.Hang(t))
	return hover.View(w, max(min(h, max(above, r.Rows-above-1)-pad), 6))
}

// Hover is the hover popup. It hangs from the character it describes (the
// pointer's for a hover it triggered, the cursor's otherwise), and stands in the
// middle of the pane while it is zoomed.
func (x Language) Hover(r frame.PaneRoom) (p view.Popup, ok bool) {
	d := x.Texts.desk
	if !x.Lang.HoverShown(d) {
		return p, false
	}
	hover, t := x.Lang.Popups().Hover(), d.CurText()
	var at view.Anchor = view.AtPlace{Place: view.PlaceMiddle}
	if !hover.Zoomed() {
		at = x.Texts.At(t, x.Lang.Popups().Anchor(t.Buf))
	}
	return shape.Hover(hover, x.HoverIn(r), at, x.Icons), true
}
