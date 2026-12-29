package editkeys

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

func TestDefaultKeysRunCommands(t *testing.T) {
	for k, name := range defaultKeys {
		if !IsCommand(name) {
			t.Errorf("default key %q -> unknown command %q", k, name)
		}
	}
}

// A key of the configuration runs a command of the modal editing, one of the
// others of the editor, or a ":" command; what is none of them is reported.
func TestBind(t *testing.T) {
	e := edit("one\n")
	w := e.Bind(config.Keys{
		Normal: map[string]string{"A-f": "file_picker", "Z": ":write a", "h": "bogus", "nokey": "no_op", "x": ": "},
		Select: map[string]string{"Z": "yank"},
		Insert: map[string]string{"A-o": "open_below"},
	}, func(name string) bool { return name == "file_picker" })
	if len(w) != 3 || !dicttest.Is(w[0], dict.Dict.ConfigUnknownCommand) || !dicttest.Is(w[1], dict.Dict.ConfigBadKey) || !dicttest.Is(w[2], dict.Dict.ConfigUnknownCommand) {
		t.Errorf("warnings = %v", w)
	}
	same(t, "a leaf", e.press("alt+f"), follow, Leaf{Name: "file_picker"})
	same(t, "a : command", e.press("Z"), follow, Ex{Line: "write a"})
	same(t, "a leaf in select mode", e.press("v", "alt+f"), follow, Leaf{Name: "file_picker"})
	same(t, "another command in select mode", e.press("Z"), follow, Yanked{Text: "o", At: buffer.Pos{Row: 0, Col: 0}}, said1(msg.T1(dict.Dict.EditingYanked, 1)))
	e.press("esc", "l", "h") // the key of the unknown command keeps its default
	if e.b.Cur.Col != 0 {
		t.Errorf("h: column %d", e.b.Cur.Col)
	}
	e.press("i", "alt+o", "x", "esc")
	if e.b.Text() != "one\nx\n" {
		t.Errorf("alt+o in insert mode: %q", e.b.Text())
	}
}

func TestSelectKeysInheritNormal(t *testing.T) {
	e := edit("one\ntwo\nthree\n")
	e.Bind(config.Keys{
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
	e.Bind(config.Keys{Normal: map[string]string{"q": "repeat_last_insert"}, Insert: nil, Select: nil}, func(string) bool { return false })
	b := e.b
	e.press("A", "!", "esc", "q")
	if string(b.Lines[0]) != "x!!" {
		t.Fatalf("got %q", string(b.Lines[0]))
	}
}

func TestKeysWhileTheTextIsNotShown(t *testing.T) {
	e := edit("one\n")
	e.Bind(config.Keys{Normal: map[string]string{"q": "file_picker", "w": "yank", "Q": ":w"}, Select: nil, Insert: nil},
		func(name string) bool { return name == "file_picker" })
	for k, want := range map[string]bool{"j": true, "g": true, "5": true, "space": true, "ctrl+d": true, "q": true, "w": false, "Q": false, "d": false, "i": false} {
		if got := e.WithoutText(k); got != want {
			t.Errorf("%s: %v", k, got)
		}
	}
	for pending, want := range map[string]bool{"g": true, "r": false, "m": false} {
		e.Pending = pending
		if got := e.WithoutText("j"); got != want {
			t.Errorf("after %s: %v", pending, got)
		}
	}
}

func TestNormalizeKey(t *testing.T) {
	for in, want := range map[string]string{
		"C-s": "ctrl+s", "A-x": "alt+x", "S-tab": "shift+tab", "ret": "enter",
		"C-A-x": "ctrl+alt+x", "S-a": "A", "A-S-c": "alt+C", "pageup": "pgup",
		"F5": "f5", "minus": "-", "h": "h", "G": "G", "space": "space", "C-space": "ctrl+space",
	} {
		got, ok := normalizeKey(in)
		if !ok || got != want {
			t.Errorf("normalizeKey(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "C-", "X-a", "foo", "F13"} {
		if got, ok := normalizeKey(in); ok {
			t.Errorf("normalizeKey(%q) = %q, want invalid", in, got)
		}
	}
}
