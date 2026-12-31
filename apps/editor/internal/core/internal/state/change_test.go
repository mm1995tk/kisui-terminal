package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
)

// timersOf is the autosave timers in effs.
func timersOf(effs []event.Effect) []event.AutoSaveDue {
	var out []event.AutoSaveDue
	for _, e := range effs {
		if s, ok := e.(event.StartTimer); ok {
			if due, ok := s.Fire.(event.AutoSaveDue); ok {
				out = append(out, due)
			}
		}
	}
	return out
}

// However the text is changed, it is unsaved, one timer is started to save it as it
// is, one undo brings back the text before, and saving writes what is shown.
func TestEveryWayToChangeTheText(t *testing.T) {
	const before = "one\ntwo\n"
	lspEdit := lspdata.TextEdit{
		Range: lspdata.Range{
			Start: lspdata.Position{Line: 0, Character: 0},
			End:   lspdata.Position{Line: 0, Character: 3},
		},
		NewText: "ONE",
	}
	for _, c := range []struct {
		name   string
		mode   editkeys.Mode
		change func(a *State, t *desk.Tab) []event.Effect
		want   string
	}{
		{name: "a key", mode: editkeys.Insert, change: func(a *State, _ *desk.Tab) []event.Effect { return a.Update(textKey("x")) }, want: "xone\ntwo\n"},
		{name: "a paste", mode: editkeys.Insert, change: func(a *State, _ *desk.Tab) []event.Effect { return a.Update(keys.Paste{Content: "a\nb"}) }, want: "a\nbone\ntwo\n"},
		{name: "a command of the normal mode", mode: editkeys.Normal, change: func(a *State, _ *desk.Tab) []event.Effect { return a.Update(textKey("d")) }, want: "ne\ntwo\n"},
		{name: "the formatter", mode: editkeys.Normal, change: func(a *State, tb *desk.Tab) []event.Effect {
			return a.Update(event.LSPReply{Reply: language.Rewritten{Tab: tb, In: before, Out: "one\n\ntwo\n", Err: nil, Save: false}})
		}, want: "one\n\ntwo\n"},
		{name: "the language server", mode: editkeys.Normal, change: func(a *State, tb *desk.Tab) []event.Effect {
			return a.Update(event.LSPReply{Reply: language.Formatting{Tab: tb, Edits: []lspdata.TextEdit{lspEdit}, Save: false}})
		}, want: "ONE\ntwo\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newCoreWithText(t, before)
			a.settings.Config.Editor.AutoSave = true
			tb := a.desk.CurText()
			if c.mode == editkeys.Insert {
				a.editKeys.StartInsert()
			}
			effs := c.change(a, tb)
			got := tb.Buf.Text()
			if got != c.want {
				t.Fatalf("text = %q, want %q", got, c.want)
			}
			if !tb.Dirty() {
				t.Error("the change is not unsaved")
			}
			due := timersOf(effs)
			if len(due) != 1 || due[0].SaveDue != desk.Due(tb) {
				t.Fatalf("autosave timers = %+v, want one for version %d", due, tb.Buf.Version)
			}
			a.Update(due[0])
			if b, _ := os.ReadFile(tb.Buf.Path); string(b) != got || tb.Dirty() {
				t.Errorf("saved %q, unsaved %v; want %q", b, tb.Dirty(), got)
			}
			effs = a.Apply(func() []event.Effect { tb.Buf.Undo(); return nil })
			if tb.Buf.Text() != before || !tb.Dirty() || len(timersOf(effs)) != 1 {
				t.Errorf("after undo: %q, unsaved %v, %d timers", tb.Buf.Text(), tb.Dirty(), len(timersOf(effs)))
			}
		})
	}
}

// A file that changed on disk is shown as it is there: that is no change to save, and
// undo brings back the text before, which is one.
func TestReloadIsNoChangeToSave(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.settings.Config.Editor.AutoSave = true
	tb := a.desk.CurText()
	touchLater(t, tb.Buf.Path, "agent\n")
	effs := a.Update(event.WatchTick{})
	if tb.Buf.Text() != "agent\n" || tb.Dirty() || len(timersOf(effs)) != 0 {
		t.Errorf("reloaded: %q, unsaved %v, %d timers", tb.Buf.Text(), tb.Dirty(), len(timersOf(effs)))
	}
	effs = a.Apply(func() []event.Effect { tb.Buf.Undo(); return nil })
	if tb.Buf.Text() != "one\n" || !tb.Dirty() || len(timersOf(effs)) != 1 {
		t.Errorf("after undo: %q, unsaved %v, %d timers", tb.Buf.Text(), tb.Dirty(), len(timersOf(effs)))
	}
}

// :wq and :wqa end the editor only when the file was written, whatever the status line
// said before.
func TestQuitAfterSaving(t *testing.T) {
	for _, line := range []string{"wq", "wqa"} {
		dir := t.TempDir()
		file := filepath.Join(dir, "a.txt")
		if err := os.WriteFile(file, []byte("one\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		a, front := newTestCore(t, dir, file, 100, 30)
		pressKeys(a, "i", "x", "esc")
		tb := a.desk.CurText()
		tb.Buf.SetPath(filepath.Join(file, "under-a-file.txt")) // it cannot be written there
		a.ExecCommand(line)
		if front.exited || !a.status.Bad() || !tb.Dirty() {
			t.Errorf(":%s of a file that cannot be written: ended %v, error %v, unsaved %v", line, front.exited, a.status.Bad(), tb.Dirty())
		}
		tb.Buf.SetPath(file)
		a.ExecCommand(line)
		if b, _ := os.ReadFile(file); !front.exited || string(b) != "xone\n" {
			t.Errorf(":%s: ended %v, the file has %q", line, front.exited, b)
		}
	}

	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "a.png"))
	a, front := newTestCore(t, dir, filepath.Join(dir, "a.png"), 100, 30)
	a.ExecCommand("no-such-command") // an error of before, with nothing to save
	a.ExecCommand("wq")
	if !front.exited {
		t.Error(":wq on an image did not end the editor after an error of another command")
	}
}

// A command that saves and quits does not lose a changed text that has no file name: :wq
// asks for the name, also with "!", and :wqa says why it does not quit.
func TestQuitAfterSavingKeepsTheUnnamed(t *testing.T) {
	for _, c := range []struct {
		line string
		asks bool
	}{
		{line: "wq", asks: true},
		{line: "wq!", asks: true},
		{line: "x", asks: true},
		{line: "x!", asks: true},
		{line: "wqa", asks: false},
		{line: "xa", asks: false},
	} {
		dir := t.TempDir()
		file := filepath.Join(dir, "a.txt")
		if err := os.WriteFile(file, []byte("one\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		a, front := newTestCore(t, dir, file, 100, 30)
		tb := a.desk.CurText()
		tb.Buf.Insert("x")
		tb.Buf.SetPath("")
		a.ExecCommand(c.line)
		if front.exited || !tb.Dirty() || a.pal.Open() != c.asks || a.status.Bad() == c.asks {
			t.Errorf(":%s: ended %v, unsaved %v, asks for a name %v, error %v", c.line, front.exited, tb.Dirty(), a.pal.Open(), a.status.Bad())
		}
		if a.pal.Open() {
			pressKeys(a, "esc")
		}
		a.ExecCommand("w a.txt")
		a.ExecCommand(c.line)
		if b, _ := os.ReadFile(file); !front.exited || string(b) != "xone\n" {
			t.Errorf(":%s after it was named: ended %v, the file has %q", c.line, front.exited, b)
		}
	}
}
