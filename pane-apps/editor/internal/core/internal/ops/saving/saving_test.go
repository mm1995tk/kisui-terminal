package saving_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/saving"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// What keeps the changes that are not saved (Saves, Leaving, Closing, Restarting) is tested
// here with only the parts that it is given: no State is made.

// endingUI is a UI that is told of the end of the editor.
type endingUI struct {
	told []string
	left []byte // what Restart was given
}

func (u *endingUI) TermClose()          { u.told = append(u.told, "close the terminal") }
func (u *endingUI) Exit()               { u.told = append(u.told, "exit") }
func (u *endingUI) Restart(left []byte) { u.left = left }

func (u *endingUI) ended() bool { return slices.Contains(u.told, "exit") }

// unsaved is files that are open with changes, with what saves them, and what ends the editor.
type unsaved struct {
	opstest.Folder
	saves  saving.Saves
	leave  saving.Leaving
	ui     *endingUI
	ask    *ask.State[func() []event.Effect]
	pal    *ops.Palette
	link   *agentlink.State
	editor *settings.Editor
}

// opened is the files names of a new folder, each with "one\n" on the disk and "x" typed
// before it. The last one is shown.
func opened(t *testing.T, names ...string) unsaved {
	t.Helper()
	files := make(map[string]string, len(names))
	for _, n := range names {
		files[n] = "one\n"
	}
	f := opstest.Open(t, files)
	var editor settings.Editor
	editor.AutoSave, editor.AutoSaveDelay = true, time.Second
	link := agentlink.New(f.Root, false, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	asked, pal, ui := new(ask.State[func() []event.Effect]), ops.NewPalette(), new(endingUI)
	saves := saving.NewSaves(f.Disk, pal, asked, &editor)
	for _, n := range names {
		f.Show(t, n).Buf.Insert("x")
	}
	return unsaved{
		Folder: f, saves: saves, leave: saving.NewLeaving(f.Desk, saves, asked, &link, f.Status, ui, false), ui: ui,
		ask: asked, pal: pal, link: &link, editor: &editor,
	}
}

// A copy of a file that is not UTF-8 would lose its characters too.
func TestSaveAsOfNotUTF8(t *testing.T) {
	o := opened(t, "a")
	sjis, other := filepath.Join(o.Root, "sjis"), filepath.Join(o.Root, "copy")
	if err := os.WriteFile(sjis, []byte("\x93\xfa\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab := o.Show(t, "sjis")
	o.saves.SaveTo(tab, other)
	if _, err := os.Stat(other); err == nil || tab.Path() != sjis || !o.Status.Bad() {
		t.Errorf("saved as %s: %v", tab.Path(), o.Status.Msg())
	}
}

// unnamed opens a text that has no file, with a change.
func (o unsaved) unnamed() *desk.Tab {
	tab := desk.NewTab(buffer.New())
	o.Desk.Add(tab)
	tab.Buf.Insert("new")
	return tab
}

// cannotWrite makes t a text whose file cannot be written.
func (o unsaved) cannotWrite(t *testing.T, tab *desk.Tab) {
	t.Helper()
	if err := os.WriteFile(o.At("file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tab.Buf.SetPath(filepath.Join(o.At("file"), "under-a-file.txt"))
}

// ---- leaving ----

func TestLeavingAsksAboutUnsavedChanges(t *testing.T) {
	for name, c := range map[string]struct {
		quit func(saving.Leaving) []event.Effect
		asks string
	}{
		"quit":     {quit: saving.Leaving.Quit, asks: dict.Current().QuitUnsaved(2)},
		"the pane": {quit: saving.Leaving.AskQuit, asks: dict.Current().CloseAsk(2)},
	} {
		o := opened(t, "a.txt", "b.txt")
		c.quit(o.leave)
		q := o.ask.Current()
		if q == nil || q.Prompt.String() != c.asks || o.ui.ended() {
			t.Fatalf("%s: asked %+v, ended %v", name, q, o.ui.ended())
		}
		if !o.ask.MayDiscard() {
			t.Errorf("%s: auto-save does not wait for the answer", name)
		}
		ops.AnswerKey(o.ask, "n")
		if o.ui.ended() || o.ask.Current() != nil || o.leave.Unsaved() != 2 || o.ask.MayDiscard() {
			t.Errorf("%s: n: ended %v, unsaved %d", name, o.ui.ended(), o.leave.Unsaved())
		}
		c.quit(o.leave)
		ops.AnswerKey(o.ask, "y")
		if want := []string{"close the terminal", "exit"}; !slices.Equal(o.ui.told, want) {
			t.Errorf("%s: y: the UI is told %q, want %q", name, o.ui.told, want)
		}
		if !o.ask.MayDiscard() {
			t.Errorf("%s: y: auto-save may still write what is discarded", name)
		}
		o.Holds(t, "a.txt", "one\n")
		o.Holds(t, "b.txt", "one\n")
	}
}

func TestLeavingWithNothingUnsaved(t *testing.T) {
	o := opened(t)
	if o.leave.Quit(); !o.ui.ended() || o.ask.Current() != nil {
		t.Errorf("no file: ended %v, asked %+v", o.ui.ended(), o.ask.Current())
	}
	o = opened(t, "a.txt")
	field := saving.NewLeaving(o.Desk, o.saves, o.ask, o.link, o.Status, o.ui, true) // the App that it is in has the text
	if field.Quit(); !o.ui.ended() || o.ask.Current() != nil {
		t.Errorf("a field: ended %v, asked %+v", o.ui.ended(), o.ask.Current())
	}
}

func TestLeaveCommands(t *testing.T) {
	const saved, kept = "xone\n", "one\n"
	for name, c := range map[string]struct {
		do     excmd.LeaveDo
		force  bool
		ended  bool
		a, b   string // the files; b.txt is shown
		reason string // why it does not end, "" when it does
	}{
		"q":   {do: excmd.Quit, force: false, ended: false, a: kept, b: kept, reason: dict.Current().ExQuitUnsaved(2)},
		"q!":  {do: excmd.Quit, force: true, ended: true, a: kept, b: kept, reason: ""},
		"wq":  {do: excmd.SaveQuit, force: false, ended: false, a: kept, b: saved, reason: dict.Current().ExMoreUnsaved(1)},
		"wq!": {do: excmd.SaveQuit, force: true, ended: true, a: kept, b: saved, reason: ""},
		"wqa": {do: excmd.SaveAllQuit, force: false, ended: true, a: saved, b: saved, reason: ""},
	} {
		t.Run(name, func(t *testing.T) {
			o := opened(t, "a.txt", "b.txt")
			o.leave.Command(excmd.Leave{Do: c.do, Force: c.force})
			if o.ui.ended() != c.ended {
				t.Errorf("ended %v, want %v", o.ui.ended(), c.ended)
			}
			if c.reason != "" {
				o.Says(t, c.reason, true)
			}
			o.Holds(t, "a.txt", c.a)
			o.Holds(t, "b.txt", c.b)
		})
	}
}

// A file that could not be written, and a text that has no name to be written under, keep
// the editor open, also when it is forced to end after saving.
func TestSavingAndLeavingKeepsWhatWasNotSaved(t *testing.T) {
	for name, c := range map[string]excmd.Leave{
		"wq":  {Do: excmd.SaveQuit, Force: false},
		"wq!": {Do: excmd.SaveQuit, Force: true},
		"wqa": {Do: excmd.SaveAllQuit, Force: false},
	} {
		o := opened(t, "a.txt")
		o.cannotWrite(t, o.Desk.CurText())
		if o.leave.Command(c); o.ui.ended() || !o.Status.Bad() || o.leave.Unsaved() != 1 {
			t.Errorf("%s: not written: ended %v, told %q, unsaved %d", name, o.ui.ended(), o.Status.Msg(), o.leave.Unsaved())
		}

		o = opened(t)
		o.unnamed()
		o.leave.Command(c)
		if o.ui.ended() || o.leave.Unsaved() != 1 {
			t.Errorf("%s: no name: ended %v, unsaved %d", name, o.ui.ended(), o.leave.Unsaved())
		}
		if c.Do == excmd.SaveAllQuit {
			o.Says(t, dict.Current().ExUnnamedUnsaved(1), true)
		} else if !o.pal.Open() {
			t.Errorf("%s: no name: the name is not asked for", name)
		}
	}
}

// What another command said before, and an image, which has nothing to save, keep no one.
func TestSavingAndLeavingWithNothingToSave(t *testing.T) {
	o := opened(t, "a.txt")
	tab, name := o.Desk.CurText(), o.At("a.txt")
	o.cannotWrite(t, tab)
	if o.leave.Command(excmd.Leave{Do: excmd.SaveQuit, Force: false}); o.ui.ended() {
		t.Fatal("ended with a text that was not written")
	}
	tab.Buf.SetPath(name)
	if o.leave.Command(excmd.Leave{Do: excmd.SaveQuit, Force: false}); !o.ui.ended() {
		t.Error("written at last, and yet it does not end")
	}
	o.Holds(t, "a.txt", "xone\n")

	o = opened(t)
	var png = []byte("\x89PNG\r\n\x1a\n")
	if err := os.WriteFile(o.At("a.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	o.Show(t, "a.png")
	o.Status.Fail(errors.New("of another command"))
	if o.leave.Command(excmd.Leave{Do: excmd.SaveQuit, Force: false}); !o.ui.ended() {
		t.Errorf("an image: it does not end, the status line says %q", o.Status.Msg())
	}
}

// ---- saving ----

func TestSaveAsksForTheNameOfAText(t *testing.T) {
	o := opened(t)
	tab := o.unnamed()
	if _, err := o.saves.Save(); err == nil || !tab.Dirty() || !o.pal.Open() {
		t.Fatalf("saved: %v, dirty %v, asked %v", err, tab.Dirty(), o.pal.Open())
	}
	o.pal.Answered("  ")
	if !tab.Dirty() || tab.Path() != "" {
		t.Errorf("a blank name: dirty %v, path %q", tab.Dirty(), tab.Path())
	}
	o.pal.Answered("new.txt")
	if tab.Dirty() || tab.Path() != o.At("new.txt") {
		t.Errorf("named: dirty %v, path %q", tab.Dirty(), tab.Path())
	}
	o.Holds(t, "new.txt", "new")
}

func TestReadOnlyTextGetsNoName(t *testing.T) {
	o := opened(t, "a.txt")
	tab := o.Desk.CurText()
	tab.Buf.ReadOnly = true
	o.saves.SaveAs()
	o.Says(t, dict.Current().BufferReadOnly(), true)
	o.Status.Clear()
	o.saves.SaveTo(tab, "b.txt")
	o.Says(t, dict.Current().BufferReadOnly(), true)
	if _, err := os.Stat(o.At("b.txt")); err == nil || o.pal.Open() || tab.Path() != o.At("a.txt") {
		t.Errorf("written: %v, asked %v, path %q", err == nil, o.pal.Open(), tab.Path())
	}
}

// due is the saves by themselves that effs wait for.
func due(t *testing.T, effs []event.Effect) []event.AutoSaveDue {
	t.Helper()
	var out []event.AutoSaveDue
	for _, e := range effs {
		timer, ok := e.(event.StartTimer)
		if !ok {
			t.Fatalf("not a timer: %#v", e)
		}
		out = append(out, timer.Fire.(event.AutoSaveDue))
	}
	return out
}

// While the person may discard the changes, auto-save writes nothing. It does once they have
// chosen to keep them.
func TestAutoSaveWaitsForTheAnswer(t *testing.T) {
	o := opened(t, "a.txt")
	first := due(t, o.saves.Schedule())
	if len(first) != 1 || len(o.saves.Schedule()) != 0 {
		t.Fatalf("%d timers for one change", len(first))
	}
	o.leave.Quit()
	o.saves.Due(first[0])
	o.Holds(t, "a.txt", "one\n")
	ops.AnswerKey(o.ask, "n")
	again := due(t, o.saves.Schedule())
	if len(again) != 1 {
		t.Fatalf("%d timers after the answer", len(again))
	}
	o.saves.Due(again[0])
	o.Holds(t, "a.txt", "xone\n")
}

func TestAutoSaveWritesOnlyWhatItWasTimedFor(t *testing.T) {
	o := opened(t, "a.txt")
	old := due(t, o.saves.Schedule())
	o.Desk.CurText().Buf.Insert("y")
	o.saves.Due(old[0]) // typed since: the next timer saves
	o.Holds(t, "a.txt", "one\n")

	timed := due(t, o.saves.Schedule())
	if err := os.WriteFile(o.At("a.txt"), []byte("by another program\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	o.saves.Due(timed[0])
	o.Holds(t, "a.txt", "by another program\n")

	o = opened(t)
	tab := o.unnamed()
	if effs := o.saves.Schedule(); len(effs) != 0 {
		t.Errorf("a text with no name is saved by itself: %#v", effs)
	}
	if o.saves.Due(event.AutoSaveDue{SaveDue: desk.Due(tab)}); !tab.Dirty() || tab.Path() != "" {
		t.Errorf("a text with no name was saved to %q", tab.Path())
	}
	o = opened(t, "a.txt")
	o.editor.AutoSave = false
	if effs := o.saves.Schedule(); len(effs) != 0 {
		t.Errorf("auto-save is off: %#v", effs)
	}
}

// ---- closing ----

// closing is what closes the files of o.
func (o unsaved) closing(single bool) saving.Closing {
	s := stage.Stage{Regions: new(regions.State), UI: event.PortOrNop(nil), Single: single}
	files := stage.NewFiles(s, o.Disk, new(editkeys.State), func(uint32) {})
	return saving.NewClosing(o.Desk, files, o.ask, o.leave, o.Root, single)
}

func TestClosingAsksAboutUnsavedChanges(t *testing.T) {
	o := opened(t, "a.txt", "b.txt")
	c, tabs := o.closing(false), o.Desk.All()
	c.Close(false)
	if q := o.ask.Current(); q == nil || q.Prompt.String() != dict.Current().CloseUnsaved("b.txt") || !o.ask.MayDiscard() {
		t.Fatalf("asked %+v", q)
	}
	ops.AnswerKey(o.ask, "n")
	if len(o.Desk.All()) != 2 {
		t.Error("n closes the file")
	}
	c.Close(false)
	o.Desk.Show(tabs[0]) // the answer is for the file that was asked about
	ops.AnswerKey(o.ask, "y")
	if left := o.Desk.All(); len(left) != 1 || left[0] != tabs[0] {
		t.Errorf("y leaves %d files", len(left))
	}
	o.Holds(t, "b.txt", "one\n")
}

func TestClosingManyIsRefused(t *testing.T) {
	o := opened(t, "a.txt", "b.txt")
	c := o.closing(false)
	c.CloseAllBut(nil, false)
	o.Says(t, dict.Current().CloseUnsavedMany(2), true)
	if len(o.Desk.All()) != 2 || !o.ask.MayDiscard() {
		t.Errorf("%d files are open, auto-save waits %v", len(o.Desk.All()), o.ask.MayDiscard())
	}
	if c.CloseAllBut(nil, true); len(o.Desk.All()) != 0 {
		t.Errorf("forced: %d files are open", len(o.Desk.All()))
	}
}

// Single-file mode ends with its file, and only once the changes may be lost.
func TestClosingTheFileOfSingleFileMode(t *testing.T) {
	o := opened(t, "a.txt")
	c := o.closing(true)
	if c.Close(false); o.ui.ended() {
		t.Fatal("ended before the answer")
	}
	if ops.AnswerKey(o.ask, "y"); !o.ui.ended() {
		t.Error("y does not end the editor")
	}
}

// ---- starting again ----

func TestRestartingLosesNothing(t *testing.T) {
	o := opened(t, "a.txt")
	var r review.State
	*review.PartsForTest(&r).Num = 7
	again := func(r *review.State) saving.Restarting {
		return saving.NewRestarting(o.leave, r, o.Status, o.ui, o.Desk, o.Tree, new(regions.State))
	}
	x := again(&r)
	x.Restart()
	o.Says(t, dict.Current().RestartUnsaved(1), true)
	if _, err := o.saves.Save(); err != nil {
		t.Fatal(err)
	}
	r.Compose(msg.S("a comment"), "not sent", nil, nil)
	x.Restart()
	o.Says(t, dict.Current().RestartUnsent(), true)
	if o.ui.ended() || o.ui.left != nil {
		t.Fatal("started again with something that is in no file")
	}
	if again(new(review.State)).Restart(); !o.ui.ended() || len(o.ui.left) == 0 {
		t.Errorf("ended %v, left %q", o.ui.ended(), o.ui.left)
	}
}
