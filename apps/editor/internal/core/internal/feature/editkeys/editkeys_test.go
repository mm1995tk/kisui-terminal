package editkeys

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// editing is a State with the default keys and the text it edits, on a screen
// 20 rows high.
type editing struct {
	State
	b        *buffer.Buffer
	releases bool
}

func edit(text string) *editing {
	b := buffer.New()
	b.Insert(text)
	b.SetCursor(0, 0, false)
	e := editing{
		keymap: keymap{normal: nil, sel: nil, insert: nil}, mode: Normal, pending: "", count: 0,
		register: "", search: nil, searchBackward: false,
		picked: picked{from: buffer.Pos{Row: 0, Col: 0}, to: buffer.Pos{Row: 0, Col: 0}}, lit: lit{doc: nil, ver: 0},
		dot:  dotRepeat{last: nil, rec: nil, play: nil},
		hold: hold{buf: nil, dir: 0, ext: false, code: 0, keep: false, seq: 0},
		b:    b, releases: false,
	}
	e.Bind(settings.Keys{Normal: nil, Select: nil, Insert: nil}, func(string) bool { return false })
	return &e
}

func (e *editing) shown() Shown {
	return Shown{
		Buf: e.b, Rows: 20, Page: 18, Releases: e.releases,
		LineAt: func(row int) int { return e.b.ScrollRow + row },
	}
}

// key is the key that Key.String calls name.
func key(name string) keys.Key {
	var held keys.Mod
	for {
		mod, rest, ok := strings.Cut(name, "+")
		m, known := map[string]keys.Mod{"ctrl": keys.ModCtrl, "alt": keys.ModAlt, "shift": keys.ModShift, "super": keys.ModSuper}[mod]
		if !ok || !known {
			break
		}
		held |= m
		name = rest
	}
	code, named := map[string]rune{
		"esc": keys.KeyEscape, "space": keys.KeySpace, "tab": keys.KeyTab, "backspace": keys.KeyBackspace,
		"left": keys.KeyLeft, "right": keys.KeyRight, "up": keys.KeyUp, "down": keys.KeyDown, "delete": keys.KeyDelete,
		"enter": keys.KeyEnter, "pgdown": keys.KeyPgDown, "f2": keys.KeyF2, "f12": keys.KeyF12,
	}[name]
	text := ""
	if !named {
		code, _ = utf8.DecodeRuneInString(name)
		if held == 0 {
			text = name
		}
	}
	return keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: text, Mod: held, Repeat: false}
}

// press presses the keys and does what editor does of the outcomes that have an
// answer; the others of the last key are what it gives back.
func (e *editing) press(names ...string) []Outcome {
	var left []Outcome
	for _, n := range names {
		left = e.settle(e.Key(key(n), e.shown()))
	}
	return left
}

func (e *editing) settle(outs []Outcome) []Outcome {
	var left []Outcome
	for len(outs) > 0 {
		o := outs[0]
		outs = outs[1:]
		switch o := o.(type) {
		case Record:
			e.Record(o)
		case PlayOn:
			outs = append(e.PlayOn(e.shown()), outs...)
		case Copied:
			e.register = o.Text
			left = append(left, o)
		case Follow, Notice, Counted, Leap, Yanked, Do, Leaf, Ex, SpaceKey, Prompt, Typed, Erased, EndCompletion, HalfPage, ScrollLine, NextLine:
			left = append(left, o)
		}
	}
	return left
}

func same(t *testing.T, what string, got []Outcome, want ...Outcome) {
	t.Helper()
	if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(asText(got), asText(want)) {
		t.Errorf("%s: outcomes = %#v, want %#v", what, got, want)
	}
}

// asText is outs with the text of what is said in place of it, which can be compared.
func asText(outs []Outcome) []any {
	var out []any
	for _, o := range outs {
		if n, ok := o.(Notice); ok {
			out = append(out, fmt.Sprintf("%+v", n))
			continue
		}
		if n, ok := o.(Counted); ok {
			out = append(out, fmt.Sprintf("counted: %+v", n))
			continue
		}
		out = append(out, o)
	}
	return out
}

var follow = Follow{Cursor: true}

// said1 is the one Notice of m.
func said1(m msg.Msg) Outcome { return said(m)[0] }

func TestKeysAskForWhatIsNotInTheBuffer(t *testing.T) {
	for _, c := range []struct {
		keys string // the ones pressed before the last only begin it
		want []Outcome
	}{
		{keys: "K", want: do(Hover)},
		{keys: "g d", want: do(Definition)},
		{keys: "g r", want: do(References)},
		{keys: "g a", want: do(LastFile)},
		{keys: "] d", want: do(NextDiagnostic)},
		{keys: "[ d", want: do(PrevDiagnostic)},
		{keys: "] m", want: do(NextMark)},
		{keys: "[ m", want: do(PrevMark)},
		{keys: "ctrl+o", want: do(JumpBackward)},
		{keys: "tab", want: do(JumpForward)},
		{keys: "ctrl+c", want: do(ToggleComment)},
		{keys: "z h", want: do(ScrollLeft)},
		{keys: "alt+pgdown", want: do(ScrollRight)},
		{keys: "/", want: do(Find)},
		{keys: "?", want: do(FindBackward)},
		{keys: "space f", want: []Outcome{SpaceKey{Key: "f"}}},
		{keys: "i ctrl+x", want: []Outcome{Do{What: Complete}}},
		{keys: "i f2", want: do(Rename)},
		{keys: "i super+f", want: do(Find)},
		{keys: "i ctrl+v", want: do(PasteClipboard)},
		{keys: "i super+v", want: do(PasteClipboard)},
	} {
		e := edit("one two\n")
		got := e.press(strings.Fields(c.keys)...)
		want := c.want
		if c.keys != "i ctrl+x" { // asking for the list does not move the view
			want = append([]Outcome{follow}, want...)
		}
		if c.keys == "space f" {
			e.Forget() // the Space tree is not here to take the key
		}
		same(t, c.keys, got, want...)
		if e.Begun() || e.b.Text() != "one two\n" {
			t.Errorf("%s: pending %q, text %q", c.keys, e.pending, e.b.Text())
		}
	}
}

func TestViewStaysForTheKeysOfTheView(t *testing.T) {
	e := edit("a\nb\n")
	same(t, "z", e.press("z"), Follow{Cursor: false})
	same(t, "z z", e.press("z"), follow)
	same(t, "\\", e.press("\\"), follow, Follow{Cursor: false}, Do{What: FlipLineNumbers})
	same(t, "esc in insert mode", e.press("i", "esc"), EndCompletion{})
}

func TestFarMovesLeaveAPlaceToComeBackTo(t *testing.T) {
	e := edit(strings.Repeat("foo\n", 9))
	from := func(row, col int) Leap { return Leap{From: buffer.Pos{Row: row, Col: col}} }
	same(t, "4g", e.press("4", "g"), follow, from(0, 0))
	same(t, "G", e.press("l", "G"), follow, from(3, 1))
	same(t, "2G", e.press("2", "G"), follow, from(9, 0))
	same(t, "gg", e.press("g", "g"), follow, from(1, 0))
	same(t, "ge", e.press("g", "e"), follow, from(0, 0))
	if e.b.Cur != (buffer.Pos{Row: 9, Col: 0}) || e.Begun() {
		t.Errorf("cursor %v, pending %q", e.b.Cur, e.pending)
	}
	e.press("g", "g", "w")
	at := e.b.Cur
	same(t, "*", e.press("*"), follow, Leap{From: at}, Counted{Msg: msg.T3(dict.Dict.EditingFound, "foo", 1, 9)})
	same(t, "n", e.press("n"), follow, Leap{From: at}, Counted{Msg: msg.T3(dict.Dict.EditingFound, "foo", 2, 9)}, follow)
	e.SearchFor(looking("bar"), false)
	at = e.b.Cur
	same(t, "nothing found", e.press("n"), follow, Leap{From: at},
		Notice{Msg: msg.T(dict.Dict.NotFound).Add("bar"), Bad: true})
}

func TestLineOps(t *testing.T) {
	e := edit("one\ntwo\nthree\n")
	b := e.b
	e.press("2", "g")
	if b.Cur.Row != 1 {
		t.Fatalf("2g -> row %d", b.Cur.Row)
	}
	e.press("x", "d")
	if got := b.Text(); got != "one\nthree\n" {
		t.Fatalf("xd -> %q", got)
	}
	e.press("g", "g", "P")
	if got := b.Text(); got != "two\none\nthree\n" {
		t.Fatalf("ggP -> %q", got)
	}
	e.press("u", "u")
	if got := b.Text(); got != "one\ntwo\nthree\n" {
		t.Fatalf("uu -> %q", got)
	}
}

func TestWordChangeAndInsert(t *testing.T) {
	e := edit("foo bar\n")
	b := e.b
	e.press("w")
	if got := b.SelectedText(); got != "foo " {
		t.Fatalf("w selects %q", got)
	}
	e.press(";", "g", "h", "e", "c")
	e.press("b", "a", "z", "esc")
	if got := b.Text(); got != "baz bar\n" {
		t.Fatalf("ec -> %q", got)
	}
	e.press("A", "!", "esc", "o", "x", "esc")
	if got := b.Text(); got != "baz bar!\nx\n" {
		t.Fatalf("A/o -> %q", got)
	}
}

func TestSeveralCursors(t *testing.T) {
	e := edit("one\ntwo\nthree\n")
	b := e.b
	e.press("C", "C")
	if len(b.Extra()) != 2 {
		t.Fatalf("cursors = %d", len(b.Extra())+1)
	}
	e.press("i", "X", "Y", "esc")
	if got := b.Text(); got != "XYone\nXYtwo\nXYthree\n" {
		t.Fatalf("insert -> %q", got)
	}
	e.press("h", "h", "d")
	if got := b.Text(); got != "Yone\nYtwo\nYthree\n" {
		t.Fatalf("hhd -> %q", got)
	}
	e.press("c", "-", "esc")
	if got := b.Text(); got != "-one\n-two\n-three\n" {
		t.Fatalf("c -> %q", got)
	}
	e.press(",")
	if b.HasExtra() {
		t.Fatal(", should collapse to one cursor")
	}
	e.press("alt+C")
	if !b.HasExtra() || b.Cur.Row != 1 {
		t.Fatalf("alt+C -> extra=%v row=%d", b.HasExtra(), b.Cur.Row)
	}
}

func TestBracketClosesItself(t *testing.T) {
	e := edit("")
	b := e.b
	e.press("i", "{")
	if got := b.Text(); got != "{}" || b.Cur.Col != 1 {
		t.Fatalf("text = %q cur = %v", got, b.Cur)
	}
	e.press("backspace")
	if got := b.Text(); got != "" {
		t.Fatalf("after backspace = %q", got)
	}
	e.press("(", ")") // the closing one is typed over
	if got := b.Text(); got != "()" || b.Cur.Col != 2 {
		t.Fatalf("text = %q cur = %v", got, b.Cur)
	}
}

func TestMatchTextObjects(t *testing.T) {
	e := edit("foo (bar baz) \"q r\"\n")
	b := e.b
	b.SetCursor(0, 6, false)
	e.press("m", "i", "(")
	if got := b.SelectedText(); got != "bar baz" {
		t.Fatalf("mi( = %q", got)
	}
	e.press("esc")
	b.SetCursor(0, 6, false)
	e.press("m", "a", ")")
	if got := b.SelectedText(); got != "(bar baz)" {
		t.Fatalf("ma) = %q", got)
	}
	e.press("esc")
	b.SetCursor(0, 16, false)
	e.press("m", "i", "\"")
	if got := b.SelectedText(); got != "q r" {
		t.Fatalf("mi\" = %q", got)
	}
	e.press("esc")
	b.SetCursor(0, 1, false)
	e.press("m", "a", "w")
	if got := b.SelectedText(); got != "foo " {
		t.Fatalf("maw = %q", got)
	}
	// select mode works too
	e.press("esc")
	b.SetCursor(0, 6, false)
	e.press("v", "m", "i", "w")
	if got := b.SelectedText(); got != "bar" {
		t.Fatalf("v miw = %q", got)
	}
	// not found keeps the selection and reports it
	same(t, "mi[", e.press("m", "i", "["), follow, said1(msg.T1(dict.Dict.EditingNotFoundC, '[')))
	if got := b.SelectedText(); got != "bar" {
		t.Fatalf("mi[ = %q", got)
	}
}

func TestMatchTextObjectAtSeveralCursors(t *testing.T) {
	e := edit("ab cd\nef gh\n")
	b := e.b
	b.SetCursor(0, 0, false)
	b.CopySelection(1)
	e.press("m", "i", "w")
	if !b.HasExtra() {
		t.Fatal("lost the extra cursor")
	}
	var got []string
	b.ForEachCursor(func() { got = append(got, b.SelectedText()) })
	if len(got) != 2 || got[0] != "ab" && got[0] != "ef" || got[1] != "ab" && got[1] != "ef" || got[0] == got[1] {
		t.Fatalf("selections = %q", got)
	}
}

// looking is a search for text as it is.
func looking(text string) *match.Search {
	return match.New(match.Cond{Text: text, Case: false, Word: false, Regex: false})
}

func TestSearchDirection(t *testing.T) {
	e := edit("x\nx\nx\n")
	e.SearchFor(looking("x"), true)
	e.b.SetCursor(1, 0, false)
	e.press("n")
	if e.b.Cur.Row != 0 {
		t.Errorf("n after ?: row %d", e.b.Cur.Row)
	}
	e.press("N")
	if e.b.Cur.Row != 1 {
		t.Errorf("N after ?: row %d", e.b.Cur.Row)
	}
	e.mode = Select
	e.press("N")
	if got := e.b.SelectedText(); got != "x\nx" {
		t.Errorf("N in select mode selects %q", got)
	}
}

func TestSelectMatches(t *testing.T) {
	e := edit("a1 b2\nc3")
	same(t, "s without a selection", e.press("s"), follow, said1(msg.T(dict.Dict.EditingSelectFirst)))
	same(t, "s", e.press("%", "s"), follow, Prompt{Kind: "s"})
	e.mode = Select
	same(t, "no pattern", e.SelectMatches(e.b, ""))
	if outs := e.SelectMatches(e.b, "("); len(outs) != 1 || !outs[0].(Notice).Bad || e.mode != Select {
		t.Errorf("a broken pattern: %#v, mode %v", outs, e.mode)
	}
	if outs := e.SelectMatches(e.b, "z"); len(outs) != 1 || !outs[0].(Notice).Bad {
		t.Errorf("no match: %#v", outs)
	}
	same(t, "matches", e.SelectMatches(e.b, `\d`), follow, said1(msg.T1(dict.Dict.EditingCursors, 3)))
	if e.mode != Normal || len(e.b.Extra()) != 2 {
		t.Errorf("mode %v, %d cursors", e.mode, len(e.b.Extra())+1)
	}
}

func TestRegister(t *testing.T) {
	e := edit("one\ntwo\n")
	same(t, "xd", e.press("x", "d"), follow, Yanked{Text: "one\n", At: buffer.Pos{Row: 0, Col: 0}})
	if e.register != "one\n" || e.b.Text() != "two\n" {
		t.Errorf("xd: register %q, text %q", e.register, e.b.Text())
	}
	same(t, "p", e.press("p"), follow, follow)
	if e.b.Text() != "two\none\n" || e.b.SelectedText() != "one\n" {
		t.Errorf("p: text %q, selected %q", e.b.Text(), e.b.SelectedText())
	}
	same(t, "y", e.press("g", "g", "y"), follow, Yanked{Text: "t", At: buffer.Pos{Row: 0, Col: 0}}, said1(msg.T1(dict.Dict.EditingYanked, 1)))
	e.press("alt+d")
	if e.register != "t" || e.b.Text() != "wo\none\n" {
		t.Errorf("alt+d: register %q, text %q", e.register, e.b.Text())
	}
	e.press("w", "R")
	if e.b.Text() != "t\none\n" {
		t.Errorf("R: text %q", e.b.Text())
	}
	same(t, "nothing to put", Put(e.b, "", true))
}

func TestInsertModeCopies(t *testing.T) {
	e := edit("one\ntwo\n")
	same(t, "ctrl+c", e.press("i", "ctrl+c"), follow, Copied{Text: "one\n", At: buffer.Pos{Row: 0, Col: 0}}, said1(msg.T(dict.Dict.Copied)))
	same(t, "ctrl+c of a selection", e.press("super+a", "ctrl+c"), follow, Copied{Text: "one\ntwo\n", At: buffer.Pos{Row: 0, Col: 0}}, said1(msg.T(dict.Dict.Copied)))
}

// The movements of Emacs, and the keys of VS Code on macOS, in insert mode. The cursor
// starts at the "c" of the second line.
func TestInsertModeMovesAndDeletes(t *testing.T) {
	const text = "one\n  ab cd ef\nlast"
	for _, c := range []struct {
		keys     string
		text     string
		selected string
		cur      buffer.Pos
	}{
		{keys: "ctrl+b", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 4}},
		{keys: "ctrl+f", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 6}},
		{keys: "ctrl+p", text: text, selected: "", cur: buffer.Pos{Row: 0, Col: 3}},
		{keys: "ctrl+n", text: text, selected: "", cur: buffer.Pos{Row: 2, Col: 4}},
		{keys: "ctrl+a", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 2}},
		{keys: "ctrl+a ctrl+a", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 0}},
		{keys: "ctrl+e", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 10}},
		{keys: "super+left", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 2}},
		{keys: "super+right", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 10}},
		{keys: "super+up", text: text, selected: "", cur: buffer.Pos{Row: 0, Col: 0}},
		{keys: "super+down", text: text, selected: "", cur: buffer.Pos{Row: 2, Col: 4}},
		{keys: "shift+super+right", text: text, selected: "cd ef", cur: buffer.Pos{Row: 1, Col: 10}},
		{keys: "shift+super+down", text: text, selected: "cd ef\nlast", cur: buffer.Pos{Row: 2, Col: 4}},
		{keys: "alt+left", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 2}},
		{keys: "alt+shift+left", text: text, selected: "ab ", cur: buffer.Pos{Row: 1, Col: 2}},
		{keys: "super+a", text: text, selected: text, cur: buffer.Pos{Row: 2, Col: 4}},
		{keys: "super+l", text: text, selected: "  ab cd ef\n", cur: buffer.Pos{Row: 2, Col: 0}},
		{keys: "super+backspace", text: "one\ncd ef\nlast", selected: "", cur: buffer.Pos{Row: 1, Col: 0}},
		{keys: "super+backspace super+backspace", text: "onecd ef\nlast", selected: "", cur: buffer.Pos{Row: 0, Col: 3}},
		{keys: "shift+super+right super+backspace", text: "one\n  ab \nlast", selected: "", cur: buffer.Pos{Row: 1, Col: 5}},
		{keys: "super+delete", text: "one\n  ab \nlast", selected: "", cur: buffer.Pos{Row: 1, Col: 5}},
		{keys: "super+delete super+delete", text: "one\n  ab last", selected: "", cur: buffer.Pos{Row: 1, Col: 5}},
		{keys: "super+backspace super+z", text: text, selected: "", cur: buffer.Pos{Row: 1, Col: 5}},
		{keys: "super+enter", text: "one\n  ab cd ef\n  \nlast", selected: "", cur: buffer.Pos{Row: 2, Col: 2}},
		{keys: "super+x", text: "one\nlast", selected: "", cur: buffer.Pos{Row: 1, Col: 0}},
	} {
		e := edit(text)
		e.press("i")
		e.b.SetCursor(1, 5, false)
		e.press(strings.Fields(c.keys)...)
		if e.b.Text() != c.text || e.b.SelectedText() != c.selected || e.b.Cur != c.cur || e.mode != Insert {
			t.Errorf("%s: text %q, selected %q, cursor %v, mode %v", c.keys, e.b.Text(), e.b.SelectedText(), e.b.Cur, e.mode)
		}
	}
	e := edit(text)
	e.press("i")
	e.b.SetCursor(1, 5, false)
	e.press("alt+delete")
	if got := e.b.Lines[1]; !strings.HasPrefix(string(got), "  ab ") || strings.Contains(string(got), "cd") {
		t.Errorf("alt+delete: %q", string(got))
	}
}

// Every key that the guide of Ctrl lists does something in insert mode, and one that is
// bound to something else is not listed.
func TestCtrlGuideKeysWork(t *testing.T) {
	for _, k := range AllCtrlKeys() {
		if k.Name == "S" { // of the whole editor
			continue
		}
		e := edit("one two\nthree four\nfive")
		e.press("i")
		e.b.SetCursor(1, 6, false)
		if k.Name == "Y" {
			e.press("x", "ctrl+z")
		} else if k.Name == "Z" {
			e.press("x")
		}
		text, cur := e.b.Text(), e.b.Cur
		outs := e.press("ctrl+" + strings.ToLower(k.Name))
		does := slices.ContainsFunc(outs, func(o Outcome) bool {
			_, do := o.(Do)
			_, copied := o.(Copied)
			return do || copied
		})
		if !does && e.b.Text() == text && e.b.Cur == cur {
			t.Errorf("Ctrl+%s does nothing", k.Name)
		}
	}
	e := edit("")
	e.Bind(settings.Keys{Normal: nil, Select: nil, Insert: map[string]string{"C-b": "no_op"}}, func(string) bool { return false })
	if got := e.CtrlKeys(); len(got) != len(ctrlKeys)-1 || got[0].Name != "F" {
		t.Errorf("with Ctrl+B bound: %d keys, the first %s", len(got), got[0].Name)
	}
}

// Cmd+X takes the lines of the cursors when nothing is selected, each line once.
func TestInsertModeCuts(t *testing.T) {
	cutKeys := func(e *editing, keys ...string) string {
		for _, o := range e.press(keys...) {
			if c, ok := o.(Copied); ok {
				return c.Text
			}
		}
		return ""
	}
	e := edit("one\ntwo\nthree")
	if got := cutKeys(e, "i", "super+down", "super+x"); got != "three\n" || e.b.Text() != "one\ntwo" {
		t.Errorf("the last line: cut %q, text %q", got, e.b.Text())
	}
	if got := cutKeys(e, "shift+super+up", "super+x"); got != "one\ntwo" || e.b.Text() != "" {
		t.Errorf("a selection: cut %q, text %q", got, e.b.Text())
	}
	e = edit("one\ntwo\nthree")
	e.press("C")
	if got := cutKeys(e, "i", "super+x"); got != "one\ntwo\n" || e.b.Text() != "three" {
		t.Errorf("two cursors: cut %q, text %q", got, e.b.Text())
	}
	e = edit("one\ntwo\nthree")
	e.press("j", "alt+C")
	if got := cutKeys(e, "i", "super+x"); got != "one\ntwo\n" || e.b.Text() != "three" {
		t.Errorf("the primary cursor above the other: cut %q, text %q", got, e.b.Text())
	}
	e = edit("one\n")
	e.b.ReadOnly = true
	e.mode = Insert
	if got := cutKeys(e, "super+x"); got != "" || e.b.Text() != "one\n" {
		t.Errorf("read-only: cut %q, text %q", got, e.b.Text())
	}
}

// What is typed says so, for the popups that go with it; with several cursors
// each says it.
func TestTypingSaysWhatWasTyped(t *testing.T) {
	e := edit("a\nb\n")
	same(t, "x", e.press("i", "x"), follow, Typed{Rune: 'x', Many: false})
	same(t, "backspace", e.press("backspace"), follow, Erased{})
	same(t, "space", e.press("space"), follow, EndCompletion{})
	e.press("backspace", "esc", "C")
	same(t, "x at two cursors", e.press("i", "x"), follow, EndCompletion{}, Typed{Rune: 'x', Many: true}, Typed{Rune: 'x', Many: true})
	if e.b.Text() != "xa\nxb\n" {
		t.Errorf("text %q", e.b.Text())
	}
	same(t, "a key of one cursor", e.press("super+f"), follow, Do{What: Find})
}

func TestPasteAtEveryCursor(t *testing.T) {
	e := edit("a\nb\n")
	e.press("C")
	same(t, "paste", Paste(e.b, "1\r\n2\r"), EndCompletion{}, follow)
	if e.b.Text() != "1\n2\na\n1\n2\nb\n" {
		t.Errorf("text %q", e.b.Text())
	}
	e.b.Undo()
	if e.b.Text() != "a\nb\n" {
		t.Errorf("one undo leaves %q", e.b.Text())
	}
}

// An edit at several cursors, and all that is typed until Esc, is one step to
// undo.
func TestUndoSteps(t *testing.T) {
	e := edit("ab\nab\n")
	e.press("C", "d")
	if e.b.Text() != "b\nb\n" {
		t.Fatalf("d at two cursors: %q", e.b.Text())
	}
	e.press("u")
	if e.b.Text() != "ab\nab\n" {
		t.Errorf("one u after d at two cursors: %q", e.b.Text())
	}
	e = edit("ab\n")
	e.press("i", "x", "y", "esc", "u")
	if e.b.Text() != "ab\n" {
		t.Errorf("one u after an insert: %q", e.b.Text())
	}
}

func TestDotRepeatsTheLastInsert(t *testing.T) {
	e := edit("one\ntwo\n")
	same(t, ". before the first insert", e.press("."), follow)
	e.press("2", "x", "c", "y", "esc") // the count is the selection's, not the insert's
	if e.b.Text() != "y" {
		t.Fatalf("2xc: %q", e.b.Text())
	}
	e.press("o", "z", "left", "w", "esc", ".")
	if e.b.Text() != "y\nwz\nwz" || e.mode != Normal {
		t.Errorf("o then .: %q, mode %v", e.b.Text(), e.mode)
	}
	// a movement is no insert, and . does not record itself
	e.press("k", ".")
	if e.b.Text() != "y\nwz\nwz\nwz" {
		t.Errorf("a second .: %q", e.b.Text())
	}
}

func TestDotRepeatsAnAcceptedCompletion(t *testing.T) {
	e := edit("\n\n")
	e.press("i", "f", "o")
	e.InsertCompletion(e.b, buffer.Pos{Row: 0, Col: 0}, "format")
	e.press("(", "esc", "j", "g", "h", ".")
	if e.b.Text() != "format()\nformat()\n" {
		t.Errorf("text %q", e.b.Text())
	}
}

// What a step asks for is done before the next one: when it leaves insert mode,
// the rest is not typed.
func TestDotStopsWhenAStepLeavesInsertMode(t *testing.T) {
	e := edit("\n")
	e.press("i", "a", "f12", "b", "esc")
	before := e.b.Text()
	outs := e.Key(key("."), e.shown())
	for {
		last, rest := outs[len(outs)-1], outs[:len(outs)-1]
		if _, ok := last.(PlayOn); !ok {
			t.Fatalf("ended before the jump: %#v", outs)
		}
		if len(rest) > 0 && rest[len(rest)-1] == (Do{What: Definition}) {
			break
		}
		outs = e.PlayOn(e.shown())
	}
	e.mode = Normal // the jump opened another file
	same(t, "the step after the jump", e.PlayOn(e.shown()))
	if got := e.b.Text(); len(got) != len(before)+1 {
		t.Errorf("text %q, before %q", got, before)
	}
	e.press("i", "c", "esc", ".") // and the next insert is recorded and repeated again
	if got := e.b.Text(); strings.Count(got, "c") != 2 {
		t.Errorf("text %q", got)
	}
}

// The commands that enter insert mode are the ones "." repeats.
func TestInsertCommandsEnterInsertMode(t *testing.T) {
	for name, cmd := range commands {
		e := edit("one\n")
		c := ctx{Shown: e.shown(), ext: false, count: 1, hadCount: false}
		cmd.run(&e.State, &c)
		if insert := e.mode == Insert; insert != insertCommands[name] {
			t.Errorf("%s: insert mode %v, repeated by . %v", name, insert, insertCommands[name])
		}
	}
	for name := range insertCommands {
		if !IsCommand(name) {
			t.Errorf("%s is no command", name)
		}
	}
}

func TestHalfPageAtOnce(t *testing.T) {
	e := edit(strings.Repeat("x\n", 50))
	same(t, "ctrl+d", e.press("ctrl+d"), follow, HalfPage{Dir: 1, Extend: false, Keep: false})
	same(t, "v ctrl+u", e.press("v", "ctrl+u"), follow, HalfPage{Dir: -1, Extend: true, Keep: false})
	same(t, "ctrl+alt+d", e.press("v", "ctrl+alt+d"), follow, HalfPage{Dir: 1, Extend: false, Keep: true})
	e.press("C")
	same(t, "ctrl+d with two cursors", e.press("ctrl+d"), follow)
	if e.b.Cur.Row < 9 {
		t.Errorf("row %d", e.b.Cur.Row)
	}
}

func TestScrollWhileHeld(t *testing.T) {
	e := edit(strings.Repeat("x\n", 50))
	e.releases = true
	down := ScrollLine{Buf: e.b, Dir: 1, Extend: false, Keep: false}
	h := &e.hold
	same(t, "ctrl+d", e.press("ctrl+d"), follow, down)
	next := e.Scrolled(true)
	same(t, "moved", next, NextLine{After: holdFrame, Seq: h.seq})
	same(t, "the next line", e.Tick(h.seq), down)
	same(t, "the same key again", e.press("ctrl+d"), follow)
	e.Pressed(key("ctrl+d"))
	if h.buf == nil {
		t.Error("the held key ended its scroll")
	}
	stale := h.seq
	same(t, "ctrl+alt+d", e.press("ctrl+alt+d"), follow, ScrollLine{Buf: e.b, Dir: 1, Extend: false, Keep: true})
	same(t, "a stale line", e.Tick(stale))
	e.Released(key("u"))
	if h.buf == nil {
		t.Error("another key let go ended the scroll")
	}
	e.Released(key("d"))
	same(t, "after the release", e.Tick(h.seq))

	e.press("ctrl+u")
	same(t, "at the start of the file", e.Scrolled(false))
	if h.buf != nil {
		t.Error("still scrolling")
	}
	e.press("ctrl+d")
	e.Pressed(key("j"))
	if h.buf != nil {
		t.Error("another key did not end the scroll")
	}
}

func TestCursorCell(t *testing.T) {
	e := edit("ab\ncd")
	pos := func(row, col int) buffer.Pos { return buffer.Pos{Row: row, Col: col} }
	from := pos(0, 0)
	if got := e.CursorCell(e.b, nil, pos(0, 2)); got != pos(0, 2) {
		t.Errorf("no selection: %v", got)
	}
	if got := e.CursorCell(e.b, &from, pos(0, 2)); got != pos(0, 1) {
		t.Errorf("a selection forwards: %v", got)
	}
	if got := e.CursorCell(e.b, &from, pos(1, 0)); got != pos(0, 2) {
		t.Errorf("a selection of a whole line: %v", got)
	}
	e.mode = Insert
	if got := e.CursorCell(e.b, &from, pos(0, 2)); got != pos(0, 2) {
		t.Errorf("in insert mode: %v", got)
	}
}

// Another text getting the keys ends the mode only: what was typed of a command, and
// its count, go on in that text.
func TestBackToNormalKeepsTheCommandTyped(t *testing.T) {
	e := edit("one\n")
	e.press("v", "m")
	if e.BackToNormal(); e.Mode() != Normal || e.Pending() != "m" {
		t.Errorf("mode %v, pending %q", e.Mode(), e.Pending())
	}
	e.Forget()
	e.press("2")
	if e.BackToNormal(); !e.Begun() {
		t.Error("the count was dropped")
	}
}

func TestSpaceTree(t *testing.T) {
	e := edit("one\n")
	for _, c := range []struct{ group, pending string }{{group: "", pending: "space"}, {group: "w", pending: "space w"}} {
		e.EnterSpace(c.group)
		if !e.InSpaceTree() || e.SpaceGroup() != c.group || e.Pending() != c.pending {
			t.Errorf("group %q: in the tree %v, group %q, pending %q", c.group, e.InSpaceTree(), e.SpaceGroup(), e.Pending())
		}
		same(t, "a key in the tree", e.press("x"), Follow{Cursor: true}, SpaceKey{Key: "x"})
		if e.LeaveSpace(); e.InSpaceTree() || e.Begun() {
			t.Errorf("group %q: still pending %q", c.group, e.Pending())
		}
	}
}

func TestStartInsertRecordsNothing(t *testing.T) {
	e := edit("")
	e.StartInsert()
	e.press("a", "esc", ".")
	if e.b.Text() != "a" || e.Mode() != Normal {
		t.Errorf("text %q, mode %v", e.b.Text(), e.Mode())
	}
}
