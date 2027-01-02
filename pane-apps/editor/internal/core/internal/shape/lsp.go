package shape

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Completion is the candidates c for the word being typed, rows of them. The first
// typed characters of each are what the word has already.
func Completion(c *lspui.CompletionPopup, at view.Anchor, rows, typed int) view.Popup {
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
		Name: view.PopupCompletion, At: at, Title: "", More: "", Fields: nil,
		Body: []view.View{view.List{Items: items, Active: c.Sel() - top, Top: top, Total: len(c.Items()), Flow: view.FlowRows, Empty: ""}}, Hint: "", Keys: nil, From: NoHint, Sections: nil,
	}
}

// Signature is the signature of the call the cursor is in, above it.
func Signature(sig *lspui.SigHelp, at view.AtText) view.Popup {
	before, param, after := sig.Parts()
	line := textline.Plain(0, []style.Span{
		view.Say(cells.Visible(before), ""), view.Loud(cells.Visible(param), style.StylePaletteHi), view.Say(cells.Visible(after), ""),
	})
	at.Above = true
	return view.Popup{
		Name: view.PopupSignature, At: at, Title: "", More: "", Fields: nil,
		Body: []view.View{ReadText("", []textline.Line{line}, 0, 1, 0, 1)}, Hint: "", Keys: nil, From: NoHint, Sections: nil,
	}
}

// Hover is the hover popup hp laid out as v: its sections in one text, each with a
// heading, and a rule between two. icons is whether icons are shown as glyphs.
func Hover(hp *lspui.HoverPopup, v lspui.HoverView, at view.Anchor, icons bool) view.Popup {
	top, rows := v.InView(hp.Scroll())
	lines := make([]textline.Line, len(rows))
	for i, l := range rows {
		switch {
		case l.No < 0:
			lines[i] = textline.Blank()
		case l.Rule:
			lines[i] = textline.Rule(l.No)
		case l.Head != nil:
			lines[i] = hoverHeading(hp, l.No, l.Head, icons)
		default:
			lines[i] = textline.Plain(l.No, l.Spans)
		}
	}
	keys := HintsIn(msg.T(dict.Dict.HoverKeys))
	return view.Popup{
		Name: view.PopupHover, At: at, Title: "", More: "", Fields: nil,
		Body: []view.View{ReadText("", lines, top, v.Height, v.Width, v.Total())}, Hint: HintLine(keys, NameThenKey, "  "), Keys: keys, From: NoHint, Sections: hoverSections(hp, v),
	}
}

// hoverSections is the sections of the hover popup laid out as v, not wrapped.
func hoverSections(hp *lspui.HoverPopup, v lspui.HoverView) []view.Section {
	parts := v.Parts()
	out := make([]view.Section, len(parts))
	for i, p := range parts {
		blocks := make([]view.Block, len(p.Blocks))
		for j, b := range p.Blocks {
			blocks[j] = view.Block{Code: b.Code, Lines: b.Lines}
		}
		out[i] = view.Section{
			Title: Say(p.Head.Title), Tag: view.Say(Say(p.Head.Severity), p.Head.SevStyle),
			Current: i == hp.Focus(), Copied: i == hp.Copied(),
			Focus: fmt.Sprint(PressHoverSection, i), Copy: fmt.Sprint(PressHoverCopy, i), Blocks: blocks,
		}
	}
	return out
}

// hoverHeading is the heading of a section of the hover popup, on line no: a mark
// and a title, filled and bright for the current section, with the severity of a
// diagnostic, and at the right end the icon that copies the section. A press on
// the rest of it makes the section the current one.
func hoverHeading(hp *lspui.HoverPopup, no int, h *lspui.HoverHead, icons bool) textline.Line {
	mark, title := view.Say("○ ", style.StyleDim), view.Say(Say(h.Title), style.StyleDim)
	icon := style.StyleDim
	if h.Section == hp.Focus() {
		mark, title, icon = view.Say("● ", style.StyleAccent), view.Loud(title.Text, ""), ""
	}
	spans := []style.Span{view.Button(mark, fmt.Sprint(PressHoverSection, h.Section)), title}
	if !h.Severity.IsZero() {
		spans = append(spans, view.Say("  ", ""), view.Say(Say(h.Severity), h.SevStyle))
	}
	copyIt, copied := copyWords(icons)
	copyIt, copied = strings.TrimSpace(copyIt), strings.TrimSpace(copied)
	w := max(ansi.StringWidth(copyIt), ansi.StringWidth(copied))
	if h.Section == hp.Copied() {
		copyIt, icon = copied, style.StyleDiffAddSign
	}
	line := textline.Plain(no, spans)
	line.Right = []style.Span{view.Button(view.Say(cells.Fit(copyIt, w), icon), fmt.Sprint(PressHoverCopy, h.Section))}
	return line
}
