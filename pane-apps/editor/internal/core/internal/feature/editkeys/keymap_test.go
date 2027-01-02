package editkeys_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// A default key whose command the modal editing does not have would ask the editor for it.
func TestDefaultKeysRunCommands(t *testing.T) {
	for _, k := range everyKey() {
		for _, o := range edit("one\ntwo\n").press(k) {
			if l, ok := o.(editkeys.Leaf); ok {
				t.Errorf("default key %q -> unknown command %q", k, l.Name)
			}
		}
	}
}

// A key of the configuration runs a command of the modal editing, one of the
// others of the editor, or a ":" command; what is none of them is reported.
func TestBind(t *testing.T) {
	e := edit("one\n")
	w := e.Bind(settings.Keys{
		Normal: map[string]string{"A-f": "file_picker", "Z": ":write a", "h": "bogus", "nokey": "no_op", "x": ": "},
		Select: map[string]string{"Z": "yank"},
		Insert: map[string]string{"A-o": "open_below"},
	}, func(name string) bool { return name == "file_picker" })
	if len(w) != 3 || !dicttest.Is(w[0], dict.Dict.ConfigUnknownCommand) || !dicttest.Is(w[1], dict.Dict.ConfigBadKey) || !dicttest.Is(w[2], dict.Dict.ConfigUnknownCommand) {
		t.Errorf("warnings = %v", w)
	}
	same(t, "a leaf", e.press("alt+f"), follow, editkeys.Leaf{Name: "file_picker"})
	same(t, "a : command", e.press("Z"), follow, editkeys.Ex{Line: "write a"})
	same(t, "a leaf in select mode", e.press("v", "alt+f"), follow, editkeys.Leaf{Name: "file_picker"})
	same(t, "another command in select mode", e.press("Z"), follow, editkeys.Yanked{Text: "o", At: buffer.Pos{Row: 0, Col: 0}}, said(msg.T1(dict.Dict.EditingYanked, 1)))
	e.press("esc", "l", "h") // the key of the unknown command keeps its default
	if e.b.Cur.Col != 0 {
		t.Errorf("h: column %d", e.b.Cur.Col)
	}
	e.press("i", "alt+o", "x", "esc")
	if e.b.Text() != "one\nx\n" {
		t.Errorf("alt+o in insert mode: %q", e.b.Text())
	}
}

// The commands that have no key until the settings give them one. The cursor starts at
// the space.
func TestCommandsWithNoKeyByDefault(t *testing.T) {
	for name, selected := range map[string]string{
		"extend_char_left": "e", "extend_char_right": " ", "extend_next_word_start": " two",
		"extend_to_line_start": "one", "extend_to_line_end": " two", "no_op": "",
	} {
		e := edit("one two")
		e.Bind(settings.Keys{Normal: map[string]string{"Z": name}, Select: nil, Insert: nil}, func(string) bool { return false })
		e.b.SetCursor(0, 3, false)
		same(t, name, e.press("Z"), follow)
		if e.b.SelectedText() != selected || e.b.Text() != "one two" || e.Mode() != editkeys.Normal {
			t.Errorf("%s: selected %q, text %q, mode %v", name, e.b.SelectedText(), e.b.Text(), e.Mode())
		}
	}
}

func TestSelectKeysInheritNormal(t *testing.T) {
	e := edit("one\ntwo\nthree\n")
	e.Bind(settings.Keys{
		Normal: map[string]string{"j": "move_char_right"},
		Select: map[string]string{"j": "extend_line_below"},
		Insert: nil,
	}, func(string) bool { return false })
	b := e.b
	e.press("j")
	if b.Cur.Col != 1 || b.Cur.Row != 0 {
		t.Fatalf("normal j = %v", b.Cur)
	}
	e.press("v", "j")
	if _, e, ok := b.Selection(); !ok || e.Row < 1 {
		t.Fatalf("select j should extend by line, cur = %v", b.Cur)
	}
}

func TestDotRepeatsAChange(t *testing.T) {
	e := edit("ab\ncd\n")
	b := e.b
	e.press("c", "b", "a", "r", "esc")
	e.press("j", "g", "h", ".")
	if string(b.Lines[0]) != "barb" || string(b.Lines[1]) != "bard" {
		t.Fatalf("c bar then . = %q", b.Lines)
	}
}

func TestDotOnAnotherKey(t *testing.T) {
	e := edit("x\n")
	e.Bind(settings.Keys{Normal: map[string]string{"q": "repeat_last_insert"}, Insert: nil, Select: nil}, func(string) bool { return false })
	b := e.b
	e.press("A", "!", "esc", "q")
	if string(b.Lines[0]) != "x!!" {
		t.Fatalf("got %q", string(b.Lines[0]))
	}
}

func TestKeysWhileTheTextIsNotShown(t *testing.T) {
	e := edit("one\n")
	e.Bind(settings.Keys{Normal: map[string]string{"q": "file_picker", "w": "yank", "Q": ":w"}, Select: nil, Insert: nil},
		func(name string) bool { return name == "file_picker" })
	for k, want := range map[string]bool{"j": true, "g": true, "5": true, "space": true, "ctrl+d": true, "q": true, "w": false, "Q": false, "d": false, "i": false} {
		if got := e.WithoutText(k); got != want {
			t.Errorf("%s: %v", k, got)
		}
	}
	for pending, want := range map[string]bool{"g": true, "r": false, "m": false} {
		e.press(pending)
		if got := e.WithoutText("j"); got != want {
			t.Errorf("after %s: %v", pending, got)
		}
		e.Forget()
	}
}

// The names of keys that the settings take, and the keys they are.
func TestNamesOfKeys(t *testing.T) {
	bound := func(name string) (e *editing, warnings []msg.Msg) {
		e = edit("")
		return e, e.Bind(settings.Keys{Normal: map[string]string{name: "picker"}, Select: nil, Insert: nil},
			func(command string) bool { return command == "picker" })
	}
	for name, k := range map[string]string{
		"C-s": "ctrl+s", "A-x": "alt+x", "S-tab": "shift+tab", "ret": "enter",
		"C-A-x": "ctrl+alt+x", "S-a": "A", "A-S-c": "alt+C", "pageup": "pgup",
		"F5": "f5", "minus": "-", "h": "h", "G": "G", "space": "space", "C-space": "ctrl+space",
	} {
		e, warnings := bound(name)
		if len(warnings) != 0 {
			t.Errorf("%q: %v", name, warnings)
		}
		same(t, name, e.press(k), follow, editkeys.Leaf{Name: "picker"})
	}
	for _, name := range []string{"", "C-", "X-a", "foo", "F13"} {
		if _, w := bound(name); len(w) != 1 || !dicttest.Is(w[0], dict.Dict.ConfigBadKey) {
			t.Errorf("%q is taken for a key: %v", name, w)
		}
	}
}
