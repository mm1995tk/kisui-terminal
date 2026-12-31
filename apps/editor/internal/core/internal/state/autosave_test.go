package state

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/filetree"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

func TestAutoSave(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	pressKeys(a, "i", "x")
	tb := a.desk.CurText()
	stale := event.AutoSaveDue{SaveDue: desk.Due(tb)}
	// a stale timer (buffer edited again afterwards) must not save
	pressKeys(a, "y")
	a.Update(stale)
	if b, _ := os.ReadFile(tb.Buf.Path); string(b) != "one\n" {
		t.Fatalf("stale timer saved: %q", b)
	}
	a.Update(event.AutoSaveDue{SaveDue: desk.Due(tb)})
	if b, _ := os.ReadFile(tb.Buf.Path); string(b) != "xyone\n" || tb.Buf.Dirty {
		t.Fatalf("not saved: %q", b)
	}
}

func TestAutoSaveSkipsUnnamed(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.desk.Add(desk.NewTab(buffer.New()))
	pressKeys(a, "i", "x")
	tb := a.desk.CurText()
	a.Update(event.AutoSaveDue{SaveDue: desk.Due(tb)})
	if !tb.Buf.Dirty || tb.Buf.Path != "" {
		t.Fatal("unnamed buffer must not be auto-saved")
	}
}

func TestNewRequiresName(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	n := len(a.desk.All())
	a.ExecCommand("new")
	if len(a.desk.All()) != n || !a.status.Bad() {
		t.Fatalf(":new without a name must fail: tabs=%d err=%v", len(a.desk.All()), a.status.Bad())
	}
	a.ExecCommand("new sub/foo.go")
	tb := a.desk.CurText()
	want := filepath.Join(a.root, "sub", "foo.go")
	if len(a.desk.All()) != n+1 || tb.Buf.Path != want {
		t.Fatalf("path = %q, want %q", tb.Buf.Path, want)
	}
	pressKeys(a, "i", "x")
	a.Update(event.AutoSaveDue{SaveDue: desk.Due(tb)})
	if b, _ := os.ReadFile(want); string(b) != "x" {
		t.Fatalf("not saved: %q", b)
	}
}

// While the person is asked about discarding the changes, auto-save does not
// write them: "discard" leaves the file as it was, however long the question
// was open.
func TestAutoSaveWaitsForQuestion(t *testing.T) {
	type question struct {
		ask           func(a *State)
		discard, keep []string // the keys that answer
	}
	press := func(ks ...string) func(a *State) {
		return func(a *State) {
			for _, k := range ks {
				if k == "ctrl+q" {
					a.Update(keys.Key{Code: 'q', Mod: keys.ModCtrl, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false})
					continue
				}
				pressKeys(a, k)
			}
		}
	}
	for name, q := range map[string]question{
		"closing the pane":           {ask: func(a *State) { a.Apply(a.Leaving().AskQuit) }, discard: []string{"y"}, keep: []string{"n"}},
		"Ctrl+Q":                     {ask: press("ctrl+q"), discard: []string{"y"}, keep: []string{"esc"}},
		"Space b d":                  {ask: press("space", "b", "d"), discard: []string{"y"}, keep: []string{"esc"}},
		"Space q q, then Space q Q":  {ask: press("space", "q", "q"), discard: []string{"space", "q", "Q"}, keep: []string{"esc"}},
		"Space b D, then each alone": {ask: press("space", "b", "D"), discard: []string{"space", "b", "d", "y"}, keep: []string{"esc"}},
	} {
		t.Run(name, func(t *testing.T) {
			edited := func() (a *State, tb *desk.Tab, onDisk func() string) {
				a = newCoreWithText(t, "one\n")
				pressKeys(a, "i", "x", "esc")
				tb = a.desk.CurText()
				path := tb.Buf.Path
				return a, tb, func() string { b, _ := os.ReadFile(path); return string(b) }
			}
			due := func(tb *desk.Tab) event.AutoSaveDue { return event.AutoSaveDue{SaveDue: desk.Due(tb)} }

			a, tb, onDisk := edited()
			q.ask(a)
			for _, k := range q.discard {
				a.Update(due(tb)) // before each key: the answer may take several
				press(k)(a)
			}
			a.Update(due(tb)) // the program may take a moment to end
			if got := onDisk(); got != "one\n" {
				t.Errorf("discarded, but the file has %q", got)
			}

			a, tb, onDisk = edited()
			q.ask(a)
			a.Update(due(tb))
			if got := onDisk(); got != "one\n" {
				t.Fatalf("saved while it is asked: %q", got)
			}
			pressKeys(a, q.keep...)
			if tb.Timed() != tb.Buf.Version {
				t.Fatal("no timer is started for the changes that are kept")
			}
			a.Update(due(tb))
			if got := onDisk(); got != "xone\n" || tb.Buf.Dirty {
				t.Errorf("kept, but the file has %q", got)
			}
		})
	}
}

// byOtherThanKeys are ways to change the status line without a key.
var byOtherThanKeys = map[string]func(a *State){
	"a paste": func(a *State) { a.Update(keys.Paste{Content: "p"}) },
	"shj exec": func(a *State) {
		a.Update(event.CtlCall{Req: ctl.Request{Cmd: "exec", Line: "tree", Op: "", Path: "", Text: "", Stops: nil}, Reply: nil})
	},
	"shj exec that is refused": func(a *State) {
		a.Update(event.CtlCall{Req: ctl.Request{Cmd: "exec", Line: "nosuch", Op: "", Path: "", Text: "", Stops: nil}, Reply: nil})
	},
	"the menu of the file tree": func(a *State) {
		a.Apply(func() []event.Effect {
			i := slices.IndexFunc(a.explorer.Flat(), func(n *explorer.Node) bool { return !n.IsDir() })
			return a.Tree().Do(i, shape.NodeID(a.root, a.explorer.Flat()[i]), filetree.NodeCopyName)
		})
	},
}

// A refusal that names the keys that discard is over once its message is gone,
// also when no key took it away: auto-save does not wait for what the screen does
// not say.
func TestAutoSaveAfterRefusalIsGone(t *testing.T) {
	for _, leaf := range [][]string{{"space", "q", "q"}, {"space", "b", "D"}} {
		for name, act := range byOtherThanKeys {
			t.Run(strings.Join(leaf, " ")+", then "+name, func(t *testing.T) {
				a := newCoreWithText(t, "one\n")
				pressKeys(a, "i", "x", "esc")
				tb := a.desk.CurText()
				due := event.AutoSaveDue{SaveDue: desk.Due(tb)}
				pressKeys(a, leaf...)
				if a.Update(due); !tb.Buf.Dirty {
					t.Fatal("saved while the message names the keys that discard")
				}
				act(a)
				if tb.Timed() != tb.Buf.Version {
					t.Fatal("no timer is started")
				}
				if a.Update(due); tb.Buf.Dirty {
					t.Error("not saved")
				}
			})
		}
	}
}

// A y/n question stays on the screen until y or n, so auto-save waits until then
// too, whatever else happens.
func TestAutoSaveWaitsUntilAnswered(t *testing.T) {
	for _, ask := range [][]string{{"ctrl+q"}, {"space", "b", "d"}} {
		for name, act := range byOtherThanKeys {
			t.Run(strings.Join(ask, " ")+", then "+name, func(t *testing.T) {
				a := newCoreWithText(t, "one\n")
				pressKeys(a, "i", "x", "esc")
				tb := a.desk.CurText()
				due := event.AutoSaveDue{SaveDue: desk.Due(tb)}
				pressKeys(a, ask...)
				act(a)
				a.Update(due)
				if a.ask.Current() == nil || !tb.Buf.Dirty {
					t.Fatalf("asked %v, unsaved %v", a.ask.Current(), tb.Buf.Dirty)
				}
				pressKeys(a, "n")
				if a.Update(due); tb.Buf.Dirty {
					t.Error("kept, but not saved")
				}
			})
		}
	}
}

// What refuses an agent (shj exec) does not hold auto-save back: nobody is
// choosing, though the status line says what was refused.
func TestAutoSaveGoesOnAfterAgentIsRefused(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	pressKeys(a, "i", "x", "esc")
	tb := a.desk.CurText()
	a.Update(event.CtlCall{Req: ctl.Request{Cmd: "exec", Line: "bca", Op: "", Path: "", Text: "", Stops: nil}, Reply: nil})
	if !dicttest.Is(a.status.Msg(), dict.Dict.CloseUnsavedMany) {
		t.Fatalf("the status line says %v", a.status.Msg())
	}
	if a.Update(event.AutoSaveDue{SaveDue: desk.Due(tb)}); tb.Buf.Dirty {
		t.Error("not saved")
	}
}

// An answer that comes before the timer leaves the timer as it is.
func TestAutoSaveAfterQuickAnswer(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	pressKeys(a, "i", "x", "esc")
	tb := a.desk.CurText()
	due := event.AutoSaveDue{SaveDue: desk.Due(tb)}
	a.Apply(a.Leaving().AskQuit)
	pressKeys(a, "n")
	if a.Update(due); tb.Buf.Dirty {
		t.Error("the timer that was running does not save")
	}
}

// Another question does not hold auto-save back: a file deleted with y must not
// come back with what was typed before.
func TestAutoSaveGoesOnWhileDeleting(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	pressKeys(a, "i", "x", "esc")
	tb := a.desk.CurText()
	due := event.AutoSaveDue{SaveDue: desk.Due(tb)}
	a.SetFocus(regions.FocusExplorer)
	a.explorer.Reveal(tb.Buf.Path)
	if pressKeys(a, "d"); !a.ask.Asking() {
		t.Fatal("deleting is not asked about")
	}
	a.Update(due)
	pressKeys(a, "y")
	a.Update(due) // when a timer was started again
	if _, err := os.Stat(tb.Buf.Path); err == nil {
		t.Error("the deleted file is back")
	}
}
