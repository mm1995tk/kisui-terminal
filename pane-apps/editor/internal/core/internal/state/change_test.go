package state_test

import (
	"os"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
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
		change func(a *editor, t *desk.Tab) []event.Effect
		want   string
	}{
		{name: "a key", mode: editkeys.Insert, change: func(a *editor, _ *desk.Tab) []event.Effect { return a.Update(textKey("x")) }, want: "xone\ntwo\n"},
		{name: "a paste", mode: editkeys.Insert, change: func(a *editor, _ *desk.Tab) []event.Effect { return a.Update(keys.Paste{Content: "a\nb"}) }, want: "a\nbone\ntwo\n"},
		{name: "a command of the normal mode", mode: editkeys.Normal, change: func(a *editor, _ *desk.Tab) []event.Effect { return a.Update(textKey("d")) }, want: "ne\ntwo\n"},
		{name: "the formatter", mode: editkeys.Normal, change: func(a *editor, tb *desk.Tab) []event.Effect {
			return a.Update(event.LSPReply{Reply: language.Rewritten{Tab: tb, In: before, Out: "one\n\ntwo\n", Err: nil, Save: false}})
		}, want: "one\n\ntwo\n"},
		{name: "the language server", mode: editkeys.Normal, change: func(a *editor, tb *desk.Tab) []event.Effect {
			return a.Update(event.LSPReply{Reply: language.Formatting{Tab: tb, Edits: []lspdata.TextEdit{lspEdit}, Save: false}})
		}, want: "ONE\ntwo\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newCoreWithText(t, before)
			inside(a).Cfg.Editor.AutoSave = true
			tb := a.Facts().Cur.Text()
			if c.mode == editkeys.Insert {
				inside(a).EditKeys.StartInsert()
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
	inside(a).Cfg.Editor.AutoSave = true
	tb := a.Facts().Cur.Text()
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
