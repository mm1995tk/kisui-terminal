package desk_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// newDesk is a desk on a new folder with files in it, each holding its name, the first
// of them open.
func newDesk(t *testing.T, names ...string) (s *desk.State, paths []string) {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		p := filepath.Join(dir, n)
		write(t, p, n+"\n")
		paths = append(paths, p)
	}
	d := desk.New(desk.Place{Root: dir, Top: "", Single: false}, nil)
	open(t, &d, paths[0])
	return &d, paths
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// open is Open of a file that opens, and the end of the message that did it.
func open(t *testing.T, s *desk.State, path string) []desk.Outcome {
	t.Helper()
	outs, ok := s.Open(path)
	if !ok {
		t.Fatalf("%s is not opened: %v", path, outs)
	}
	s.Settle()
	return outs
}

func lend(t *testing.T, s *desk.State, path string) {
	t.Helper()
	if outs, ok := s.OpenTransient(path); !ok {
		t.Fatalf("%s is not opened: %v", path, outs)
	}
	s.Settle()
}

// names is the names of the open files, the current one in brackets and a transient
// one with a question mark.
func names(s *desk.State) string {
	out := ""
	for i, t := range s.All() {
		if i > 0 {
			out += " "
		}
		n := filepath.Base(t.Path())
		if t.Transient() {
			n += "?"
		}
		if t == s.CurTab() {
			n = "[" + n + "]"
		}
		out += n
	}
	return out
}

func want(t *testing.T, s *desk.State, open string) {
	t.Helper()
	if got := names(s); got != open {
		t.Fatalf("open: %s, want %s", got, open)
	}
}

// says reports whether outs has a line for the person with the sentence d.
func says(outs []desk.Outcome, d any) bool {
	for _, o := range outs {
		if n, ok := o.(desk.Notice); ok && dicttest.Is(n.Msg, d) {
			return true
		}
	}
	return false
}

func TestOpen(t *testing.T) {
	s, ps := newDesk(t, "a", "b")
	outs := open(t, s, ps[1])
	if len(outs) != 2 || outs[0] != (desk.Opened{Tab: s.CurTab()}) || outs[1] != (desk.Reveal{Path: ps[1]}) {
		t.Errorf("opening gave %v", outs)
	}
	if outs = open(t, s, ps[0]); len(outs) != 1 || outs[0] != (desk.Reveal{Path: ps[0]}) {
		t.Errorf("showing an open file gave %v", outs)
	}
	want(t, s, "[a] b")
	if outs, ok := s.Open(filepath.Dir(ps[0])); ok || len(outs) != 1 {
		t.Errorf("a folder: %v %v", outs, ok)
	}
	big := filepath.Join(filepath.Dir(ps[0]), "big")
	write(t, big, "")
	if err := os.Truncate(big, desk.MaxOpenSize+1); err != nil {
		t.Fatal(err)
	}
	if outs, ok := s.Open(big); ok || len(outs) != 1 {
		t.Errorf("a file too large: %v %v", outs, ok)
	}
	want(t, s, "[a] b")
}

// A file that is not UTF-8 is shown, and both opening it and typing in it say that it
// takes no edits.
func TestOpenNotUTF8(t *testing.T) {
	s, ps := newDesk(t, "a")
	sjis := filepath.Join(filepath.Dir(ps[0]), "sjis")
	write(t, sjis, "\x93\xfa\x96\x7b\n")
	outs := open(t, s, sjis)
	if n, ok := outs[len(outs)-1].(desk.Notice); !ok || !n.Bad || !dicttest.Is(n.Msg.String(), dict.Dict.BufferNotUTF8) {
		t.Errorf("opening gave %v", outs)
	}
	s.CurText().Buf.Insert("x")
	outs = s.TakeRefused()
	if len(outs) != 1 || !dicttest.Is(outs[0].(desk.Failed).Err.Error(), dict.Dict.BufferNotUTF8) {
		t.Errorf("typing gave %v", outs)
	}
	if _, found := s.Texts()[sjis]; found {
		t.Error("the project search is given its text")
	}
}

// The next transient tab takes the place of the previous one, which keeps its place
// among the tabs.
func TestTransientTabIsReplaced(t *testing.T) {
	s, ps := newDesk(t, "a", "b", "c", "d")
	lend(t, s, ps[1])
	want(t, s, "a [b?]")
	open(t, s, ps[2])
	lend(t, s, ps[3])
	want(t, s, "a [d?] c")
}

func TestTransientTabIsKept(t *testing.T) {
	s, ps := newDesk(t, "a", "b", "c", "d")
	lend(t, s, ps[1])
	s.CurText().Buf.Insert("x")
	s.Settle()
	want(t, s, "a [b]") // by an edit
	lend(t, s, ps[2])
	open(t, s, ps[2])
	want(t, s, "a b [c]") // by opening it
	lend(t, s, ps[1])
	want(t, s, "a [b] c") // one that is open stays as it is
	lend(t, s, ps[3])
	want(t, s, "a b c [d?]")
}

// touch has another process write text to path.
func touch(t *testing.T, path, text string) {
	t.Helper()
	write(t, path, text)
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
}

func TestFollowDisk(t *testing.T) {
	s, ps := newDesk(t, "a", "b")
	lend(t, s, ps[1])
	touch(t, ps[1], "outside\n")
	outs, reloaded := s.FollowDisk()
	s.Settle()
	if got := s.CurText().Buf.Text(); !reloaded || got != "outside\n" || !says(outs, dict.Dict.WatchReflected) {
		t.Fatalf("reloaded %v, text %q, said %v", reloaded, got, outs)
	}
	want(t, s, "a [b?]") // that is no edit

	s.CurText().Buf.Insert("mine ")
	touch(t, ps[1], "again\n")
	if outs, reloaded = s.FollowDisk(); reloaded || len(outs) != 1 || !outs[0].(desk.Notice).Bad {
		t.Errorf("over unsaved edits: reloaded %v, said %v", reloaded, outs)
	}
	if outs, _ = s.FollowDisk(); len(outs) != 0 {
		t.Errorf("said again: %v", outs)
	}
	if got := s.CurText().Buf.Text(); got != "mine outside\n" {
		t.Errorf("the edits are lost: %q", got)
	}
	if s.TakeDue(desk.Due(s.CurText())) != nil {
		t.Error("a save by itself would overwrite the other process")
	}
}

func TestTimeSaves(t *testing.T) {
	s, _ := newDesk(t, "a")
	if due := s.TimeSaves(); len(due) != 0 {
		t.Fatalf("nothing is edited: %v", due)
	}
	tab := s.CurText()
	tab.Buf.Insert("x")
	due := s.TimeSaves()
	if len(due) != 1 || due[0] != desk.Due(tab) || len(s.TimeSaves()) != 0 {
		t.Fatalf("one timer for one edit: %v", due)
	}
	s.PutOff(due[0])
	if again := s.TimeSaves(); len(again) != 1 || again[0] != due[0] {
		t.Errorf("a save put off comes again: %v", again)
	}
	if s.TakeDue(due[0]) != tab {
		t.Error("the save is not due")
	}
	tab.Buf.Insert("y")
	if s.TakeDue(due[0]) != nil {
		t.Error("the text changed since")
	}
	due = s.TimeSaves()
	s.Close(tab)
	if s.TakeDue(due[0]) != nil {
		t.Error("the tab is closed")
	}
}

func TestCloseAllBut(t *testing.T) {
	s, ps := newDesk(t, "a", "b", "c")
	open(t, s, ps[1])
	open(t, s, ps[2])
	s.All()[0].Buf.Insert("x")
	if n, but := s.Unsaved(nil), s.Unsaved(s.All()[0]); n != 1 || but != 0 {
		t.Errorf("unsaved: %d, but the first %d", n, but)
	}
	if outs := s.CloseAllBut(s.CurTab()); len(outs) != 2 {
		t.Errorf("closed: %v", outs)
	}
	want(t, s, "[c]")
	gone := s.CurTab()
	if outs := s.Close(gone); len(outs) != 1 || outs[0] != (desk.Closed{Tab: gone}) {
		t.Errorf("closed: %v", outs)
	}
	if outs := s.Close(gone); outs != nil || s.Cur() != nil {
		t.Errorf("closed again: %v", outs)
	}
}

func TestSplit(t *testing.T) {
	s, ps := newDesk(t, "a", "b", "c")
	if outs, ok := s.Split(desk.MinSplitW - 1); ok || !says(outs, dict.Dict.WindowNarrow) {
		t.Errorf("too narrow: %v %v", outs, ok)
	}
	open(t, s, ps[1])
	if outs, ok := s.Split(desk.MinSplitW); !ok || len(outs) != 1 || outs[0] != (desk.Turned{}) {
		t.Fatalf("split: %v %v", outs, ok)
	}
	s.Settle()
	if s.PaneSide() != 1 || s.CurTab().Path() != ps[0] || s.OtherTab().Path() != ps[1] {
		t.Fatalf("on side %d %s, beside it %v", s.PaneSide(), names(s), s.OtherTab().Path())
	}
	if outs, ok := s.Split(desk.MinSplitW); ok || !says(outs, dict.Dict.WindowAlready) {
		t.Errorf("split twice: %v %v", outs, ok)
	}
	*gitdiff.PartsForTest(s.Diff()).On = true
	if outs, ok := s.FocusSide(0); ok || s.SplitWanted() || !says(outs, dict.Dict.WindowNoDiff) {
		t.Errorf("in diff mode: %v %v", outs, ok)
	}
	s.Diff().Close()
	if _, ok := s.FocusSide(0); !ok || s.CurTab().Path() != ps[1] {
		t.Errorf("to the left: %v, %s", ok, names(s))
	}
	// the other pane's file is swapped in where the focus stays
	if outs, ok := s.OpenHere(ps[0]); !ok || s.PaneSide() != 0 || s.CurTab().Path() != ps[0] {
		t.Errorf("here: %v %v, side %d, %s", outs, ok, s.PaneSide(), names(s))
	}
	if s.Unsplit(true); s.IsSplit() || s.CurTab().Path() != ps[0] || len(s.All()) != 2 {
		t.Errorf("one pane: %s", names(s))
	}
	if outs := s.Unsplit(true); !says(outs, dict.Dict.WindowNoSplit) {
		t.Errorf("no split to close: %v", outs)
	}
}

func bare(*desk.Tab) desk.Hang {
	return desk.Hang{Rows: hang.Rows{Notes: nil, Bubble: hang.Bubble{After: 0, Rows: 0}}, Gen: 0}
}

func TestJumpSkipsFilesThatAreGone(t *testing.T) {
	s, ps := newDesk(t, "a", "gone", "b")
	s.MarkJump(s.Cur())
	open(t, s, ps[1])
	s.MarkJump(s.Cur())
	open(t, s, ps[2])
	s.CloseAllBut(s.CurTab())
	if err := os.Remove(ps[1]); err != nil {
		t.Fatal(err)
	}
	if outs, ok := s.Jump(s.Cur(), -1, bare); !ok || s.CurTab().Path() != ps[0] || !s.Follows() {
		t.Fatalf("back: %v %v, %s", outs, ok, names(s))
	}
	if outs, ok := s.Jump(s.Cur(), -1, bare); ok || !says(outs, dict.Dict.JumpNoBack) {
		t.Errorf("back from the oldest: %v %v", outs, ok)
	}
	if _, ok := s.Jump(s.Cur(), 1, bare); !ok || s.CurTab().Path() != ps[2] {
		t.Errorf("forward: %v, %s", ok, names(s))
	}
}

func TestMove(t *testing.T) {
	s, ps := newDesk(t, "a")
	dir := filepath.Dir(ps[0])
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(dir, "d", "x")
	write(t, in, "x\n")
	open(t, s, in)
	s.Move(filepath.Join(dir, "d"), filepath.Join(dir, "e"))
	s.Move(ps[0], filepath.Join(dir, "z"))
	if s.Tab(filepath.Join(dir, "e", "x")) == nil || s.Tab(filepath.Join(dir, "z")) == nil {
		t.Errorf("after the renames: %s", names(s))
	}
}

// An image can be the transient tab too, and the next transient tab, an image
// or a text, takes its place, unless it was opened.
func TestTransientImage(t *testing.T) {
	s, ps := newDesk(t, "a", "b", "c")
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	pic := filepath.Join(filepath.Dir(ps[0]), "p.png")
	write(t, pic, buf.String())
	lend(t, s, pic)
	if s.CurTab().Kind() != desk.TabImage || s.CurText() != nil {
		t.Fatalf("no image tab: %v", s.CurTab().Kind())
	}
	want(t, s, "a [p.png?]")
	lend(t, s, ps[1])
	want(t, s, "a [b?]")
	lend(t, s, pic)
	open(t, s, pic)
	lend(t, s, ps[2])
	want(t, s, "a p.png [c?]")
}

func TestRestart(t *testing.T) {
	s := desk.New(desk.Place{Root: t.TempDir(), Top: "", Single: true}, nil)
	s.Restart(buffer.New(), "a.go")
	first := s.Cur()
	if outs := s.Restart(buffer.New(), "a.go"); len(outs) != 2 || outs[0] != (desk.Closed{Tab: first}) || s.Cur() == first || len(s.All()) != 1 {
		t.Errorf("began again: %v", outs)
	}
}

func TestLockedTextRefuses(t *testing.T) {
	s, _ := newDesk(t, "a")
	s.Lock(true)
	s.CurText().Buf.Insert("x")
	if outs := s.TakeRefused(); len(outs) != 1 || s.CurText().Dirty() {
		t.Errorf("refused %v, edited %v", outs, s.CurText().Dirty())
	}
	if outs := s.TakeRefused(); outs != nil {
		t.Errorf("said again: %v", outs)
	}
	s.Lock(false)
	if s.CurText().Buf.Insert("x"); !s.CurText().Dirty() {
		t.Error("it still refuses")
	}
}

// The files written are given once, however often each was written; one that could not be
// written is not among them.
func TestTakeWritten(t *testing.T) {
	s, paths := newDesk(t, "a", "b")
	s.CurText().Buf.Insert("x") // it stays open when b is shown
	s.Open(paths[1])
	a, b := s.All()[0], s.All()[1]
	b.Buf.SetPath(filepath.Join(paths[0], "under-a-file"))
	if s.Save(a) != nil || s.Save(a) != nil || s.Save(b) == nil {
		t.Fatal("setup: a is written, b is not")
	}
	if ts := s.TakeWritten(); !slices.Equal(ts, []*desk.Tab{a}) {
		t.Errorf("written: %v, want a", ts)
	}
	if ts := s.TakeWritten(); len(ts) != 0 {
		t.Errorf("given again: %v", ts)
	}
}

// SaveAll writes the changed files that have a name, and stops at one that cannot be
// written.
func TestSaveAll(t *testing.T) {
	s, paths := newDesk(t, "a.txt", "b.txt", "c.txt", "d.txt")
	for _, p := range paths[1:] {
		open(t, s, p)
	}
	unnamed := desk.NewTab(buffer.New())
	s.Add(unnamed)
	all := s.All()
	for _, i := range []int{0, 2, 4} { // b.txt and d.txt are as they are on disk
		all[i].Buf.Insert("x")
	}
	saved, err := s.SaveAll()
	if err != nil || !slices.Equal(saved, []*desk.Tab{all[0], all[2]}) {
		t.Fatalf("saved %v, %v", saved, err)
	}
	if !slices.Equal(s.TakeWritten(), saved) || !unnamed.Dirty() || s.Unsaved(nil) != 1 {
		t.Errorf("%d unsaved after it", s.Unsaved(nil))
	}

	for _, i := range []int{0, 1, 2} {
		all[i].Buf.Insert("y")
	}
	if err := os.Remove(paths[1]); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(paths[1], 0o755); err != nil {
		t.Fatal(err)
	}
	saved, err = s.SaveAll()
	if err == nil || !slices.Equal(saved, []*desk.Tab{all[0]}) || !all[1].Dirty() || !all[2].Dirty() {
		t.Errorf("saved %v, %v", saved, err)
	}
}

// The texts are as they are in the editor, not on disk.
func TestTexts(t *testing.T) {
	s, paths := newDesk(t, "a.txt", "b.txt")
	s.CurText().Buf.Insert("x")
	if got := s.Texts(); len(got) != 1 || !slices.Equal(got[paths[0]], []string{"xa.txt", ""}) {
		t.Errorf("texts: %q", got)
	}
	if s.TextAt(paths[0]) != s.CurText() || s.TextAt(paths[1]) != nil || s.TextAt("") != nil {
		t.Error("the wrong text is at a path")
	}
}
