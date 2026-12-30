package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

func TestEditKeysRemap(t *testing.T) {
	a := newCoreWithText(t, "one two\nthree\n")
	a.cfg.Keys = config.Keys{
		Normal: map[string]string{"h": "move_char_right", "C-x": "no_op", "q": "bogus", "Z": ":write"},
		Insert: map[string]string{"A-j": "normal_mode"},
		Select: nil,
	}
	a.loadKeymap()
	if !a.status.Bad() || a.status.Msg().IsZero() {
		t.Fatalf("an unknown command should be reported, got %q", a.status.Msg())
	}
	b := a.desk.CurText().Buf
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
	if a.editKeys.Mode() != editkeys.Insert {
		t.Fatal("i should enter insert mode")
	}
	a.Update(altKey("j"))
	if a.editKeys.Mode() != editkeys.Normal {
		t.Fatal("A-j in insert mode should return to normal mode")
	}
}

func TestRepeatLastInsert(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	b := a.desk.CurText().Buf
	pressKeys(a, ".") // nothing recorded yet
	if a.editKeys.Mode() != editkeys.Normal || string(b.Lines[0]) != "one" || len(b.Lines) != 4 {
		t.Fatalf("a first . should do nothing: %q", b.Lines)
	}
	pressKeys(a, "o", "f", "o", "o", "esc")
	pressKeys(a, "j", "j", ".")
	if got := b.Lines; len(got) != 6 || string(got[1]) != "foo" || string(got[4]) != "foo" || a.editKeys.Mode() != editkeys.Normal {
		t.Fatalf("o foo then . : %q mode %v", got, a.editKeys.Mode())
	}
}

// \ switches the line numbers without pulling the view back to the cursor,
// but a key the user bound to \ follows the cursor as its command does.
func TestBackslashFollowsOnlyWhenBound(t *testing.T) {
	a := newCoreWithText(t, "x\ny\n")
	a.desk.Follow()
	pressKeys(a, "\\")
	if a.desk.Follows() || !a.lineFlip {
		t.Fatalf("\\ flipping: follow=%v flip=%v", a.desk.Follows(), a.lineFlip)
	}
	a.cfg.Keys = config.Keys{Normal: map[string]string{"\\": "move_visual_line_down"}, Insert: nil, Select: nil}
	a.loadKeymap()
	a.desk.Stay()
	pressKeys(a, "\\")
	if !a.desk.Follows() || a.desk.CurText().Buf.Cur.Row != 1 {
		t.Fatalf("\\ bound to a movement: follow=%v row=%d", a.desk.Follows(), a.desk.CurText().Buf.Cur.Row)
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
				t.Errorf("Space %s (%s) has neither a command name nor a : command", p, n.label(dict.Current()))
			}
			if n.cmd != "" {
				if !isSpaceCommand(n.cmd) {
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
	a.cfg.Keys = config.Keys{Normal: map[string]string{"A-f": "file_picker", "A-r": "rename_symbol", "A-k": "hover"}, Insert: nil, Select: nil}
	a.loadKeymap()
	if a.status.Bad() {
		t.Fatalf("keymap: %v", a.status.Msg())
	}
	a.Update(altKey("f"))
	if !a.pal.Open() {
		t.Fatal("alt+f = file_picker should open Quick Open")
	}
}

func TestHoverIsACommand(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	pressKeys(a, "K")
	if !dicttest.Is(a.status.Msg(), dict.Dict.LSPNoServer) {
		t.Fatalf("K: %+v", a.status)
	}
}

// While the Markdown preview fills the editor area, a key bound to a leaf that
// works there (inFull) runs, and one bound to a leaf that does not is refused.
func TestBoundSpaceLeafInFullPreview(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	a.cfg.Keys = config.Keys{Normal: map[string]string{"A-f": "file_picker", "A-r": "rename_symbol"}, Insert: nil, Select: nil}
	a.loadKeymap()
	a.desk.CurText().Preview().Restore(markdown.PreviewFull)
	a.Update(altKey("r"))
	if a.pal.Open() {
		t.Fatal("rename_symbol should not run over the full preview")
	}
	a.Update(altKey("f"))
	if !a.pal.Open() {
		t.Fatal("file_picker should open Quick Open over the full preview")
	}
}

// A bound leaf command does nothing where the leaf is not usable.
func TestBoundSpaceLeafHonoursConditions(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	a.cfg.Keys = config.Keys{Normal: map[string]string{"A-c": "focus_changes", "A-k": "hover"}, Insert: nil, Select: nil}
	a.loadKeymap()
	before := a.regions.Focus()
	a.Update(altKey("c")) // not in diff mode
	if a.regions.Focus() != before {
		t.Fatalf("focus_changes outside diff mode moved the focus to %v", a.regions.Focus())
	}
	a.Update(altKey("k"))
	if !dicttest.Is(a.status.Msg(), dict.Dict.LSPNoServer) { // reaches hover, which has no server to ask
		t.Fatalf("A-k: %+v", a.status)
	}
}
