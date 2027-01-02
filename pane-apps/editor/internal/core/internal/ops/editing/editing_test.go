package editing_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/editing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// edited is the modal editing in the files of a folder.
type edited struct {
	opstest.Folder
	editing.Editing
	cmd *cmdline.State
}

func open(t *testing.T, files map[string]string) edited {
	t.Helper()
	return openIn(t, files, false)
}

// openIn is open, in a terminal that tells of the release of a key or in one that does not.
func openIn(t *testing.T, files map[string]string, releases bool) edited {
	t.Helper()
	f := opstest.Open(t, files)
	link := agentlink.New(f.Root, true, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	cmd := cmdline.New()
	f.Keys.Bind(settings.Keys{Normal: nil, Insert: nil, Select: nil}, func(string) bool { return false })
	return edited{Folder: f, cmd: &cmd, Editing: editing.NewEditing(
		f.Keys, f.Desk, scene.NewTexts(f.Desk, &link, f.Regions.Sizes()), f.Status, f.Copies(), &cmd, f.Lang, releases,
	)}
}

// types gives the keys to the current text, up to the first that asks for a command of the
// rest of the editor.
func (x edited) types(ks ...keys.Key) (rest []editkeys.Outcome) {
	for _, k := range ks {
		tab := x.Desk.Cur()
		if _, _, rest = x.Did(tab, x.Keys.Key(k, x.Shown(tab))); len(rest) > 0 {
			return rest
		}
	}
	return nil
}

// text is the keys that type s.
func text(s string) []keys.Key {
	var ks []keys.Key
	for _, r := range s {
		ks = append(ks, keys.Key{Code: r, ShiftedCode: 0, BaseCode: 0, Text: string(r), Mod: 0, Repeat: false})
	}
	return ks
}

// press is the key code held with mod.
func press(code rune, mod keys.Mod) keys.Key {
	return keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: mod, Repeat: false}
}

// "." repeats an insert step by step, in the text that is shown then.
func TestDotRepeatsAnInsert(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "-\n"})
	b := x.Show(t, "a.txt").Buf
	x.types(text("iab")...)
	x.types(press(keys.KeyEscape, 0))
	x.types(text(".")...)
	if got := b.Text(); got != "aabb-\n" && got != "abab-\n" {
		t.Errorf("the text is %q", got)
	}
	if x.Keys.Mode() != editkeys.Normal {
		t.Errorf("the mode is %v", x.Keys.Mode())
	}
}

// A yank goes to the register and to the history, with its place, and not to the clipboard.
func TestYankIsKept(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\ntwo\n"})
	x.Show(t, "a.txt").Buf.SetCursor(1, 0, false)
	x.types(text("xy")...)
	all := x.History.All()
	if len(all) != 1 || all[0].Text != "two\n" || all[0].Path != x.At("a.txt") || all[0].Line != 2 {
		t.Errorf("the history is %+v", all)
	}
	if x.Keys.Register() != "two\n" || x.UI.Told != nil {
		t.Errorf("the register has %q, the UI is told %q", x.Keys.Register(), x.UI.Told)
	}
}

// What is done of the outcomes ends at the first that the rest of the editor does, which is
// given back with those after it.
func TestCommandsOfTheRestAreGivenBack(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	tab := x.Show(t, "a.txt")
	said := editkeys.Notice{Msg: msg.S("said"), Bad: false}
	for _, c := range []editkeys.Outcome{
		editkeys.Do{What: editkeys.Hover}, editkeys.Leaf{Name: "x"}, editkeys.Ex{Line: "w"}, editkeys.SpaceKey{Key: "f"},
	} {
		x.Status.Clear()
		after := editkeys.Notice{Msg: msg.S("after"), Bad: false}
		_, on, rest := x.Did(tab, []editkeys.Outcome{said, c, after})
		if on != tab || len(rest) != 2 || rest[0] != c {
			t.Errorf("%#v: on %v, the rest is %#v", c, on, rest)
		}
		x.Says(t, "said", false)
	}
}

func TestScrollingByHalfAPage(t *testing.T) {
	x := open(t, map[string]string{"a.txt": string(slices.Repeat([]byte("x\n"), 100))})
	x.Show(t, "a.txt")
	x.types(press('d', keys.ModCtrl))
	x.Shows(t, "a.txt", 13)
}

// While the terminal tells of the release, the scroll goes on by a line for each tick, and ends
// at the end of the text.
func TestScrollingWhileAKeyIsHeld(t *testing.T) {
	x := openIn(t, map[string]string{"a.txt": "1\n2"}, true)
	tab := x.Show(t, "a.txt")
	effs, _, _ := x.Did(tab, x.Keys.Key(press('d', keys.ModCtrl), x.Shown(tab)))
	tick := opstest.Only[event.StartTimer](t, effs).Fire.(event.HoldScrollTick)
	x.Shows(t, "a.txt", 1)
	if effs, _, _ = x.Did(tab, x.Keys.Tick(tick.Seq)); effs != nil || x.Keys.Scrolling() {
		t.Errorf("at the end: %#v, scrolling %v", effs, x.Keys.Scrolling())
	}
}

func TestSelectingMatchesOpensTheCommandLine(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	x.Did(x.Show(t, "a.txt"), []editkeys.Outcome{editkeys.Prompt{Kind: "sab"}})
	if !x.cmd.IsOpen() || x.cmd.Input().Value() != "ab" {
		t.Errorf("open %v with %q", x.cmd.IsOpen(), x.cmd.Input().Value())
	}
}

// The comment is that of the language of the file, or of the field that the text is of.
func TestToggleComment(t *testing.T) {
	x := open(t, map[string]string{"a.go": "x\n"})
	tab := x.Show(t, "a.go")
	editing.NewChange(x.Desk, nil).ToggleComment(tab)
	if got := tab.Buf.Text(); got != "// x\n" {
		t.Errorf("a file: %q", got)
	}
	editing.NewChange(x.Desk, nil).ToggleComment(tab)
	f := field.New("a.sql")
	editing.NewChange(x.Desk, &f).ToggleComment(tab)
	if got := tab.Buf.Text(); got != "-- x\n" {
		t.Errorf("a field: %q", got)
	}
	editing.NewChange(x.Desk, nil).ToggleComment(nil) // nothing is open
}

func TestChangeIsForTheTextThatCanBeEdited(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	editing.NewChange(x.Desk, nil).Edit(func(*buffer.Buffer) { t.Error("nothing is open") })
	tab := x.Show(t, "a.txt")
	editing.NewChange(x.Desk, nil).Edit(func(b *buffer.Buffer) { b.Insert("x") })
	if got := tab.Buf.Text(); got != "xone\n" {
		t.Errorf("the text is %q", got)
	}
}

// ---- the history of yanks ----

// yanked is the picker of the history of x, which lists it in pal.
func (x edited) yanked() (p editing.YankPicker, pal *ops.Palette) {
	pal = ops.NewPalette()
	return editing.NewYankPicker(x.History, x.Copies(), x.Keys, x.Desk, pal, x.Status, x.Root), pal
}

func TestPickingAYank(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\ntwo\n"})
	p, pal := x.yanked()
	if p.Pick(); pal.Open() {
		t.Error("an empty history is listed")
	}
	x.Says(t, dict.Current().YankNone(), false)

	b := x.Show(t, "a.txt").Buf
	x.types(text("xy")...)
	b.SetCursor(1, 0, false)
	x.types(text("xy")...)
	p.Pick()
	if rows := pal.Rows(); len(rows) != 2 || rows[0].Label.String() != "two" || rows[1].About.Path != "a.txt" || rows[1].About.Line != 1 {
		t.Fatalf("the rows are %+v", rows)
	}

	one := pal.Yanks().All()[1]
	for key, want := range map[string]string{"enter": "one\ntwo\none\n", "shift+enter": "one\none\ntwo\n"} {
		b.SetCursor(1, 0, false)
		on, _ := p.Picked(one, key)
		if on == nil || b.Text() != want || x.Keys.Register() != "one\n" {
			t.Errorf("%s: the text is %q, want %q", key, b.Text(), want)
		}
		b.Undo()
	}
	if x.UI.Told != nil || x.History.All()[0].Text != "two\n" {
		t.Errorf("pasting tells the UI %q, %+v is first", x.UI.Told, x.History.All()[0])
	}
	if on, _ := p.Picked(one, "ctrl+y"); on != nil || !slices.Equal(x.UI.Told, []string{"copy one\n"}) {
		t.Errorf("copying: on %v, the UI is told %q", on, x.UI.Told)
	}
}
