package state

import (
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The history of yanks (internal/core/internal/feature/yanks) in the editor: Space r
// lists it in the palette, with the whole text of the selected row under the
// list.

const (
	yankRows = 10   // the most rows of the text under the list
	yankCols = 1000 // the most characters shown of a line
)

// yankList is what the palette has while it lists the history.
type yankList struct {
	list []yanks.Yank
	// the text under the list
	of    int // the row of list it is of; -1 for none
	lines [][]rune
	color [][]string
	top   int // the first line in view
	rows  int // how many are in view
}

// keepYank adds text, which is from at on in t, to the history. t is nil for a
// text that is not from a file.
func (a *State) keepYank(t *Tab, text string, at buffer.Pos) {
	path, line := "", 0
	if t.IsText() && t.Buf.Path != "" {
		path, line = t.Buf.Path, at.Row+1
	}
	a.yanks.Add(yanks.Yank{Text: text, Path: path, Line: line, At: time.Now()})
}

// yankPicker is Space r: pick a text of the history, to paste or copy it.
func (a *State) yankPicker() []Effect {
	list := a.yanks.All()
	if len(list) == 0 {
		a.status.Info(msg.T(dict.Dict.YankNone))
		return nil
	}
	items := make([]palette.Item, len(list))
	for i, y := range list {
		items[i] = a.yankItem(y)
	}
	effs := a.pal.Pick(msg.T(dict.Dict.YankTitle), items, nil)
	a.pal.PickAlsoWith("shift+enter", "ctrl+y")
	shown := yankList{list: list, of: -1, lines: nil, color: nil, top: 0, rows: 0}
	a.pal.yanks = &shown
	return effs
}

// yankItem is the row of y: its first line, how many more it has, where it is
// from and when it was yanked.
func (a *State) yankItem(y yanks.Yank) palette.Item {
	first, more := y.First()
	when := msg.Ago(y.At)
	detail, path, others := when, "", ""
	if y.Path != "" {
		path = cells.Visible(a.Rel(y.Path))
		detail = msg.Cat(filepath.Base(y.Path), ":", y.Line, "  ", when)
	}
	if more > 0 {
		lines := msg.T1(dict.Dict.YankMore, more)
		if more == 1 {
			lines = msg.T(dict.Dict.YankMoreOne)
		}
		others = a.say(lines)
		detail = msg.Cat(lines, "  ", detail)
	}
	about := view.About{
		Path: path, Line: y.Line, Kind: "", Grave: view.GraveNone, Lead: 0, In: others, Keys: false,
		Code: true, When: a.say(when),
	}
	return palette.Item{Label: msg.S(expandTabs(cutLine(first))), Detail: detail, About: &about}
}

// cutLine is s without what is after its first yankCols characters.
func cutLine(s string) string {
	n := 0
	for i := range s {
		if n == yankCols {
			return s[:i]
		}
		n++
	}
	return s
}

// pickYank does what key does with y. y becomes what "p" pastes too, and the
// history stays as it is.
func (a *State) pickYank(y yanks.Yank, key string) []Effect {
	if key == "ctrl+y" {
		a.copyOnly(y.Text)
		a.status.Info(msg.T(dict.Dict.EditingCopied))
		return nil
	}
	a.editKeys.Keep(y.Text)
	t := a.editTab()
	if t == nil {
		return nil
	}
	return a.edited(t, editkeys.Put(t.Buf, y.Text, key == "enter"))
}

// fitYanks makes the text under the list that of the selected row, and as high
// as the screen has room for.
func (a *State) fitYanks() {
	l := a.pal.yanks
	if l == nil {
		return
	}
	if of := a.pal.Selected(); of != l.of {
		l.of, l.top, l.lines, l.color = of, 0, nil, nil
		if of >= 0 {
			y := l.list[of]
			b := buffer.NewReadOnly(y.Path, y.Text)
			l.lines, l.color = b.Lines, syntax.Now(y.Path, b)
			if n := len(l.lines); n > 1 && len(l.lines[n-1]) == 0 { // after the last "\n"
				l.lines = l.lines[:n-1]
			}
		}
	}
	_, items, _ := a.pal.InView()
	const around = 8 // the rows of the palette besides the two, and those above it
	l.rows = Clamp(a.regions.Sizes().ScreenH-len(items)-around, 1, yankRows)
	l.scroll(0)
}

// scroll moves the text under the list by rows.
func (l *yankList) scroll(by int) {
	if l != nil {
		l.top = Clamp(l.top+by, 0, max(0, len(l.lines)-l.rows))
	}
}

// page scrolls the text under the list by a page, when key is one that does.
func (l *yankList) page(key string) bool {
	if l == nil {
		return false
	}
	switch key {
	case "pgdown":
		l.scroll(l.rows)
	case "pgup":
		l.scroll(-l.rows)
	default:
		return false
	}
	return true
}

// yankText is the text under the list.
func (a *State) yankText() view.Text {
	l := a.pal.yanks
	var lines []textline.Line
	for i := l.top; i < min(len(l.lines), l.top+l.rows); i++ {
		var color []string
		if i < len(l.color) {
			color = l.color[i]
		}
		spans := syntax.SpansOf(l.lines[i][:min(len(l.lines[i]), yankCols)], color)
		shown := make([]style.Span, len(spans))
		for j, s := range spans {
			s.Text = cells.Visible(expandTabs(s.Text))
			shown[j] = s
		}
		lines = append(lines, textline.Plain(i, shown))
	}
	return readText("", lines, l.top, l.rows, 0, len(l.lines))
}

// yankKeys is the keys that work in the list: those that scroll the text only
// when it is longer than its place.
func (a *State) yankKeys() []view.Hint {
	out := a.hintsIn(msg.T(dict.Dict.YankKeys))
	if l := a.pal.yanks; len(l.lines) > l.rows {
		out = append(out, a.hintsIn(msg.T(dict.Dict.YankKeysScroll))...)
	}
	return out
}
