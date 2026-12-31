package saving

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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
	saves  Saves
	leave  Leaving
	status *statusline.State
	ui     *endingUI
}

// opened is the files names of a new folder, each with "one\n" on the disk and "x" typed
// before it. The last one is shown.
func opened(t *testing.T, names ...string) unsaved {
	t.Helper()
	root := t.TempDir()
	var cfg settings.Config
	cfg.Editor.AutoSave, cfg.Editor.AutoSaveDelay = true, time.Second
	d, lang := desk.New(desk.Place{Root: root, Top: "", Single: false}, nil), language.New(&cfg, root)
	t.Cleanup(lang.Stop)
	link := agentlink.New(root, false, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	status, asked, ui := new(statusline.State), new(ask.State[func() []event.Effect]), new(endingUI)
	disk := stage.Disk{
		Desk: &d, Servers: stage.Servers{Lang: &lang, Status: status, Single: false}, Tree: explorer.New(root), Status: status, Root: root,
	}
	saves := NewSaves(disk, ops.NewPalette(), asked, &cfg.Editor)
	o := unsaved{
		saves:  saves,
		leave:  NewLeaving(&d, saves, asked, &link, status, ui, false),
		status: status,
		ui:     ui,
	}
	for _, n := range names {
		path := filepath.Join(root, n)
		if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, ok := d.Open(path); !ok {
			t.Fatalf("%s is not shown", n)
		}
		d.CurText().Buf.Insert("x")
	}
	return o
}

// unnamed opens a text that has no file, with a change.
func (o unsaved) unnamed() *desk.Tab {
	tab := desk.NewTab(buffer.New())
	o.leave.desk.Add(tab)
	tab.Buf.Insert("new")
	return tab
}

func (o unsaved) at(name string) string { return filepath.Join(o.saves.disk.Root, name) }

// has fails unless the file name holds want.
func (o unsaved) has(t *testing.T, name, want string) {
	t.Helper()
	if b, err := os.ReadFile(o.at(name)); err != nil || string(b) != want {
		t.Errorf("%s holds %q (%v), want %q", name, b, err, want)
	}
}

// says fails unless the status line shows the error want.
func (o unsaved) says(t *testing.T, want string) {
	t.Helper()
	if got := o.status.Msg().String(); got != want || !o.status.Bad() {
		t.Errorf("the status line says %q (error %v), want the error %q", got, o.status.Bad(), want)
	}
}

// cannotWrite makes t a text whose file cannot be written.
func (o unsaved) cannotWrite(t *testing.T, tab *desk.Tab) {
	t.Helper()
	if err := os.WriteFile(o.at("file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tab.Buf.SetPath(filepath.Join(o.at("file"), "under-a-file.txt"))
}

// ---- leaving ----

func TestLeavingAsksAboutUnsavedChanges(t *testing.T) {
	for name, c := range map[string]struct {
		quit func(Leaving) []event.Effect
		asks string
	}{
		"quit":     {quit: Leaving.Quit, asks: dict.Current().QuitUnsaved(2)},
		"the pane": {quit: Leaving.AskQuit, asks: dict.Current().CloseAsk(2)},
	} {
		o := opened(t, "a.txt", "b.txt")
		c.quit(o.leave)
		q := o.leave.ask.Current()
		if q == nil || q.Prompt.String() != c.asks || o.ui.ended() {
			t.Fatalf("%s: asked %+v, ended %v", name, q, o.ui.ended())
		}
		if !o.leave.ask.MayDiscard() {
			t.Errorf("%s: auto-save does not wait for the answer", name)
		}
		ops.AnswerKey(o.leave.ask, "n")
		if o.ui.ended() || o.leave.ask.Current() != nil || o.leave.Unsaved() != 2 || o.leave.ask.MayDiscard() {
			t.Errorf("%s: n: ended %v, unsaved %d", name, o.ui.ended(), o.leave.Unsaved())
		}
		c.quit(o.leave)
		ops.AnswerKey(o.leave.ask, "y")
		if want := []string{"close the terminal", "exit"}; !slices.Equal(o.ui.told, want) {
			t.Errorf("%s: y: the UI is told %q, want %q", name, o.ui.told, want)
		}
		if !o.leave.ask.MayDiscard() {
			t.Errorf("%s: y: auto-save may still write what is discarded", name)
		}
		o.has(t, "a.txt", "one\n")
		o.has(t, "b.txt", "one\n")
	}
}

func TestLeavingWithNothingUnsaved(t *testing.T) {
	o := opened(t)
	if o.leave.Quit(); !o.ui.ended() || o.leave.ask.Current() != nil {
		t.Errorf("no file: ended %v, asked %+v", o.ui.ended(), o.leave.ask.Current())
	}
	o = opened(t, "a.txt")
	o.leave.field = true // the App that the field is in has the text
	if o.leave.Quit(); !o.ui.ended() || o.leave.ask.Current() != nil {
		t.Errorf("a field: ended %v, asked %+v", o.ui.ended(), o.leave.ask.Current())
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
				o.says(t, c.reason)
			}
			o.has(t, "a.txt", c.a)
			o.has(t, "b.txt", c.b)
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
		o.cannotWrite(t, o.leave.desk.CurText())
		if o.leave.Command(c); o.ui.ended() || !o.status.Bad() || o.leave.Unsaved() != 1 {
			t.Errorf("%s: not written: ended %v, told %q, unsaved %d", name, o.ui.ended(), o.status.Msg(), o.leave.Unsaved())
		}

		o = opened(t)
		o.unnamed()
		o.leave.Command(c)
		if o.ui.ended() || o.leave.Unsaved() != 1 {
			t.Errorf("%s: no name: ended %v, unsaved %d", name, o.ui.ended(), o.leave.Unsaved())
		}
		if c.Do == excmd.SaveAllQuit {
			o.says(t, dict.Current().ExUnnamedUnsaved(1))
		} else if !o.saves.pal.Open() {
			t.Errorf("%s: no name: the name is not asked for", name)
		}
	}
}

// ---- saving ----

func TestSaveAsksForTheNameOfAText(t *testing.T) {
	o := opened(t)
	tab := o.unnamed()
	if _, err := o.saves.Save(); err == nil || !tab.Dirty() || !o.saves.pal.Open() {
		t.Fatalf("saved: %v, dirty %v, asked %v", err, tab.Dirty(), o.saves.pal.Open())
	}
	o.saves.pal.Answered("  ")
	if !tab.Dirty() || tab.Path() != "" {
		t.Errorf("a blank name: dirty %v, path %q", tab.Dirty(), tab.Path())
	}
	o.saves.pal.Answered("new.txt")
	if tab.Dirty() || tab.Path() != o.at("new.txt") {
		t.Errorf("named: dirty %v, path %q", tab.Dirty(), tab.Path())
	}
	o.has(t, "new.txt", "new")
}

func TestReadOnlyTextGetsNoName(t *testing.T) {
	o := opened(t, "a.txt")
	tab := o.leave.desk.CurText()
	tab.Buf.ReadOnly = true
	o.saves.SaveAs()
	o.says(t, dict.Current().BufferReadOnly())
	o.status.Clear()
	o.saves.SaveTo(tab, "b.txt")
	o.says(t, dict.Current().BufferReadOnly())
	if _, err := os.Stat(o.at("b.txt")); err == nil || o.saves.pal.Open() || tab.Path() != o.at("a.txt") {
		t.Errorf("written: %v, asked %v, path %q", err == nil, o.saves.pal.Open(), tab.Path())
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
	o.has(t, "a.txt", "one\n")
	ops.AnswerKey(o.leave.ask, "n")
	again := due(t, o.saves.Schedule())
	if len(again) != 1 {
		t.Fatalf("%d timers after the answer", len(again))
	}
	o.saves.Due(again[0])
	o.has(t, "a.txt", "xone\n")
}

func TestAutoSaveWritesOnlyWhatItWasTimedFor(t *testing.T) {
	o := opened(t, "a.txt")
	old := due(t, o.saves.Schedule())
	o.leave.desk.CurText().Buf.Insert("y")
	o.saves.Due(old[0]) // typed since: the next timer saves
	o.has(t, "a.txt", "one\n")

	timed := due(t, o.saves.Schedule())
	if err := os.WriteFile(o.at("a.txt"), []byte("by another program\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	o.saves.Due(timed[0])
	o.has(t, "a.txt", "by another program\n")

	o = opened(t)
	o.unnamed()
	if effs := o.saves.Schedule(); len(effs) != 0 {
		t.Errorf("a text with no name is saved by itself: %#v", effs)
	}
	o = opened(t, "a.txt")
	o.saves.editor.AutoSave = false
	if effs := o.saves.Schedule(); len(effs) != 0 {
		t.Errorf("auto-save is off: %#v", effs)
	}
}

// ---- closing ----

// closing is what closes the files of o.
func (o unsaved) closing(single bool) Closing {
	s := stage.Stage{Regions: new(regions.State), UI: event.PortOrNop(nil), Single: single}
	files := stage.NewFiles(s, o.saves.disk, new(editkeys.State), func(uint32) {})
	return NewClosing(o.leave.desk, files, o.leave.ask, o.leave, o.saves.disk.Root, single)
}

func TestClosingAsksAboutUnsavedChanges(t *testing.T) {
	o := opened(t, "a.txt", "b.txt")
	c, tabs := o.closing(false), o.leave.desk.All()
	c.Close(false)
	if q := c.ask.Current(); q == nil || q.Prompt.String() != dict.Current().CloseUnsaved("b.txt") || !c.ask.MayDiscard() {
		t.Fatalf("asked %+v", q)
	}
	ops.AnswerKey(c.ask, "n")
	if len(o.leave.desk.All()) != 2 {
		t.Error("n closes the file")
	}
	c.Close(false)
	o.leave.desk.Show(tabs[0]) // the answer is for the file that was asked about
	ops.AnswerKey(c.ask, "y")
	if left := o.leave.desk.All(); len(left) != 1 || left[0] != tabs[0] {
		t.Errorf("y leaves %d files", len(left))
	}
	o.has(t, "b.txt", "one\n")
}

func TestClosingManyIsRefused(t *testing.T) {
	o := opened(t, "a.txt", "b.txt")
	c := o.closing(false)
	c.CloseAllBut(nil, false)
	o.says(t, dict.Current().CloseUnsavedMany(2))
	if len(o.leave.desk.All()) != 2 || !c.ask.MayDiscard() {
		t.Errorf("%d files are open, auto-save waits %v", len(o.leave.desk.All()), c.ask.MayDiscard())
	}
	if c.CloseAllBut(nil, true); len(o.leave.desk.All()) != 0 {
		t.Errorf("forced: %d files are open", len(o.leave.desk.All()))
	}
}

// Single-file mode ends with its file, and only once the changes may be lost.
func TestClosingTheFileOfSingleFileMode(t *testing.T) {
	o := opened(t, "a.txt")
	c := o.closing(true)
	if c.Close(false); o.ui.ended() {
		t.Fatal("ended before the answer")
	}
	if ops.AnswerKey(c.ask, "y"); !o.ui.ended() {
		t.Error("y does not end the editor")
	}
}

// ---- starting again ----

func TestRestartingLosesNothing(t *testing.T) {
	o := opened(t, "a.txt")
	var r review.State
	*review.PartsForTest(&r).Num = 7
	x := NewRestarting(
		o.leave, &r, o.status, o.ui,
		o.leave.desk, o.saves.disk.Tree, new(regions.State),
	)
	x.Restart()
	o.says(t, dict.Current().RestartUnsaved(1))
	if _, err := o.saves.Save(); err != nil {
		t.Fatal(err)
	}
	r.Compose(msg.S("a comment"), "not sent", nil, nil)
	x.Restart()
	o.says(t, dict.Current().RestartUnsent())
	if o.ui.ended() || o.ui.left != nil {
		t.Fatal("started again with something that is in no file")
	}
	x.review = new(review.State)
	if x.Restart(); !o.ui.ended() || len(o.ui.left) == 0 {
		t.Errorf("ended %v, left %q", o.ui.ended(), o.ui.left)
	}
}
