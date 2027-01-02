package shape

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Cmdline is the command line.
func Cmdline(c *cmdline.State) (p view.Popup, ok bool) {
	if !c.IsOpen() {
		return p, false
	}
	return view.Popup{
		Name: view.PopupCmdline, At: view.AtPlace{Place: view.PlaceFoot}, Title: "", More: "",
		Fields: []view.Field{Field(c.Input(), Say(c.Prefix()))}, Body: nil, Hint: "", Keys: nil, From: NoHint, Sections: nil,
	}, true
}

// Confirm is the question asked on the status line. Its list is the keys
// that answer it and what they do.
func Confirm[Do any](question *ask.Question[Do]) (p view.Popup, ok bool) {
	if question == nil {
		return p, false
	}
	does := []msg.Msg{question.Yes, question.No}
	items := make([]view.Item, len(does))
	for i, key := range ask.Keys() {
		items[i] = view.Item{Key: key, Mark: "", Label: []style.Span{view.Say(Say(does[i]), "")}, Detail: nil, Kind: "", Group: false, Toggle: view.ToggleNone, About: nil}
	}
	return view.Popup{
		Name: view.PopupConfirm, At: view.AtPlace{Place: view.PlaceFoot}, Title: Say(question.Prompt), More: "", Fields: nil,
		Body: []view.View{view.List{Items: items, Active: -1, Top: 0, Total: len(items), Flow: view.FlowLine, Empty: ""}}, Hint: "", Keys: nil, From: NoHint, Sections: nil,
	}, true
}

// Keys is the list of keys that open gives: the guide of the Space tree, or
// the keys of the place that has them.
func Keys(name view.PopupName, title msg.Msg, items []KeyItem, open bool) (p view.Popup, ok bool) {
	if !open || len(items) == 0 {
		return p, false
	}
	from := NoHint
	if name == view.PopupMenu { // " Space w  Window"
		from.Key, from.Name, _ = strings.Cut(strings.TrimSpace(Say(title)), "  ")
	}
	return view.Popup{
		Name: name, At: view.AtPlace{Place: view.PlaceCorner}, Title: Say(title), More: "", Fields: nil,
		Body: []view.View{KeyList(items, view.FlowGrid)}, Hint: "", Keys: nil, From: from, Sections: nil,
	}, true
}

// Palette is the palette. A question it asks has no list.
func Palette(pal *palette.State, list *yanks.List) (p view.Popup, ok bool) {
	if !pal.Open() {
		return p, false
	}
	var body []view.View
	var hints []view.Hint
	if pal.Prompt().IsZero() {
		top, rows, total := pal.InView()
		items := make([]view.Item, len(rows))
		for i, r := range rows {
			items[i] = paletteItem(r, top+i == pal.Sel())
		}
		body = []view.View{view.List{Items: items, Active: pal.Sel() - top, Top: top, Total: total, Flow: view.FlowRows, Empty: Say(msg.T(dict.Dict.PaletteNoMatch))}}
		if list != nil {
			body, hints = append(body, yankText(list)), yankKeys(list)
		}
	}
	return view.Popup{
		Name: view.PopupPalette, At: view.AtPlace{Place: view.PlaceTop}, Title: "", More: "",
		Fields: []view.Field{Field(pal.Input(), pal.Label())}, Body: body, Hint: HintLine(hints, KeyThenName, "   "), Keys: hints, From: NoHint, Sections: nil,
	}, true
}

func paletteItem(r palette.Item, selected bool) view.Item {
	label := r.Label.String()
	hit := map[int]bool{}
	for _, m := range r.Matched(label) {
		hit[m] = true
	}
	var spans []style.Span
	rs := []rune(cells.Visible(label)) // one rune for each one of label
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && hit[j] == hit[i] {
			j++
		}
		if hit[i] {
			spans = append(spans, view.Loud(string(rs[i:j]), style.StylePaletteHi))
		} else {
			spans = append(spans, view.Say(string(rs[i:j]), ""))
		}
		i = j
	}
	var detail []style.Span
	if d := Say(r.Detail); d != "" && d != "." {
		detail = []style.Span{view.Say(d, BesideStyle(selected))}
	}
	return view.Item{Key: "", Mark: "", Label: spans, Detail: detail, Kind: "", Group: false, Toggle: view.ToggleNone, About: r.About}
}

// Context is the text to paste to an agent.
func Context(c *agent.Context, rows int) (p view.Popup, ok bool) {
	if c == nil {
		return p, false
	}
	all := c.Lines()
	end := min(len(all), c.Scroll+rows)
	var lines []textline.Line
	for i, l := range all[c.Scroll:end] {
		lines = append(lines, textline.Plain(c.Scroll+i, []style.Span{view.Say(cells.Visible(ExpandTabs(l)), "")}))
	}
	return view.Popup{
		Name: view.PopupContext, At: view.AtPlace{Place: view.PlaceTop}, Title: Say(msg.T(dict.Dict.AgentContextTitle)), More: "", Fields: nil,
		Body: []view.View{ReadText("", lines, c.Scroll, rows, 0, len(all))}, Hint: "", Keys: HintsIn(msg.T(dict.Dict.AgentContextKeys)), From: NoHint, Sections: nil,
	}, true
}

// Proposal is the change an agent asks to make, as a diff in one text, rows of which
// are in view.
func Proposal(proposals *proposal.State, root string, rows int) (p view.Popup, ok bool) {
	pr := proposals.First()
	if pr == nil {
		return p, false
	}
	var lines []textline.Line
	for _, l := range pr.Lines[pr.Scroll:min(len(pr.Lines), pr.Scroll+rows)] {
		span := view.Say(ExpandTabs(Say(l.Text)), "")
		var marks []style.Mark
		switch l.Kind {
		case '+':
			marks = []style.Mark{{Kind: style.MarkAdded, Style: style.StyleDiffAddSign}}
		case '-':
			marks = []style.Mark{{Kind: style.MarkDeleted, Style: style.StyleDiffDelSign}}
		case '@':
			span.Style = style.StyleLineNo
		}
		line := textline.Plain(l.No, []style.Span{span})
		line.Marks = marks
		lines = append(lines, line)
	}
	text := ReadText(pr.Path, lines, pr.Scroll, rows, 0, len(pr.Lines))
	text.Side = view.SideUnified
	waiting := ""
	if n := proposals.Len(); n > 1 {
		waiting = Say(msg.T1(dict.Dict.ProposalWaiting, n-1))
	}
	return view.Popup{
		Name: view.PopupProposal, At: view.AtPlace{Place: view.PlaceTop}, Title: Say(msg.T1(dict.Dict.ProposalTitle, paths.RelTo(root, pr.Path))), More: waiting, Fields: nil,
		Body: []view.View{text}, Hint: "", Keys: HintsIn(msg.T(dict.Dict.ProposalKeys)), From: NoHint, Sections: nil,
	}, true
}

// Trust is the question whether to trust the folder: what it means, and the
// answers.
func Trust(t *trust.State, root string) (p view.Popup, ok bool) {
	if t.Ask() == nil {
		return p, false
	}
	q := t.Question(root)
	lines := make([]textline.Line, len(q.Lines))
	for i, l := range q.Lines {
		st := style.Style("")
		if l.Note {
			st = style.StyleLineNo
		}
		lines[i] = textline.Plain(i, []style.Span{view.Say(Say(l.Text), st)})
	}
	answers := make([]view.Item, len(q.Choices))
	for i, c := range q.Choices {
		answers[i] = view.Item{Key: "", Mark: "", Label: []style.Span{view.Say(Say(c), "")}, Detail: nil, Kind: "", Group: false, Toggle: view.ToggleNone, About: nil}
	}
	keys := HintsIn(msg.T(dict.Dict.TrustHint))
	return view.Popup{
		Name: view.PopupTrust, At: view.AtPlace{Place: view.PlaceTop}, Title: Say(msg.T(dict.Dict.TrustTitle)), More: "", Fields: nil,
		Body: []view.View{
			ReadText("", lines, 0, len(lines), 0, len(lines)),
			view.List{Items: answers, Active: q.Sel, Top: 0, Total: len(answers), Flow: view.FlowRows, Empty: ""},
		},
		Hint: HintLine(keys, KeyThenName, "   "), Keys: keys, From: NoHint, Sections: nil,
	}, true
}

// yankText is the text under the list.
func yankText(l *yanks.List) view.Text {
	text, colors, top, rows := l.Text()
	var lines []textline.Line
	for i := top; i < min(len(text), top+rows); i++ {
		var color []string
		if i < len(colors) {
			color = colors[i]
		}
		spans := syntax.SpansOf(text[i][:min(len(text[i]), yanks.MostCols)], color)
		shown := make([]style.Span, len(spans))
		for j, s := range spans {
			s.Text = cells.Visible(ExpandTabs(s.Text))
			shown[j] = s
		}
		lines = append(lines, textline.Plain(i, shown))
	}
	return ReadText("", lines, top, rows, 0, len(text))
}

// yankKeys is the keys that work in the list: those that scroll the text only
// when it is longer than its place.
func yankKeys(l *yanks.List) []view.Hint {
	out := HintsIn(msg.T(dict.Dict.YankKeys))
	if l.Overflows() {
		out = append(out, HintsIn(msg.T(dict.Dict.YankKeysScroll))...)
	}
	return out
}
