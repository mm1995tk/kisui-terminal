package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
)

func TestNormalizeHelixKey(t *testing.T) {
	for in, want := range map[string]string{
		"C-s": "ctrl+s", "A-x": "alt+x", "S-tab": "shift+tab", "ret": "enter",
		"C-A-x": "ctrl+alt+x", "S-a": "A", "A-S-c": "alt+C", "pageup": "pgup",
		"F5": "f5", "minus": "-", "h": "h", "G": "G", "space": "space", "C-space": "ctrl+space",
	} {
		got, ok := normalizeHelixKey(in)
		if !ok || got != want {
			t.Errorf("normalizeHelixKey(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "C-", "X-a", "foo", "F13"} {
		if got, ok := normalizeHelixKey(in); ok {
			t.Errorf("normalizeHelixKey(%q) = %q, want invalid", in, got)
		}
	}
}

func TestHelixKeysRemap(t *testing.T) {
	a := newCoreWithText(t, "one two\nthree\n")
	a.Cfg.Keys = config.Keys{
		Normal: map[string]string{"h": "move_char_right", "C-x": "no_op", "q": "bogus", "Z": ":write"},
		Insert: map[string]string{"A-j": "normal_mode"},
		Select: nil,
	}
	a.loadKeymap()
	if !a.Status.Err || a.Status.Msg.IsZero() {
		t.Fatalf("an unknown command should be reported, got %q", a.Status.Msg)
	}
	b := a.CurText().Buf
	pressKeys(a, "h")
	if b.Cur.Col != 1 {
		t.Fatalf("h should move right, col = %d", b.Cur.Col)
	}
	pressKeys(a, "l") // untouched default
	if b.Cur.Col != 2 {
		t.Fatalf("l col = %d", b.Cur.Col)
	}
	pressKeys(a, "q") // unknown command: the key stays unbound
	pressKeys(a, "i")
	if a.Helix.Mode != ModeInsert {
		t.Fatal("i should enter insert mode")
	}
	a.Update(altKey("j"))
	if a.Helix.Mode != ModeNormal {
		t.Fatal("A-j in insert mode should return to normal mode")
	}
}

func TestHelixSelectKeysInheritNormal(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	a.Cfg.Keys = config.Keys{
		Normal: map[string]string{"j": "move_char_right"},
		Select: map[string]string{"j": "extend_line_below"},
		Insert: nil,
	}
	a.loadKeymap()
	b := a.CurText().Buf
	pressKeys(a, "j")
	if b.Cur.Col != 1 || b.Cur.Row != 0 {
		t.Fatalf("normal j = %v", b.Cur)
	}
	pressKeys(a, "v", "j")
	if _, e, ok := b.Selection(); !ok || e.Row < 1 {
		t.Fatalf("select j should extend by line, cur = %v", b.Cur)
	}
}

func TestHelixCommandsAllBound(t *testing.T) {
	for k, name := range helixDefaultKeys {
		if _, ok := helixCommands[name]; !ok {
			t.Errorf("default key %q -> unknown command %q", k, name)
		}
	}
}

func TestRepeatLastInsert(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	b := a.CurText().Buf
	pressKeys(a, ".") // nothing recorded yet
	if a.Helix.Mode != ModeNormal || string(b.Lines[0]) != "one" || len(b.Lines) != 4 {
		t.Fatalf("a first . should do nothing: %q", b.Lines)
	}
	pressKeys(a, "o", "f", "o", "o", "esc")
	pressKeys(a, "j", "j", ".")
	if got := b.Lines; len(got) != 6 || string(got[1]) != "foo" || string(got[4]) != "foo" || a.Helix.Mode != ModeNormal {
		t.Fatalf("o foo then . : %q mode %v", got, a.Helix.Mode)
	}
}

func TestRepeatLastInsertChange(t *testing.T) {
	a := newCoreWithText(t, "ab\ncd\n")
	b := a.CurText().Buf
	pressKeys(a, "c", "b", "a", "r", "esc")
	pressKeys(a, "j", "g", "h", ".")
	if string(b.Lines[0]) != "barb" || string(b.Lines[1]) != "bard" {
		t.Fatalf("c bar then . = %q", b.Lines)
	}
}

func TestRepeatLastInsertRemap(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Cfg.Keys = config.Keys{Normal: map[string]string{"q": "repeat_last_insert"}, Insert: nil, Select: nil}
	a.loadKeymap()
	b := a.CurText().Buf
	pressKeys(a, "A", "!", "esc", "q")
	if string(b.Lines[0]) != "x!!" {
		t.Fatalf("got %q", string(b.Lines[0]))
	}
}

// \ switches the line numbers without pulling the view back to the cursor,
// but a key the user bound to \ follows the cursor as its command does.
func TestBackslashFollowsOnlyWhenBound(t *testing.T) {
	a := newCoreWithText(t, "x\ny\n")
	a.Follow = true
	pressKeys(a, "\\")
	if a.Follow || !a.LineFlip {
		t.Fatalf("\\ flipping: follow=%v flip=%v", a.Follow, a.LineFlip)
	}
	a.Cfg.Keys = config.Keys{Normal: map[string]string{"\\": "move_visual_line_down"}, Insert: nil, Select: nil}
	a.loadKeymap()
	a.Follow = false
	pressKeys(a, "\\")
	if !a.Follow || a.CurText().Buf.Cur.Row != 1 {
		t.Fatalf("\\ bound to a movement: follow=%v row=%d", a.Follow, a.CurText().Buf.Cur.Row)
	}
}

// Every leaf of the Space tree can be bound in [keys.*]: it has a command name,
// or a ":" command that does the same.
func TestSpaceLeavesHaveCommandNames(t *testing.T) {
	var walk func(rows []keyNode, path string)
	walk = func(rows []keyNode, path string) {
		for _, n := range rows {
			p := path + n.key
			if n.rows != nil {
				walk(n.rows, p+" ")
				continue
			}
			if n.cmd == "" && n.ex == "" {
				t.Errorf("Space %s (%s) has neither a command name nor a : command", p, n.label)
			}
			if n.cmd != "" {
				if _, ok := helixCommands[n.cmd]; !ok {
					t.Errorf("Space %s: command %q is not registered", p, n.cmd)
				}
			}
		}
	}
	walk(spaceTree, "")
}

// A key bound to a name of a Space leaf does what the leaf does, and honours
// the conditions of the leaf.
func TestBindSpaceLeafCommand(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	a.Cfg.Keys = config.Keys{Normal: map[string]string{"A-f": "file_picker", "A-r": "rename_symbol", "A-k": "hover"}, Insert: nil, Select: nil}
	a.loadKeymap()
	if a.Status.Err {
		t.Fatalf("keymap: %v", a.Status.Msg)
	}
	a.Update(altKey("f"))
	if !a.Pal.Open {
		t.Fatal("alt+f = file_picker should open Quick Open")
	}
}

func TestHoverIsACommand(t *testing.T) {
	if helixDefaultKeys["K"] != "hover" {
		t.Fatalf("K = %q", helixDefaultKeys["K"])
	}
}

// While the Markdown preview fills the editor area, a key bound to a leaf that
// works there (inFull) runs, and one bound to a leaf that does not is refused.
func TestBoundSpaceLeafInFullPreview(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	a.Cfg.Keys = config.Keys{Normal: map[string]string{"A-f": "file_picker", "A-r": "rename_symbol"}, Insert: nil, Select: nil}
	a.loadKeymap()
	a.CurText().Md.Mode = PreviewFull
	a.Update(altKey("r"))
	if a.Pal.Open {
		t.Fatal("rename_symbol should not run over the full preview")
	}
	a.Update(altKey("f"))
	if !a.Pal.Open {
		t.Fatal("file_picker should open Quick Open over the full preview")
	}
}

// A bound leaf command does nothing where the leaf is not usable.
func TestBoundSpaceLeafHonoursConditions(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	a.Cfg.Keys = config.Keys{Normal: map[string]string{"A-c": "focus_changes", "A-k": "hover"}, Insert: nil, Select: nil}
	a.loadKeymap()
	before := a.Focus
	a.Update(altKey("c")) // not in diff mode
	if a.Focus != before {
		t.Fatalf("focus_changes outside diff mode moved the focus to %v", a.Focus)
	}
	if bd := a.Helix.keymap.normal["alt+k"]; bd.name != "hover" {
		t.Fatalf("A-k = %+v", bd)
	}
	a.Update(altKey("k")) // reaches hover without error
}
