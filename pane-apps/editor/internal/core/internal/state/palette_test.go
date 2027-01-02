package state_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// fromPalette does the command called name, as choosing its row in the palette does.
func fromPalette(a *editor, name string) []event.Effect {
	inside(a).Pal.Show(a.Facts().Root, ">")
	inside(a).Pal.FitIn(inside(a).Regions.Sizes(), *inside(a).Commands)
	row := slices.IndexFunc(*inside(a).Commands, func(c palette.Command) bool { return c.Name.String() == name })
	return a.PressItem(view.PopupPalette, 0, row)
}

// In a list to choose a row from, Ctrl+J goes down and Ctrl+K goes up (the
// arrows stay); Ctrl+N and Ctrl+P do nothing there. A list in front takes
// Ctrl+K before the input's "delete to the end of the line".
func TestListRowKeysAreCtrlJK(t *testing.T) {
	ctrlJ, ctrlK := keys.Key{
		Code:        'j',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}, keys.Key{
		Code:        'k',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlN, ctrlP := keys.Key{
		Code:        'n',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}, keys.Key{
		Code:        'p',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	a := newCoreAt(t.TempDir(), "")
	inside(a).Pal.Pick(msg.S(""), []palette.Item{{
		Label:  msg.S(""),
		Detail: msg.S(""),
		About:  nil,
	}, {
		Label:  msg.S(""),
		Detail: msg.S(""),
		About:  nil,
	}, {
		Label:  msg.S(""),
		Detail: msg.S(""),
		About:  nil,
	}}, nil)
	inside(a).Pal.FitIn(inside(a).Regions.Sizes(), *inside(a).Commands)
	for _, c := range []struct {
		key  keys.Key
		want int
	}{{key: ctrlJ, want: 1}, {key: ctrlJ, want: 2}, {key: ctrlK, want: 1}, {key: keys.Key{
		Code:        keys.KeyDown,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}, want: 2}, {key: keys.Key{
		Code:        keys.KeyUp,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}, want: 1}, {key: ctrlN, want: 0}, {key: ctrlP, want: 0}} {
		a.HandleKey(c.key)
		if inside(a).Pal.Sel() != c.want {
			t.Fatalf("palette %v: Sel = %d, want %d", c.key, inside(a).Pal.Sel(), c.want)
		}
	}

	// The popup of the file shown, with the cursor on its word.
	inside(a).Pal.Close()
	f := filepath.Join(a.Facts().Root, "a.txt")
	os.WriteFile(f, []byte("x\n"), 0o644)
	inside(a).Files.Open(f)
	a.SetFocus(regions.FocusEditor)
	inside(a).EditKeys.StartInsert()
	a.HandleEvent(event.LSPReply{Reply: language.Completion{
		Buf:   a.Facts().Cur.Text().Buf,
		Start: buffer.Pos{Row: 0, Col: 0},
		Items: make([]lspdata.CompletionItem, 3),
	}})
	for _, c := range []struct {
		key  keys.Key
		want int
	}{{key: ctrlJ, want: 1}, {key: ctrlK, want: 0}, {key: ctrlN, want: 1}, {key: ctrlP, want: 0}} {
		a.HandleKey(c.key)
		if inside(a).LspUI.Completion().Sel() != c.want {
			t.Fatalf("completion %v: Sel = %d, want %d", c.key, inside(a).LspUI.Completion().Sel(), c.want)
		}
	}
}

// A text prompt (Palette.Ask) has no list, so Ctrl+K stays the input's
// "delete to the end of the line".
func TestPromptKeepsCtrlKEditing(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	inside(a).Pal.Ask(msg.S("name"), "foo bar", func(string) []event.Effect { return nil })
	inside(a).Pal.Input().SetCursor(3)
	a.HandleKey(keys.Key{
		Code:        'k',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if got := inside(a).Pal.Input().Value(); got != "foo" {
		t.Errorf("Ctrl+K in a prompt: %q, want %q", got, "foo")
	}
}

// What is entered in the palette is done: a file is shown, a ":" line and a
// command run, and a question answered.
func TestPaletteAnswersAreDone(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, "")
	enter := func(v string) {
		t.Helper()
		a.HandlePaste(keys.Paste{Content: v})
		pressKeys(a, "enter")
		if inside(a).Pal.Open() {
			t.Fatalf("%q left the palette open", v)
		}
	}

	inside(a).Pal.Show(a.Facts().Root, "")
	enter("a.txt")
	if tb := a.Facts().Cur.Text(); tb == nil || tb.Title() != "a.txt" || a.Facts().Focus != regions.FocusEditor {
		t.Fatalf("the file is not shown: %v, focus %v", tb, a.Facts().Focus)
	}

	inside(a).Pal.Show(a.Facts().Root, "")
	enter(":3")
	if got := a.Facts().Cur.Text().Buf.Cur.Row; got != 2 {
		t.Errorf("row %d after :3, want 2", got)
	}

	*inside(a).Commands = []palette.Command{
		{Name: msg.S("other"), Key: msg.S(""), Cmd: "", Ex: "4"},
		{Name: msg.S("wanted"), Key: msg.S(""), Cmd: "", Ex: "1"},
	}
	inside(a).Pal.Show(a.Facts().Root, ">")
	enter("want")
	if got := a.Facts().Cur.Text().Buf.Cur.Row; got != 0 {
		t.Errorf("row %d after the command that goes to line 1, want 0", got)
	}

	var got string
	inside(a).Pal.Ask(msg.S("name"), "", func(v string) []event.Effect { got = v; return nil })
	enter("new name")
	if got != "new name" {
		t.Errorf("answer %q", got)
	}
}

// Quick Open goes to the line and the column typed after the name, kept in the
// text, also in a file that is open already. Without them the cursor stays.
func TestQuickOpenAtALine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n日本語\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, "")
	for _, c := range []struct {
		typed string
		want  buffer.Pos
	}{
		{typed: "a.txt:2", want: buffer.Pos{Row: 1, Col: 0}},
		{typed: "a.txt:3:4", want: buffer.Pos{Row: 2, Col: 3}},
		{typed: "a.txt", want: buffer.Pos{Row: 2, Col: 3}},
		{typed: "a.txt:2:99", want: buffer.Pos{Row: 1, Col: 3}},
		{typed: "a.txt:0:2", want: buffer.Pos{Row: 1, Col: 3}},
		{typed: "a.txt:999", want: buffer.Pos{Row: 3, Col: 0}},
	} {
		inside(a).Pal.Show(dir, "")
		a.HandlePaste(keys.Paste{Content: c.typed})
		a.HandleKey(keys.Key{Code: keys.KeyEnter, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
		if tb := a.Facts().Cur.Text(); tb == nil || tb.Buf.Cur != c.want {
			t.Fatalf("%q: tab %v, want the cursor at %v", c.typed, tb, c.want)
		}
	}
	if n := len(inside(a).Desk.All()); n != 1 {
		t.Errorf("%d tabs", n)
	}
}

// The column asked for is also the one that moving up and down keeps.
func TestQuickOpenKeepsTheColumn(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n日本語です\nabcdefghijkl\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, "")
	inside(a).Pal.Show(dir, "")
	a.HandlePaste(keys.Paste{Content: "a.txt:2:4"})
	a.HandleKey(keys.Key{Code: keys.KeyEnter, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
	b := a.Facts().Cur.Text().Buf
	b.MoveCursor(buffer.Down, false)
	if want := (buffer.Pos{Row: 2, Col: 6}); b.Cur != want {
		t.Errorf("after moving down: %v, want %v", b.Cur, want)
	}
}
