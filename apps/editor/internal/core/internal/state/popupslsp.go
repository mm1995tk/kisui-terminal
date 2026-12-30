package state

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// fieldListRows is how many candidates a field shows at once.
const fieldListRows = 8

// completionPopup is the candidates for the word being typed.
func (a *State) completionPopup(r PaneRoom) (p view.Popup, ok bool) {
	t := a.CurText()
	if t == nil || a.FullPreview(t) || !a.Completing() {
		return p, false
	}
	c := a.lspUI.Completion()
	rows, at, typed := max(3, r.Rows/2), t.Buf.Cur, 0
	if a.IsField() {
		// a field is only a few rows high, and its list goes beyond it
		rows, at, typed = fieldListRows, c.Start(), t.Buf.Cur.Col-c.Start().Col
	}
	top, shown := c.InView(rows)
	items := make([]view.Item, len(shown))
	for i, it := range shown {
		label := []style.Span{view.Say(cells.Visible(it.Label), "")}
		if l := []rune(it.Label); 0 < typed && typed <= len(l) {
			label = []style.Span{view.Loud(cells.Visible(string(l[:typed])), style.StylePaletteHi), view.Say(cells.Visible(string(l[typed:])), "")}
		}
		items[i] = view.Item{
			Key: "", Mark: "", Label: label, Detail: []style.Span{view.Say(cells.Visible(it.Detail), "")},
			Kind: lspui.KindName(it.Kind), Group: false, Toggle: view.ToggleNone, About: nil,
		}
	}
	return view.Popup{
		Name: view.PopupCompletion, At: a.textAt(t, at), Title: "", More: "", Fields: nil,
		Body: []view.View{view.List{Items: items, Active: c.Sel - top, Top: top, Total: len(c.Items), Flow: view.FlowRows, Empty: ""}}, Hint: "", Keys: nil, From: shape.NoHint, Sections: nil,
	}, true
}

// signaturePopup is the signature of the call the cursor is in, above it. A
// completion or a hover takes its place.
func (a *State) signaturePopup() (p view.Popup, ok bool) {
	if a.lspUI.CompletionOpen() || a.lspUI.Hover.Open() || !a.sigVisible() {
		return p, false
	}
	before, param, after := a.lspUI.Sig.Parts()
	line := textline.Plain(0, []style.Span{
		view.Say(cells.Visible(before), ""), view.Loud(cells.Visible(param), style.StylePaletteHi), view.Say(cells.Visible(after), ""),
	})
	at := a.CursorAt(a.CurText())
	at.Above = true
	return view.Popup{
		Name: view.PopupSignature, At: at, Title: "", More: "", Fields: nil,
		Body: []view.View{shape.ReadText("", []textline.Line{line}, 0, 1, 0, 1)}, Hint: "", Keys: nil, From: shape.NoHint, Sections: nil,
	}, true
}

// hoverShown reports whether the hover popup is on the screen.
func (a *State) hoverShown() bool {
	t := a.CurText()
	return a.lspUI.Hover.Open() && t != nil && !a.FullPreview(t) && !a.Completing()
}

// hoverView is the hover popup laid out in the room r. Its height is that of the
// larger free side of what it hangs from, so that it hides none of it; the
// zoomed one takes about two thirds of the pane whatever the text is, and is
// never narrower than it was.
func (a *State) hoverView(r PaneRoom) lspui.HoverView {
	w, h := min(80, r.Width-2), r.Rows*2/3-a.regions.Sizes().PopupPad/2
	if a.lspUI.Hover.Zoomed() {
		return a.lspUI.Hover.View(max(r.Width*2/3, w, 20), max(h, 8))
	}
	t := a.CurText()
	above := a.textAt(t, a.lspUI.Anchor(t.Buf)).Row - a.TextTop(t)
	return a.lspUI.Hover.View(w, max(min(h, max(above, r.Rows-above-1)-a.regions.Sizes().PopupPad/2), 6))
}

// fitHover keeps the scroll of the hover popup inside its rows in the room r. A
// popup that opens again starts without the old selection.
func (a *State) fitHover(r PaneRoom) {
	if hp := &a.lspUI.Hover; !hp.Open() && !hp.Selecting() {
		hp.DropSel()
	}
	if a.hoverShown() {
		a.lspUI.Hover.Fit(a.hoverView(r))
	}
}

// hoverPopup is the hover popup: its sections in one text, each with a heading,
// and a rule between two. It hangs from the character it describes (the
// pointer's for a hover it triggered, the cursor's otherwise), and stands in the
// middle of the pane while it is zoomed.
func (a *State) hoverPopup(r PaneRoom) (p view.Popup, ok bool) {
	if !a.hoverShown() {
		return p, false
	}
	hp, t := &a.lspUI.Hover, a.CurText()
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
		at = a.textAt(t, a.lspUI.Anchor(t.Buf))
	}
	keys := shape.HintsIn(msg.T(dict.Dict.HoverKeys))
	return view.Popup{
		Name: view.PopupHover, At: at, Title: "", More: "", Fields: nil,
		Body: []view.View{shape.ReadText("", lines, top, v.Height, v.Width, v.Total())}, Hint: shape.HintLine(keys, shape.NameThenKey, "  "), Keys: keys, From: shape.NoHint, Sections: a.hoverSections(v),
	}, true
}

// hoverSections is the sections of the hover popup laid out as v, not wrapped.
func (a *State) hoverSections(v lspui.HoverView) []view.Section {
	parts := v.Parts()
	out := make([]view.Section, len(parts))
	for i, p := range parts {
		blocks := make([]view.Block, len(p.Blocks))
		for j, b := range p.Blocks {
			blocks[j] = view.Block{Code: b.Code, Lines: b.Lines}
		}
		out[i] = view.Section{
			Title: shape.Say(p.Head.Title), Tag: view.Say(shape.Say(p.Head.Severity), p.Head.SevStyle),
			Current: i == a.lspUI.Hover.Focus(), Copied: i == a.lspUI.Hover.Copied(),
			Focus: fmt.Sprint(PressHoverSection, i), Copy: fmt.Sprint(PressHoverCopy, i), Blocks: blocks,
		}
	}
	return out
}

// hoverHeading is the heading of a section of the hover popup, on line no: a mark
// and a title, filled and bright for the current section, with the severity of a
// diagnostic, and at the right end the icon that copies the section. A press on
// the rest of it makes the section the current one.
func (a *State) hoverHeading(no int, h *lspui.HoverHead) textline.Line {
	mark, title := view.Say("○ ", style.StyleDim), view.Say(shape.Say(h.Title), style.StyleDim)
	icon := style.StyleDim
	if h.Section == a.lspUI.Hover.Focus() {
		mark, title, icon = view.Say("● ", style.StyleAccent), view.Loud(title.Text, ""), ""
	}
	spans := []style.Span{view.Button(mark, fmt.Sprint(PressHoverSection, h.Section)), title}
	if !h.Severity.IsZero() {
		spans = append(spans, view.Say("  ", ""), view.Say(shape.Say(h.Severity), h.SevStyle))
	}
	copyIt, copied := a.copyWords()
	copyIt, copied = strings.TrimSpace(copyIt), strings.TrimSpace(copied)
	w := max(ansi.StringWidth(copyIt), ansi.StringWidth(copied))
	if h.Section == a.lspUI.Hover.Copied() {
		copyIt, icon = copied, style.StyleDiffAddSign
	}
	line := textline.Plain(no, spans)
	line.Right = []style.Span{view.Button(view.Say(cells.Fit(copyIt, w), icon), fmt.Sprint(PressHoverCopy, h.Section))}
	return line
}
