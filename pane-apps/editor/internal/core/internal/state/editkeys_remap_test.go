package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

func TestEditKeysRemap(t *testing.T) {
	a := newCoreWithText(t, "one two\nthree\n")
	inside(a).Cfg.Keys = settings.Keys{
		Normal: map[string]string{"h": "move_char_right", "C-x": "no_op", "q": "bogus", "Z": ":write"},
		Insert: map[string]string{"A-j": "normal_mode"},
		Select: nil,
	}
	configuring.BindKeys(inside(a).EditKeys, inside(a).Status, inside(a).Cfg.Keys)
	if !inside(a).Status.Bad() || inside(a).Status.Msg().IsZero() {
		t.Fatalf("an unknown command should be reported, got %q", inside(a).Status.Msg())
	}
	b := a.Facts().Cur.Text().Buf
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
	if inside(a).EditKeys.Mode() != editkeys.Insert {
		t.Fatal("i should enter insert mode")
	}
	a.Update(altKey("j"))
	if inside(a).EditKeys.Mode() != editkeys.Normal {
		t.Fatal("A-j in insert mode should return to normal mode")
	}
}

func TestRepeatLastInsert(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	b := a.Facts().Cur.Text().Buf
	pressKeys(a, ".") // nothing recorded yet
	if inside(a).EditKeys.Mode() != editkeys.Normal || string(b.Lines[0]) != "one" || len(b.Lines) != 4 {
		t.Fatalf("a first . should do nothing: %q", b.Lines)
	}
	pressKeys(a, "o", "f", "o", "o", "esc")
	pressKeys(a, "j", "j", ".")
	if got := b.Lines; len(got) != 6 || string(got[1]) != "foo" || string(got[4]) != "foo" || inside(a).EditKeys.Mode() != editkeys.Normal {
		t.Fatalf("o foo then . : %q mode %v", got, inside(a).EditKeys.Mode())
	}
}

// \ switches the line numbers without pulling the view back to the cursor,
// but a key the user bound to \ follows the cursor as its command does.
func TestBackslashFollowsOnlyWhenBound(t *testing.T) {
	a := newCoreWithText(t, "x\ny\n")
	inside(a).Desk.Follow()
	pressKeys(a, "\\")
	if inside(a).Desk.Follows() || !*inside(a).LineFlip {
		t.Fatalf("\\ flipping: follow=%v flip=%v", inside(a).Desk.Follows(), *inside(a).LineFlip)
	}
	inside(a).Cfg.Keys = settings.Keys{Normal: map[string]string{"\\": "move_visual_line_down"}, Insert: nil, Select: nil}
	configuring.BindKeys(inside(a).EditKeys, inside(a).Status, inside(a).Cfg.Keys)
	inside(a).Desk.Stay()
	pressKeys(a, "\\")
	if !inside(a).Desk.Follows() || a.Facts().Cur.Text().Buf.Cur.Row != 1 {
		t.Fatalf("\\ bound to a movement: follow=%v row=%d", inside(a).Desk.Follows(), a.Facts().Cur.Text().Buf.Cur.Row)
	}
}

// A key bound to a name of a Space leaf does what the leaf does, and honours
// the conditions of the leaf.
func TestBindSpaceLeafCommand(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	inside(a).Cfg.Keys = settings.Keys{Normal: map[string]string{"A-f": "file_picker", "A-r": "rename_symbol", "A-k": "hover"}, Insert: nil, Select: nil}
	configuring.BindKeys(inside(a).EditKeys, inside(a).Status, inside(a).Cfg.Keys)
	if inside(a).Status.Bad() {
		t.Fatalf("keymap: %v", inside(a).Status.Msg())
	}
	a.Update(altKey("f"))
	if !inside(a).Pal.Open() {
		t.Fatal("alt+f = file_picker should open Quick Open")
	}
}

func TestHoverIsACommand(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	pressKeys(a, "K")
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.LSPNoServer) {
		t.Fatalf("K: %+v", inside(a).Status)
	}
}

// While the Markdown preview fills the editor area, a key bound to a leaf that
// works there (inFull) runs, and one bound to a leaf that does not is refused.
func TestBoundSpaceLeafInFullPreview(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	inside(a).Cfg.Keys = settings.Keys{Normal: map[string]string{"A-f": "file_picker", "A-r": "rename_symbol"}, Insert: nil, Select: nil}
	configuring.BindKeys(inside(a).EditKeys, inside(a).Status, inside(a).Cfg.Keys)
	a.Facts().Cur.Text().Preview().Restore(markdown.PreviewFull)
	a.Update(altKey("r"))
	if inside(a).Pal.Open() {
		t.Fatal("rename_symbol should not run over the full preview")
	}
	a.Update(altKey("f"))
	if !inside(a).Pal.Open() {
		t.Fatal("file_picker should open Quick Open over the full preview")
	}
}

// A bound leaf command does nothing where the leaf is not usable.
func TestBoundSpaceLeafHonoursConditions(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\n")
	inside(a).Cfg.Keys = settings.Keys{Normal: map[string]string{"A-c": "focus_changes", "A-k": "hover"}, Insert: nil, Select: nil}
	configuring.BindKeys(inside(a).EditKeys, inside(a).Status, inside(a).Cfg.Keys)
	before := a.Facts().Focus
	a.Update(altKey("c")) // not in diff mode
	if a.Facts().Focus != before {
		t.Fatalf("focus_changes outside diff mode moved the focus to %v", a.Facts().Focus)
	}
	a.Update(altKey("k"))
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.LSPNoServer) { // reaches hover, which has no server to ask
		t.Fatalf("A-k: %+v", inside(a).Status)
	}
}
