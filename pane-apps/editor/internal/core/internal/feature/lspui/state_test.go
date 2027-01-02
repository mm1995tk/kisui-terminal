package lspui_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// typing is a buffer that holds text with the cursor at its end.
func typing(text string) *buffer.Buffer {
	b := buffer.New()
	b.Insert(text)
	return b
}

func item(label string) lspdata.CompletionItem {
	return lspdata.CompletionItem{
		Label:            label,
		Detail:           "",
		Kind:             0,
		InsertText:       "",
		FilterText:       "",
		SortText:         "",
		TextEdit:         nil,
		InsertTextFormat: 0,
	}
}

// closed is a state with nothing open.
func closed() *lspui.State {
	s := lspui.NewState()
	return &s
}

// completing is a state with the list of items open on the word before the
// cursor of b.
func completing(t *testing.T, b *buffer.Buffer, items ...lspdata.CompletionItem) *lspui.State {
	t.Helper()
	s := closed()
	s.TakeCompletion(lspui.CompletionReply{Buf: b, Start: lspui.WordStart(b), Items: items}, b, true)
	if !s.Completing(b) {
		t.Fatal("the list did not open")
	}
	return s
}

// notice is the message of the only outcome, a Notice, or nothing when there is none.
func notice(t *testing.T, outs []lspui.Outcome) msg.Msg {
	t.Helper()
	if len(outs) == 0 {
		return msg.S("")
	}
	n, ok := outs[0].(lspui.Notice)
	if !ok || len(outs) != 1 {
		t.Fatalf("outcomes = %#v", outs)
	}
	return n.Msg
}

func TestCompletionReplyIsDroppedWhenTheCursorLeft(t *testing.T) {
	b, other := typing("ab"), typing("ab")
	reply := lspui.CompletionReply{Buf: b, Start: buffer.Pos{Row: 0, Col: 0}, Items: []lspdata.CompletionItem{item("abc")}}
	for name, take := range map[string]func(s *lspui.State){
		"no file shown":      func(s *lspui.State) { s.TakeCompletion(reply, nil, true) },
		"another file shown": func(s *lspui.State) { s.TakeCompletion(reply, other, true) },
		"not typing":         func(s *lspui.State) { s.TakeCompletion(reply, b, false) },
		"another row": func(s *lspui.State) {
			moved := reply
			moved.Start.Row = 1
			s.TakeCompletion(moved, b, true)
		},
		"nothing matches": func(s *lspui.State) {
			none := reply
			none.Items = []lspdata.CompletionItem{item("xyz")}
			s.TakeCompletion(none, b, true)
		},
	} {
		s := lspui.NewState()
		take(&s)
		if s.CompletionOpen() {
			t.Errorf("%s: the list opened", name)
		}
	}
}

// labels is the candidates of the open list of s, nil when none is open.
func labels(s *lspui.State) []string {
	if s.Completion() == nil {
		return nil
	}
	var out []string
	for _, it := range s.Completion().Items() {
		out = append(out, it.Label)
	}
	return out
}

func TestCompletionFollowsTyping(t *testing.T) {
	b := typing("a")
	s := completing(t, b, item("abc"), item("axy"))
	b.Insert("b")
	if taken := s.CompletionTyped('b'); !taken || !slices.Equal(labels(s), []string{"abc"}) {
		t.Fatalf("after b: taken %v, %q", taken, labels(s))
	}
	b.Backspace()
	s.CompletionErased()
	if !slices.Equal(labels(s), []string{"abc", "axy"}) {
		t.Fatalf("after the erase: %q", labels(s))
	}
	b.Insert("z")
	if taken := s.CompletionTyped('z'); !taken || s.CompletionOpen() {
		t.Fatalf("nothing matches: taken %v, %q", taken, labels(s))
	}

	b = typing("x a")
	s = completing(t, b, item("abc"))
	b.Backspace()
	b.Backspace()
	if s.CompletionErased(); s.CompletionOpen() {
		t.Fatalf("erased past the start of the word: %q", labels(s))
	}
	s.CompletionErased() // no list: nothing to do

	b = typing("a")
	s = completing(t, b, item("abc"))
	b.Insert("(")
	if taken := s.CompletionTyped('('); taken || s.CompletionOpen() {
		t.Fatalf("a rune that ends the word: taken %v, %q", taken, labels(s))
	}
}

func TestAcceptCompletion(t *testing.T) {
	b := typing("x := fo")
	s := completing(t, b, item("foo"), item("fop"))
	s.CompletionKey("up", b) // around the end
	got, ok := s.AcceptCompletion()
	want := lspui.Insert{Start: buffer.Pos{Row: 0, Col: 5}, Text: "fop", Snippet: false}
	if !ok || got != want || s.CompletionOpen() {
		t.Fatalf("accepted %#v %v, list %q", got, ok, labels(s))
	}
	if in, ok := s.AcceptCompletion(); ok {
		t.Errorf("no list: %#v", in)
	}

	// The server says which text it replaces, in the syntax of a snippet.
	edit := lspdata.TextEdit{Range: lspdata.Range{
		Start: lspdata.Position{Line: 0, Character: 0},
		End:   lspdata.Position{Line: 0, Character: 7},
	}, NewText: "foo($1)"}
	it := item("foo")
	it.TextEdit, it.InsertTextFormat = &edit, 2
	got, ok = completing(t, b, it).AcceptCompletion()
	want = lspui.Insert{Start: buffer.Pos{Row: 0, Col: 0}, Text: "foo($1)", Snippet: true}
	if !ok || got != want {
		t.Errorf("accepted %#v %v", got, ok)
	}
}

func TestWordBegunAtTheSecondCharacter(t *testing.T) {
	for text, want := range map[string]bool{"a": false, "ab": true, "abc": false, "x.ab": true} {
		if got := lspui.WordBegun(typing(text), 'b'); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
	if lspui.WordBegun(typing("ab"), '.') {
		t.Error("a rune of no word began one")
	}
}

func TestSignatureReplies(t *testing.T) {
	b := typing("f(")
	help := lspdata.SignatureHelp{Label: "f()", ParamStart: 0, ParamEnd: 0}
	sh := closed().Sig()

	older, latest := sh.Ask(b, false), sh.Ask(b, false)
	sh.Take(lspui.SignatureReply{Asked: older, Help: &help}, b, true)
	sh.Take(lspui.SignatureReply{Asked: latest, Help: &help}, typing("f("), true)
	sh.Take(lspui.SignatureReply{Asked: latest, Help: &help}, b, false)
	if sh.Open() {
		t.Fatal("a stale reply opened the popup")
	}
	sh.Take(lspui.SignatureReply{Asked: latest, Help: &help}, b, true)
	if !sh.On(b) {
		t.Fatal("the reply did not open the popup")
	}
	b.Newline()
	if sh.On(b) {
		t.Error("the popup belongs to the row it was opened on")
	}

	// Only a person who asked is told that there is nothing.
	if k := notice(t, sh.Take(lspui.SignatureReply{Asked: sh.Ask(b, false), Help: nil}, b, true)); !k.IsZero() || sh.Open() {
		t.Errorf("typing: said %q, open %v", k, sh.Open())
	}
	asked := sh.Ask(b, true)
	if k := notice(t, sh.Take(lspui.SignatureReply{Asked: asked, Help: nil}, b, false)); !dicttest.Is(k, dict.Dict.SignatureNone) {
		t.Errorf("asked for: said %q", k)
	}
	asked = sh.Ask(b, true)
	sh.Close()
	sh.Take(lspui.SignatureReply{Asked: asked, Help: &help}, b, true)
	if sh.Open() {
		t.Error("a reply asked for before the popup was closed opened it")
	}
}

func TestSignatureParts(t *testing.T) {
	b := typing("f(a, b)")
	sh := closed().Sig()
	for _, c := range []struct {
		start, end int
		want       [3]string
	}{
		{start: 9, end: 17, want: [3]string{"f(a int, ", "b string", ")"}},
		{start: 0, end: 0, want: [3]string{"f(a int, b string)", "", ""}},
		{start: 9, end: 99, want: [3]string{"f(a int, b string)", "", ""}},
	} {
		help := lspdata.SignatureHelp{Label: "f(a int, b string)", ParamStart: c.start, ParamEnd: c.end}
		sh.Take(lspui.SignatureReply{Asked: sh.Ask(b, true), Help: &help}, b, true)
		before, param, after := sh.Parts()
		if got := [3]string{before, param, after}; got != c.want {
			t.Errorf("%d-%d: %q, want %q", c.start, c.end, got, c.want)
		}
	}
}

// The candidates in view follow the selection, and there are never more of them
// than there is room for.
func TestCompletionInView(t *testing.T) {
	items := make([]lspdata.CompletionItem, 30)
	for i := range items {
		items[i] = item("a" + string(rune('a'+i%26)))
	}
	const most = 10 // rows shown at once
	b := typing("a")
	s := completing(t, b, items...)
	for _, w := range []struct{ sel, room, top, rows int }{
		{sel: 0, room: 40, top: 0, rows: most},
		{sel: 29, room: 40, top: 30 - most, rows: most},
		{sel: 4, room: 3, top: 2, rows: 3},
	} {
		for s.Completion().Sel() != w.sel {
			s.CompletionKey("down", b)
		}
		if top, rows := s.Completion().InView(w.room); top != w.top || len(rows) != w.rows {
			t.Errorf("%d in %d rows: %d from %d, want %d from %d", w.sel, w.room, len(rows), top, w.rows, w.top)
		}
	}
}

// The popup is laid out once for a text and a room, not on every frame and mouse
// event: a long hover would make the editor slow.
func TestHoverIsLaidOutOnce(t *testing.T) {
	hp := closed().Hover()
	hp.Show("one", nil)
	first := hp.View(40, 10)
	if n := testing.AllocsPerRun(10, func() { hp.View(40, 10) }); n != 0 {
		t.Errorf("the same popup was laid out again: %v allocations", n)
	}
	if low := hp.View(40, 6); low.Height != 2 {
		t.Errorf("in a lower box: height %d", low.Height)
	}
	hp.Show("a text longer than the narrowest popup is wide", nil)
	if wide := hp.View(40, 10); wide.Width == first.Width {
		t.Errorf("a new text was not laid out again: width %d", wide.Width)
	}
	hp.ToggleZoom()
	if _, rows := hp.View(40, 10).InView(0); len(rows) != 6 {
		t.Errorf("the zoomed popup was not laid out again: %d rows, want all of its height", len(rows))
	}
}

// A new theme colors the code of an open popup again.
func TestHoverTakesTheColorsOfANewTheme(t *testing.T) {
	was := theme.Current()
	t.Cleanup(func() { theme.Activate(was) })
	hp := closed().Hover()
	hp.Show("```go\nfunc F(a int)\n```", nil)
	// the code under the heading: the name of a parameter has a color of its own in dark-plus only
	code := func(name string) []style.Span {
		th, ok := theme.Lookup(name)
		if !ok {
			t.Fatalf("no theme %s", name)
		}
		theme.Activate(th)
		_, rows := hp.View(40, 10).InView(0)
		return rows[1].Spans
	}
	if github, dark := code("github-dark"), code("dark-plus"); slices.Equal(github, dark) {
		t.Errorf("the colors stay: %+v", dark)
	}
}

// pointed is the hover that the pointer asks for when it rests on word, over the character at
// pos of b.
func pointed(t *testing.T, hp *lspui.HoverPopup, b *buffer.Buffer, pos buffer.Pos, word lspui.WordSpan) (d lspui.Dwell, asked lspui.MouseHover) {
	t.Helper()
	d, ok := hp.Rest(pos, word, true, false)
	if !ok || d.After != 500*time.Millisecond {
		t.Fatalf("rest: %#v %v", d, ok)
	}
	if d, ok := hp.Rest(pos, word, true, false); ok {
		t.Errorf("the same word again: %#v", d)
	}
	asked, ok = hp.Dwelt(d.Seq, b)
	if !ok || asked.Pos() != pos {
		t.Fatalf("dwelt: %+v %v", asked, ok)
	}
	return d, asked
}

// The pointer rests on a word, the wait is over, and the reply opens the popup
// there, with the diagnostics that cover it.
func TestHoverOfThePointer(t *testing.T) {
	b, s := typing("one two"), closed()
	hp, pos, word := s.Hover(), buffer.Pos{Row: 0, Col: 5}, lspui.NewWordSpan(0, 4, 7)
	d, asked := pointed(t, hp, b, pos, word)
	diag := lspdata.Diagnostic{
		Range:           lspdata.Range{Start: lspdata.Position{Line: 0, Character: 4}, End: lspdata.Position{Line: 0, Character: 7}},
		Severity:        1,
		Message:         "boom",
		Source:          "vet",
		Code:            []byte(`"x1"`),
		Data:            nil,
		CodeDescription: nil,
	}
	elsewhere := diag
	elsewhere.Range.End.Character, elsewhere.Range.Start.Character = 1, 0
	hp.Take(lspui.HoverReply{Text: "docs", Mouse: &asked, Cursor: lspui.AtCursor(nil)}, b, []lspdata.Diagnostic{elsewhere, diag})
	if ds := hp.Diagnostics(); !hp.ByPointer() || s.Anchor(b) != pos || len(ds) != 1 || ds[0].Label != "vet(x1)" {
		t.Fatalf("popup at %v with %+v", s.Anchor(b), ds)
	}
	if d, ok := hp.Rest(buffer.Pos{Row: 0, Col: 6}, word, true, false); ok || !hp.Open() {
		t.Errorf("the pointer moves on the word: %#v, open %v", d, hp.Open())
	}

	hp.PointerMoved()
	if _, ok := hp.Dwelt(d.Seq, b); ok {
		t.Error("a wait of before the pointer moved asked for a hover")
	}
	hp.Take(lspui.HoverReply{Text: "docs", Mouse: &asked, Cursor: lspui.AtCursor(nil)}, b, nil)
	if hp.Open() {
		t.Error("a reply for a place the pointer left opened the popup")
	}
}

func TestHoverAtTheCursorWithNothingToShow(t *testing.T) {
	hp := closed().Hover()
	b := typing("x")
	if k := notice(t, hp.Take(lspui.HoverReply{Text: " \n", Mouse: nil, Cursor: lspui.AtCursor(b)}, b, nil)); !dicttest.Is(k, dict.Dict.NoHover) || hp.Open() {
		t.Errorf("said %q, open %v", k, hp.Open())
	}
	if outs := hp.Take(lspui.HoverReply{Text: "docs", Mouse: nil, Cursor: lspui.AtCursor(nil)}, nil, nil); outs != nil || !hp.Open() || hp.ByPointer() {
		t.Errorf("docs: %#v, open %v", outs, hp.Open())
	}
}

func TestCopyHoverSection(t *testing.T) {
	hp := closed().Hover()
	hp.Show("docs", nil)
	first, _ := hp.Copy(0)
	again, ok := hp.Copy(0)
	if !ok || again.Text != "docs" || hp.Copied() != 0 {
		t.Fatalf("copy: %#v %v, icon %d", again, ok, hp.Copied())
	}
	hp.CopiedFaded(first)
	if hp.Copied() != 0 {
		t.Error("the timer of the first copy took the icon of the second away")
	}
	hp.CopiedFaded(again)
	if hp.Copied() != -1 {
		t.Error("the icon did not go back")
	}
	if c, ok := hp.Copy(9); ok {
		t.Errorf("no such section: %#v", c)
	}
}

// A popup the pointer opened stays inside a file that shrank since.
func TestAnchorStaysInTheFile(t *testing.T) {
	b, s := typing(strings.Repeat("\n", 7)+"0123456789\nend"), closed()
	if got := s.Anchor(b); got != b.Cur {
		t.Errorf("anchor = %+v, want the cursor", got)
	}
	at := buffer.Pos{Row: 7, Col: 9}
	_, asked := pointed(t, s.Hover(), b, at, lspui.NewWordSpan(7, 0, 10))
	s.Hover().Take(lspui.HoverReply{Text: "docs", Mouse: &asked, Cursor: lspui.AtCursor(nil)}, b, nil)
	if got := s.Anchor(b); got != at {
		t.Errorf("anchor = %+v, want %+v", got, at)
	}
	b.SelectAll()
	b.Insert("ab\nc")
	b.SetCursor(0, 0, false)
	if got := s.Anchor(b); got != (buffer.Pos{Row: 1, Col: 1}) {
		t.Errorf("anchor = %+v", got)
	}
}

func TestHoverAskedAtAPlaceTheCursorLeft(t *testing.T) {
	for _, c := range []struct {
		name  string
		leave func(b *buffer.Buffer) *buffer.Buffer // what is shown when the reply comes
		open  bool
	}{
		{name: "the cursor stayed", leave: func(b *buffer.Buffer) *buffer.Buffer { return b }, open: true},
		{name: "the cursor moved", leave: func(b *buffer.Buffer) *buffer.Buffer { b.SetCursor(0, 0, false); return b }, open: false},
		{name: "the text changed", leave: func(b *buffer.Buffer) *buffer.Buffer { b.Version++; return b }, open: false},
		{name: "another file is shown", leave: func(*buffer.Buffer) *buffer.Buffer { return typing("foo bar") }, open: false},
		{name: "no file is shown", leave: func(*buffer.Buffer) *buffer.Buffer { return nil }, open: false},
	} {
		t.Run(c.name, func(t *testing.T) {
			hp, b := closed().Hover(), typing("foo bar")
			asked := lspui.AtCursor(b)
			if outs := hp.Take(lspui.HoverReply{Text: "docs", Mouse: nil, Cursor: asked}, c.leave(b), nil); outs != nil || hp.Open() != c.open {
				t.Errorf("said %#v, open %v, want open %v", outs, hp.Open(), c.open)
			}
		})
	}
}

func TestKeysOfTheCompletionList(t *testing.T) {
	for _, c := range []struct {
		keys    []string
		handled bool // the last of keys
		open    bool // the list after them
		want    string
	}{
		{keys: []string{"down"}, handled: true, open: true, want: ""},
		{keys: []string{"tab"}, handled: true, open: false, want: "aa"},
		{keys: []string{"ctrl+j", "enter"}, handled: true, open: false, want: "ab"},
		{keys: []string{"down", "down", "enter"}, handled: true, open: false, want: "aa"},
		{keys: []string{"up", "enter"}, handled: true, open: false, want: "ab"},
		{keys: []string{"down", "ctrl+k", "enter"}, handled: true, open: false, want: "aa"},
		{keys: []string{"shift+tab", "enter"}, handled: true, open: false, want: "ab"},
		{keys: []string{"esc"}, handled: false, open: false, want: ""},
		{keys: []string{"left"}, handled: false, open: true, want: ""},
	} {
		b := typing("a")
		s := completing(t, b, item("aa"), item("ab"))
		var outs []lspui.Outcome
		var handled bool
		for _, k := range c.keys {
			outs, handled = s.CompletionKey(k, b)
		}
		got := ""
		if len(outs) == 1 {
			got = outs[0].(lspui.Insert).Text
		}
		if handled != c.handled || s.CompletionOpen() != c.open || got != c.want {
			t.Errorf("%v: handled %v, open %v, inserts %q", c.keys, handled, s.CompletionOpen(), got)
		}
	}
}

// A list that was asked for in another file, or whose word the cursor has left, takes
// no key and no press, and inserts nothing in what is shown.
func TestCompletionListOfAnotherPlace(t *testing.T) {
	for what, shown := range map[string]func(b *buffer.Buffer) *buffer.Buffer{
		"another file": func(*buffer.Buffer) *buffer.Buffer { return typing("a") },
		"no file":      func(*buffer.Buffer) *buffer.Buffer { return nil },
		"another line": func(b *buffer.Buffer) *buffer.Buffer { b.Insert("\n"); return b },
	} {
		b := typing("a")
		s := completing(t, b, item("aa"), item("ab"))
		now := shown(b)
		if ins, ok := s.PickCompletion(1, now); ok || !s.CompletionOpen() {
			t.Errorf("%s: a press gives %#v, open %v", what, ins, s.CompletionOpen())
		}
		if outs, handled := s.CompletionKey("enter", now); outs != nil || handled || s.CompletionOpen() {
			t.Errorf("%s: Enter gives %#v, handled %v, open %v", what, outs, handled, s.CompletionOpen())
		}
	}
	if outs, handled := closed().CompletionKey("enter", typing("a")); outs != nil || handled {
		t.Errorf("no list: %#v, handled %v", outs, handled)
	}
}

func TestPickCompletion(t *testing.T) {
	b := typing("a")
	s := completing(t, b, item("aa"), item("ab"))
	for _, i := range []int{-1, 2} {
		if ins, ok := s.PickCompletion(i, b); ok || !s.CompletionOpen() {
			t.Errorf("no candidate %d: %#v, open %v", i, ins, s.CompletionOpen())
		}
	}
	if ins, ok := s.PickCompletion(1, b); !ok || ins.Text != "ab" || s.CompletionOpen() {
		t.Errorf("the second: %#v, open %v", ins, s.CompletionOpen())
	}
}

func TestKeysOfTheHover(t *testing.T) {
	const text = "```go\nfunc f()\n```\n\n---\n\ndocs"
	for _, c := range []struct {
		key           string
		handled, open bool
		scroll, focus int
		zoomed        bool
		outs          int
	}{
		{key: "ctrl+d", handled: true, open: true, scroll: 7, focus: 0, zoomed: false, outs: 0},
		{key: "pgup", handled: true, open: true, scroll: 0, focus: 0, zoomed: false, outs: 0},
		{key: "tab", handled: true, open: true, scroll: 2, focus: 1, zoomed: false, outs: 0},
		{key: "z", handled: true, open: true, scroll: 2, focus: 0, zoomed: true, outs: 0},
		{key: "y", handled: true, open: true, scroll: 2, focus: 0, zoomed: false, outs: 1},
		{key: "esc", handled: true, open: false, scroll: 2, focus: 0, zoomed: false, outs: 0},
		{key: "j", handled: false, open: false, scroll: 2, focus: 0, zoomed: false, outs: 0},
	} {
		hp := closed().Hover()
		hp.Show(text, nil)
		hp.ScrollBy(2)
		outs, handled := hp.Key(c.key)
		if handled != c.handled || hp.Open() != c.open || len(outs) != c.outs {
			t.Errorf("%s: handled %v, open %v, %#v", c.key, handled, hp.Open(), outs)
		}
		if hp.Scroll() != c.scroll || hp.Focus() != c.focus || hp.Zoomed() != c.zoomed {
			t.Errorf("%s: scrolled to %d, section %d, zoomed %v", c.key, hp.Scroll(), hp.Focus(), hp.Zoomed())
		}
	}
	hp := closed().Hover()
	if outs, handled := hp.Key("esc"); outs != nil || handled {
		t.Errorf("closed: %#v, handled %v", outs, handled)
	}
}
