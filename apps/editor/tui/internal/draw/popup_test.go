package draw

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
)

func span(text, link string) core.Span {
	return core.Span{Text: text, Style: "", Bg: "", Bold: false, Italic: false, Underline: false, Strike: false, Link: link}
}

// reading is a text that is only read, w cells wide, with lines in view from top of
// total on.
func reading(w, top, total int, lines ...core.PaneLine) core.Text {
	return core.Text{
		ID: "", Head: core.NoBar(), View: core.Viewport{Top: top, Rows: len(lines), Cols: w, Left: 0, Total: total}, From: top, Lines: lines,
		Edit: nil, Side: core.SideNone, Dim: false, Images: nil, Bar: nil,
		Start: nil,
	}
}

func entry(key, label, detail string) core.ListItem {
	var beside []core.Span
	if detail != "" {
		beside = []core.Span{span(detail, "")}
	}
	return core.ListItem{Key: key, Mark: "", Label: []core.Span{span(label, "")}, Detail: beside, Kind: "", Group: false, Toggle: core.ToggleNone, About: nil}
}

func listOf(active int, items ...core.ListItem) core.List {
	return core.List{Items: items, Active: active, Top: 0, Total: len(items), Flow: "", Empty: "none"}
}

func popupOf(name core.PopupName, title, hint string, body ...core.View) core.Popup {
	return core.Popup{Name: name, At: core.AtPlace{Place: core.PlaceTop}, Title: title, More: "", Fields: nil, Body: body, Hint: hint, Keys: nil, From: core.KeyHint{Key: "", Name: ""}, Sections: nil}
}

var room = Room{
	W: 80, H: 24, Area: Area{X: 20, Y: 1, W: 60, H: 20}, Search: core.SearchGeom{X: 0, Y: 0, Pw: 0, Inner: 0, Lw: 0, Rw: 0, Bl: 0, Br: 0, BodyH: 0}, Img: nil,
}

// plain is rows without their colors.
func plain(rows []string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = ansi.Strip(r)
	}
	return out
}

// square checks that every row of box is as wide as the first one.
func square(t *testing.T, what string, box []string) {
	t.Helper()
	for i, r := range box {
		if ansi.StringWidth(r) != ansi.StringWidth(box[0]) {
			t.Errorf("%s: row %d is %d wide, want %d:\n%s", what, i, ansi.StringWidth(r), ansi.StringWidth(box[0]), strings.Join(plain(box), "\n"))
			return
		}
	}
}

// Whatever its text is, also when a wide character does not fit at the edge, the
// rows of a popup are of one width: a border at the right end stays straight.
func TestPopupsAreSquare(t *testing.T) {
	long := strings.Repeat("とても長い", 30)
	names := []core.PopupName{
		core.PopupPoint, core.PopupCompletion, core.PopupHover, core.PopupSignature, core.PopupCard, core.PopupComposer, core.PopupMenu,
		core.PopupPalette, core.PopupContext, core.PopupProposal, core.PopupKeys, core.PopupTrust,
	}
	for _, name := range names {
		for _, w := range []int{31, 32, 80, 120} {
			for _, words := range []string{"x", long, "a" + long} {
				r := room
				r.W, r.Area.W = w, w-20
				rule := coretest.PlainLine(1, nil)
				rule.Rule = true
				lines := []core.PaneLine{coretest.PlainLine(0, []core.Span{span(words, "")}), rule}
				if name != core.PopupHover {
					lines = lines[:1]
				}
				text := reading(20, 0, 9, lines...)
				picks := []core.View{listOf(0, entry("", words, words), entry("", "y", ""))}
				keys := []core.View{listOf(-1, entry("Ctrl+x", words, ""), entry("y", "y", ""))}
				body, ok := map[core.PopupName][]core.View{
					core.PopupCompletion: picks,
					core.PopupPalette:    picks,
					core.PopupMenu:       keys,
					core.PopupKeys:       keys,
					core.PopupTrust:      {text, listOf(1, entry("", words, ""), entry("", "y", ""))},
				}[name]
				if !ok {
					body = []core.View{text}
				}
				p := popupOf(name, words, words, body...)
				if name == core.PopupComposer || name == core.PopupPalette {
					p.Fields = []core.Field{inputField("", words, "")}
					p.Fields[0].Cols = 20
				}
				box := Popup(p, r)
				if len(box) == 0 {
					t.Errorf("%s in %d cells: nothing is drawn", name, w)
					continue
				}
				square(t, string(name), box)
			}
		}
	}
}

func TestSignatureIsCutToTheRoom(t *testing.T) {
	p := popupOf(core.PopupSignature, "", "", reading(0, 0, 1, coretest.PlainLine(0, []core.Span{span("f(a int, b string)", "")})))
	if got := plain(Popup(p, room)); len(got) != 1 || got[0] != " f(a int, b string) " {
		t.Errorf("with room = %q", got)
	}
	r := room
	r.W = 30 // 10 cells right of the edge of the text
	if got := plain(Popup(p, r)); got[0] != " f(a int,…" {
		t.Errorf("without = %q", got)
	}
}

func TestPopupAboveACell(t *testing.T) {
	a := Area{X: 10, Y: 2, W: 0, H: 20}
	box := []string{"abc"}
	if x, y := AbovePos(a, 80, 30, 8, box); x != 30 || y != 7 {
		t.Errorf("above the cell: %d,%d", x, y)
	}
	if _, y := AbovePos(a, 80, 30, 2, box); y != 3 {
		t.Errorf("in the top row it goes below: y=%d", y)
	}
	if x, _ := AbovePos(a, 80, 79, 8, box); x != 77 {
		t.Errorf("at the right edge: x=%d", x)
	}
}

// A palette stands where its panel is centered, also when the question before its
// input is longer than the panel (and is cut at the edge of the screen).
func TestPaletteStaysWithALongQuestion(t *testing.T) {
	places := map[int]bool{}
	for _, question := range []string{"name: ", strings.Repeat("path/", 20)} {
		p := popupOf(core.PopupPalette, "", "")
		p.Fields = []core.Field{{Label: question, Text: "", Cursor: 0, Placeholder: "", Focused: true, Rows: 1, Cols: 0, Shown: nil}}
		x, _ := room.Place(core.PlaceTop, p.Name, Popup(p, room))
		places[x] = true
	}
	if len(places) != 1 || places[0] {
		t.Errorf("the left edges = %v, want one inside the screen", places)
	}
}

// What scrolls a line to the left is its first match, not those that touch it.
func TestLeftOfIsOfTheFirstMatch(t *testing.T) {
	match := func(s string) core.Span {
		m := span(s, "")
		m.Bg = core.StyleMatch
		return m
	}
	spans := []core.Span{span("0123456789", ""), match("--"), span("", ""), match("--"), span("", ""), match("--")}
	if got := leftOf(spans, 13); got != 0 {
		t.Errorf("with the first match in view: %d", got)
	}
	if got := leftOf(spans, 12); got != 6 {
		t.Errorf("without: %d", got)
	}
}

// The kind of a candidate is at the right end, whatever the length of its name.
func TestCompletionKinds(t *testing.T) {
	short, long := entry("", "a", ""), entry("", strings.Repeat("b", 90), "")
	short.Kind, long.Kind = "func", "var"
	box := plain(Popup(popupOf(core.PopupCompletion, "", "", listOf(0, short, long)), room))
	if len(box) != 2 || !strings.HasSuffix(box[0], " func    ") || !strings.HasSuffix(box[1], "… var     ") || ansi.StringWidth(box[0]) != 60 {
		t.Errorf("box = %q", box)
	}
}

// When a question does not fit, the lines that explain it go before its answers.
func TestTrustKeepsItsAnswers(t *testing.T) {
	var lines []core.PaneLine
	for i := range 8 {
		lines = append(lines, coretest.PlainLine(i, []core.Span{span("why", "")}))
	}
	p := popupOf(core.PopupTrust, "title", "keys", reading(0, 0, 8, lines...), listOf(0, entry("", "yes", ""), entry("", "no", "")))
	for h, whys := range map[int]int{24: 8, 10: 3, 5: 0} {
		r := room
		r.H = h
		all := strings.Join(plain(Popup(p, r)), "\n")
		if got := strings.Count(all, "why"); got != whys || !strings.Contains(all, "yes") || !strings.Contains(all, "no") {
			t.Errorf("%d rows: %d lines of the explanation, want %d:\n%s", h, got, whys, all)
		}
	}
}

// Keys side by side are never cut, and a switch is cut rather than left out.
func TestKeyRow(t *testing.T) {
	keys := listOf(-1, entry("Enter", "open", ""), entry("Tab", "next", ""))
	if got := ansi.Strip(keyRow(keys, 30)); got != " Enter open  Tab next         " {
		t.Errorf("with room = %q", got)
	}
	if got := ansi.Strip(keyRow(keys, 20)); got != " Enter open         " {
		t.Errorf("without = %q", got)
	}
	on, off := entry("Alt+c", "case", ""), entry("Alt+w", "word", "")
	on.Toggle, off.Toggle = core.ToggleOn, core.ToggleOff
	switches := listOf(-1, on, off)
	if got := ansi.Strip(keyRow(switches, 20)); got != " Alt+c case  Alt+w w" {
		t.Errorf("switches = %q", got)
	}
}

// hoverBox is a popup with a heading, a line with a link, a rule and a line, two rows
// down in a text of ten.
func hoverBox() Box {
	head := coretest.PlainLine(2, []core.Span{span("● ", core.ActionPrefix+"section"), span("Title", "")})
	head.Right = []core.Span{span("copy", core.ActionPrefix+"copy")}
	rule := coretest.PlainLine(4, nil)
	rule.Rule = true
	lines := []core.PaneLine{
		head, coretest.PlainLine(3, []core.Span{span("see ", ""), span("日本", "https://example.com")}), rule, coretest.PlainLine(5, []core.Span{span("end", "")}),
	}
	p := popupOf(core.PopupHover, "", "next: tab", reading(20, 2, 10, lines...))
	return Box{Rows: Popup(p, room), X: 30, Y: 5, Of: p}
}

// What a press hits is what is drawn at the cell.
func TestBoxFindsWhatIsDrawn(t *testing.T) {
	b := hoverBox()
	square(t, "hover", b.Rows)
	rows := plain(b.Rows)
	for y, r := range rows {
		x := 0
		for _, ch := range r {
			w := ansi.StringWidth(string(ch))
			action, link := "", ""
			switch {
			case y == 1 && x >= 2+20-4 && x < 2+20: // the last cells of the text
				action = "copy"
			case y == 1:
				action = "section"
			case ch == '日' || ch == '本':
				link = "https://example.com"
			}
			if got := b.Action(b.X+x, b.Y+y); got != action {
				t.Errorf("action at %d,%d (%c) = %q, want %q", x, y, ch, got, action)
			}
			if got := b.Link(b.X+x, b.Y+y); got != link {
				t.Errorf("link at %d,%d (%c) = %q, want %q", x, y, ch, got, link)
			}
			if !b.Has(b.X+x, b.Y+y) {
				t.Errorf("%d,%d is not on the box", x, y)
			}
			x += w
		}
		if b.Has(b.X+x, b.Y+y) || b.Has(b.X-1, b.Y+y) || b.Action(b.X+x, b.Y+y) != "" {
			t.Errorf("row %d: a cell beside the box is on it", y)
		}
	}
	if b.Has(b.X, b.Y-1) || b.Has(b.X, b.Y+len(rows)) {
		t.Error("a cell above or below the box is on it")
	}
}

func TestTextPosStaysInTheText(t *testing.T) {
	b := hoverBox()
	for _, c := range []struct{ x, y, row, col int }{
		{x: b.X + 2, y: b.Y + 1, row: 2, col: 0},
		{x: b.X + 5, y: b.Y + 4, row: 5, col: 3},
		{x: 0, y: 0, row: 2, col: 0},
		{x: 99, y: 99, row: 5, col: 19},
	} {
		if row, col := b.TextPos(c.x, c.y); row != c.row || col != c.col {
			t.Errorf("%d,%d is %d,%d, want %d,%d", c.x, c.y, row, col, c.row, c.col)
		}
	}
}

// What is marked is the whole characters of the text: not a heading, a rule, or the
// blank cells after a line.
func TestMark(t *testing.T) {
	b := hoverBox()
	all := b.Mark(func(int) (int, int) { return 0, 20 })
	var marked []int
	for i := range b.Rows {
		if all.Rows[i] != b.Rows[i] {
			marked = append(marked, i)
		}
	}
	if !slices.Equal(marked, []int{2, 4}) {
		t.Errorf("marked rows %v", marked)
	}
	half := b.Mark(func(row int) (int, int) {
		if row == 3 {
			return 5, 6 // the right half of 日
		}
		return 0, 0
	})
	if want := Reversed(b.Rows[2], 2+4, 2+6); half.Rows[2] != want {
		t.Errorf("half of a wide character: %q, want %q", half.Rows[2], want)
	}
	if !slices.Equal(plain(all.Rows), plain(b.Rows)) {
		t.Error("marking changed the text")
	}
}
