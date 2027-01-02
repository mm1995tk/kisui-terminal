package state_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
)

// clipCore is an editor of a file with text, whose UI answers no read of the clipboard by itself.
func clipCore(t *testing.T, text string) (*editor, *testFront) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	a, f := newTestCore(t, dir, p, 100, 30)
	f.push()
	return a, f
}

// pressed gives a the keys.
func pressed(a *editor, in ...keys.Key) {
	for _, k := range in {
		a.Update(k)
	}
}

// clipAnswered answers the last read that a asked f for.
func clipAnswered(t *testing.T, a *editor, f *testFront, text string, err error) {
	t.Helper()
	if len(f.reads) == 0 {
		t.Fatal("the clipboard was not asked for")
	}
	a.Update(event.ClipboardRead{N: f.reads[len(f.reads)-1], Text: text, Err: err})
}

func TestPasteClipboard(t *testing.T) {
	esc := keys.Key{Code: keys.KeyEscape, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false}
	for _, c := range []struct {
		name string
		keys []keys.Key
		want string
	}{
		{name: "Space p", keys: []keys.Key{textKey(" "), textKey("p")}, want: "aXYb\n"},
		{name: "Space P", keys: []keys.Key{textKey(" "), textKey("P")}, want: "XYab\n"},
		{name: "Ctrl+V", keys: []keys.Key{textKey("i"), ctrlKey('v')}, want: "XYab\n"},
		{name: "typed before the answer", keys: []keys.Key{textKey("i"), ctrlKey('v'), textKey("c"), textKey("d")}, want: "XYcdab\n"},
		{name: "several keys in one message", keys: []keys.Key{textKey(" pic")}, want: "acXYb\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, f := clipCore(t, "ab\n")
			pressed(a, c.keys...)
			if got := a.Facts().Cur.Text().Buf.Text(); got != "ab\n" {
				t.Errorf("before the answer: %q", got)
			}
			clipAnswered(t, a, f, "XY", nil)
			if got := a.Facts().Cur.Text().Buf.Text(); got != c.want {
				t.Errorf("%q, want %q", got, c.want)
			}
			clipAnswered(t, a, f, "XY", nil) // a second answer
			if got := a.Facts().Cur.Text().Buf.Text(); got != c.want {
				t.Errorf("after a second answer: %q", got)
			}
		})
	}
	t.Run("repeated with .", func(t *testing.T) {
		a, f := clipCore(t, "\n")
		pressed(a, textKey("i"), ctrlKey('v'), textKey("c"), esc)
		clipAnswered(t, a, f, "X", nil)
		pressed(a, textKey("."))
		clipAnswered(t, a, f, "Y", nil)
		if got := a.Facts().Cur.Text().Buf.Text(); got != "XcYc\n" {
			t.Errorf("%q", got)
		}
	})
	t.Run("two in a row", func(t *testing.T) {
		a, f := clipCore(t, "\n")
		pressed(a, textKey("i"), ctrlKey('v'), ctrlKey('v'), textKey("c"))
		clipAnswered(t, a, f, "X", nil)
		if len(f.reads) != 2 {
			t.Fatalf("asked %v", f.reads)
		}
		clipAnswered(t, a, f, "Y", nil)
		if got := a.Facts().Cur.Text().Buf.Text(); got != "XYc\n" {
			t.Errorf("%q", got)
		}
	})
	t.Run("in a field", func(t *testing.T) {
		a, f := clipCore(t, "one two\n")
		pressed(a, textKey("/"), ctrlKey('v'))
		clipAnswered(t, a, f, "two", nil)
		if got := a.Facts().Cur.Text().Buf.Text(); !a.Facts().FindOpen || inside(a).Find.Input().Value() != "two" || got != "one two\n" {
			t.Errorf("open %v, query %q, text %q", a.Facts().FindOpen, inside(a).Find.Input().Value(), got)
		}
	})
}

// A clipboard that cannot be read is told, and what was typed after it still counts.
func TestPasteClipboardFails(t *testing.T) {
	for _, err := range []error{event.NoClipboardError{}, errors.New("not for you")} {
		a, f := clipCore(t, "ab\n")
		pressed(a, textKey(" "), textKey("p"))
		clipAnswered(t, a, f, "", err)
		if got := a.Facts().Cur.Text().Buf.Text(); !inside(a).Status.Bad() || got != "ab\n" {
			t.Errorf("%v: status %q, text %q", err, inside(a).Status.Msg(), got)
		}
	}
	a, f := clipCore(t, "ab\n")
	pressed(a, textKey(" "), textKey("p"), textKey("d"))
	clipAnswered(t, a, f, "", event.NoClipboardError{})
	if got := a.Facts().Cur.Text().Buf.Text(); got == "ab\n" {
		t.Error("the key after the paste is lost")
	}
	if !inside(a).Status.Bad() {
		t.Errorf("the key after the paste hides the failure: status %q", inside(a).Status.Msg())
	}
	a, f = clipCore(t, "ab\n")
	pressed(a, textKey(" "), textKey("p"))
	clipAnswered(t, a, f, "", nil)
	if inside(a).Status.Bad() || inside(a).Status.Msg().String() == "" {
		t.Errorf("an empty clipboard: status %q", inside(a).Status.Msg())
	}
}

// When something else than the person moved the keyboard, neither the paste nor the keys after
// it go there.
func TestPasteClipboardElsewhere(t *testing.T) {
	for _, c := range []struct {
		name string
		move func(a *editor, other string)
	}{
		{name: "another file", move: func(a *editor, other string) {
			if r := ctlCall(a, ctl.Request{Cmd: "open", Path: other, Op: "", Line: "", Text: "", Stops: nil}); !r.OK {
				t.Fatalf("open: %+v", r)
			}
		}},
		{name: "the command line", move: func(a *editor, _ string) { inside(a).Cmd.Open(cmdline.GoTo, "") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, f := clipCore(t, "ab\n")
			other := filepath.Join(filepath.Dir(a.Facts().Cur.Text().Buf.Path), "b.txt")
			if err := os.WriteFile(other, []byte("uv\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			pressed(a, textKey(" "), textKey("p"), textKey("i"), textKey("c"))
			a.Apply(func() []event.Effect { c.move(a, other); return nil })
			clipAnswered(t, a, f, "XY", nil)
			for _, tab := range inside(a).Desk.All() {
				if got := tab.Buf.Text(); got != "ab\n" && got != "uv\n" {
					t.Errorf("%s has %q", tab.Buf.Path, got)
				}
			}
			if inside(a).Status.Msg().String() == "" {
				t.Error("nothing is told")
			}
			if pressKeys(a, "esc"); inside(a).Cmd.IsOpen() || inside(a).Status.Msg().String() != "" {
				t.Error("it still waits: a key is kept for after the paste")
			}
		})
	}
}
