package core

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/feature/lspui"
)

// completionPopup is the candidates for the word being typed.
func (a *Core) completionPopup(r PaneRoom) (p view.Popup, ok bool) {
	t := a.CurText()
	if t == nil || a.FullPreview(t) || !a.Completing() {
		return p, false
	}
	c := a.LspUI.Comp
	top, shown := c.InView(max(3, r.Rows/2))
	items := make([]view.Item, len(shown))
	for i, it := range shown {
		items[i] = view.Item{
			Key: "", Mark: "", Label: []style.Span{view.Say(cells.Visible(it.Label), "")}, Detail: []style.Span{view.Say(cells.Visible(it.Detail), "")},
			Kind: lspui.KindName(it.Kind), Group: false, Toggle: view.ToggleNone,
		}
	}
	return view.Popup{
		Name: view.PopupCompletion, At: a.textAt(t, t.Buf.Cur), Title: "", Fields: nil,
		Body: []view.View{view.List{Items: items, Active: c.Sel - top, Top: top, Total: len(c.Items), Flow: view.FlowRows, Empty: ""}}, Hint: "",
	}, true
}

// signaturePopup is the signature of the call the cursor is in, above it. A
// completion or a hover takes its place.
func (a *Core) signaturePopup() (p view.Popup, ok bool) {
	if a.LspUI.Comp != nil || a.LspUI.Hover.Open() || !a.sigVisible() {
		return p, false
	}
	before, param, after := a.LspUI.Sig.Parts()
	line := textline.Plain(0, []style.Span{
		view.Say(cells.Visible(before), ""), view.Loud(cells.Visible(param), style.StylePaletteHi), view.Say(cells.Visible(after), ""),
	})
	at := a.CursorAt(a.CurText())
	at.Above = true
	return view.Popup{
		Name: view.PopupSignature, At: at, Title: "", Fields: nil,
		Body: []view.View{readText("", []textline.Line{line}, 0, 1, 0, 1)}, Hint: "",
	}, true
}

// hoverShown reports whether the hover popup is on the screen.
func (a *Core) hoverShown() bool {
	t := a.CurText()
	return a.LspUI.Hover.Open() && t != nil && !a.FullPreview(t) && !a.Completing()
}

// hoverView is the hover popup laid out in the room r. Its height is that of the
// larger free side of what it hangs from, so that it hides none of it; the
// zoomed one takes about two thirds of the pane whatever the text is, and is
// never narrower than it was.
func (a *Core) hoverView(r PaneRoom) lspui.HoverView {
	w, h := min(80, r.Width-2), r.Rows*2/3
	if a.LspUI.Hover.Zoomed() {
		return a.LspUI.Hover.View(max(r.Width*2/3, w, 20), max(h, 8))
	}
	t := a.CurText()
	above := a.textAt(t, a.LspUI.Anchor(t.Buf)).Row - a.TextTop(t)
	return a.LspUI.Hover.View(w, max(min(h, max(above, r.Rows-above-1)), 6))
}

// fitHover keeps the scroll of the hover popup inside its rows in the room r.
func (a *Core) fitHover(r PaneRoom) {
	if a.hoverShown() {
		a.LspUI.Hover.Fit(a.hoverView(r))
	}
}

// hoverPopup is the hover popup: its sections in one text, each with a heading,
// and a rule between two. It hangs from the character it describes (the
// pointer's for a hover it triggered, the cursor's otherwise), and stands in the
// middle of the pane while it is zoomed.
func (a *Core) hoverPopup(r PaneRoom) (p view.Popup, ok bool) {
	if !a.hoverShown() {
		return p, false
	}
	hp, t := &a.LspUI.Hover, a.CurText()
	v := a.hoverView(r)
	top, rows := v.InView(hp.Scroll)
	lines := make([]textline.Line, len(rows))
	for i, l := range rows {
		switch {
		case l.No < 0:
			lines[i] = textline.Blank()
		case l.Rule:
			lines[i] = textline.Rule(l.No)
		case l.Head != nil:
			lines[i] = a.hoverHeading(l.No, l.Head)
		default:
			lines[i] = textline.Plain(l.No, l.Spans)
		}
	}
	var at view.Anchor = view.AtPlace{Place: view.PlaceMiddle}
	if !hp.Zoomed() {
		at = a.textAt(t, a.LspUI.Anchor(t.Buf))
	}
	return view.Popup{
		Name: view.PopupHover, At: at, Title: "", Fields: nil,
		Body: []view.View{readText("", lines, top, v.Height, v.Width, v.Total())}, Hint: a.say(msg.T("hover.keys")),
	}, true
}

// hoverHeading is the heading of a section of the hover popup, on line no: a mark
// and a title, filled and bright for the current section, with the severity of a
// diagnostic, and at the right end the icon that copies the section. A press on
// the rest of it makes the section the current one.
func (a *Core) hoverHeading(no int, h *lspui.HoverHead) textline.Line {
	mark, title := view.Say("○ ", style.StyleDim), view.Say(a.say(h.Title), style.StyleDim)
	icon := style.StyleDim
	if h.Section == a.LspUI.Hover.Focus() {
		mark, title, icon = view.Say("● ", style.StyleAccent), view.Loud(title.Text, ""), ""
	}
	spans := []style.Span{view.Button(mark, fmt.Sprint(PressHoverSection, h.Section)), title}
	if !h.Severity.IsZero() {
		spans = append(spans, view.Say("  ", ""), view.Say(a.say(h.Severity), h.SevStyle))
	}
	copyIt, copied := a.copyWords()
	copyIt, copied = strings.TrimSpace(copyIt), strings.TrimSpace(copied)
	w := max(ansi.StringWidth(copyIt), ansi.StringWidth(copied))
	if h.Section == a.LspUI.Hover.Copied() {
		copyIt, icon = copied, style.StyleDiffAddSign
	}
	line := textline.Plain(no, spans)
	line.Right = []style.Span{view.Button(view.Say(cells.Fit(copyIt, w), icon), fmt.Sprint(PressHoverCopy, h.Section))}
	return line
}
