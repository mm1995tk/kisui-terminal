package pasting_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pasting"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// clipboard is a UI that is asked to read the clipboard. The tests hand on its answers.
type clipboard struct {
	event.Port
	reads []int
}

func (c *clipboard) ReadClipboard(n int) { c.reads = append(c.reads, n) }

// pasted is what pastes in the files of a folder.
type pasted struct {
	opstest.Folder
	pasting.Pasting
	clip *clipboard
	wait *pasting.Wait
}

func open(t *testing.T, files map[string]string) pasted {
	t.Helper()
	f, clip, wait := opstest.Open(t, files), &clipboard{Port: event.PortOrNop(nil), reads: nil}, new(pasting.Wait)
	return pasted{Folder: f, clip: clip, wait: wait, Pasting: pasting.NewPasting(f.Desk, f.Keys, f.Status, clip, wait)}
}

// ends answers the last read with text.
func (x pasted) ends(t *testing.T, text string) {
	t.Helper()
	w, ok := x.wait.End(x.wait.Reads(), x.aim())
	if !ok || w.Dropped {
		t.Fatalf("waited %v, dropped %v", ok, w.Dropped)
	}
	x.Put(w, text)
}

// quiet has no question open.
type quiet struct{}

func (quiet) Leaving() bool { return false }
func (quiet) Asking() bool  { return false }

// aim is where what is typed goes, with nothing open.
func (x pasted) aim() route.Aim {
	line, box, pal := cmdline.New(), find.New(), palette.New()
	return route.Route{
		Ask: quiet{}, Trust: new(trust.State), Search: search.NewPanel(settings.Search{Include: nil, Exclude: nil}), Palette: &pal,
		Review: new(review.State), Proposals: new(proposal.State), Agent: new(agent.State), Line: &line, Find: &box, Regions: x.Regions,
		Desk: x.Desk, Keys: x.Keys,
	}.Aim()
}

func TestPasteGoesWhereItWasAskedFor(t *testing.T) {
	for want, asks := range map[string]func(x pasted) []event.Effect{
		"aXYb\n": func(x pasted) []event.Effect { return x.Beside(pasting.After) },
		"XYab\n": func(x pasted) []event.Effect { return x.Beside(pasting.Before) },
		"abXY\n": func(x pasted) []event.Effect {
			x.Desk.CurText().Buf.SetCursor(0, 2, false)
			return x.AtCursor(x.Desk.CurText())
		},
	} {
		x := open(t, map[string]string{"a.txt": "ab\n"})
		tab := x.Show(t, "a.txt")
		late := opstest.Only[event.StartTimer](t, asks(x)).Fire.(event.ClipboardRead)
		if !slices.Equal(x.clip.reads, []int{late.N}) || !errors.Is(late.Err, event.NoClipboardError{}) {
			t.Errorf("read %v, given up as %+v", x.clip.reads, late)
		}
		if x.ends(t, "XY"); tab.Buf.Text() != want {
			t.Errorf("%q, want %q", tab.Buf.Text(), want)
		}
	}
}

func TestPasteNeedsATextToEdit(t *testing.T) {
	x := open(t, nil)
	if effs := x.Beside(pasting.After); effs != nil || x.clip.reads != nil || x.wait.On() {
		t.Errorf("%#v, read %v", effs, x.clip.reads)
	}
}

func TestTextThatIsPasted(t *testing.T) {
	x := open(t, nil)
	x.AtCursor(nil)
	asked, _ := x.wait.End(1, x.aim())
	atCursor := asked.To // the place has no name outside: only Ctrl+V asks for it
	x.Keys.Keep("register")
	refused := errors.New("refused")
	for _, c := range []struct {
		text string
		err  error
		to   pasting.Target
		want string
		says string
		bad  bool
	}{
		{text: "a", err: nil, to: pasting.After, want: "a", says: "", bad: false},
		{text: "", err: nil, to: atCursor, want: "", says: dict.Current().ClipboardEmpty(), bad: false},
		{text: "", err: refused, to: pasting.After, want: "", says: "refused", bad: true},
		{text: "", err: refused, to: atCursor, want: "register", says: "refused", bad: true},
		{text: "", err: event.NoClipboardError{}, to: pasting.Field, want: "register", says: dict.Current().ClipboardUnreadable(), bad: true},
	} {
		x.Status.Clear()
		if got := x.Text(event.ClipboardRead{N: 1, Text: c.text, Err: c.err}, c.to); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
		x.Says(t, c.says, c.bad)
	}
}

func TestPastedTextIsTypedInInsertMode(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "\n"})
	tab := x.Show(t, "a.txt")
	if outs := x.Typed(tab, keys.Paste{Content: "x"}); outs != nil || tab.Dirty() {
		t.Errorf("in normal mode: %#v", outs)
	}
	x.Keys.StartInsert()
	if x.Typed(tab, keys.Paste{Content: "x"}); tab.Buf.Text() != "x\n" {
		t.Errorf("the text is %q", tab.Buf.Text())
	}
}

// ---- what waits ----

func TestOnlyTheLastReadIsWaitedFor(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "\n"})
	x.Show(t, "a.txt")
	if x.wait.Hold("key") {
		t.Error("a key is held with nothing to wait for")
	}
	x.InField(route.TakerFind)
	if _, ok := x.wait.End(0, x.aim()); ok || !x.wait.On() {
		t.Error("another answer ends the wait")
	}
	if !x.wait.Hold("a") || !x.wait.Hold("b") {
		t.Error("a key is not held")
	}
	x.wait.Then([]editkeys.Outcome{editkeys.Erased{}})
	w, ok := x.wait.End(1, x.aim())
	if !ok || w.To != pasting.Field || w.At != route.TakerFind || len(w.Rest) != 1 || !slices.Equal(w.Held, []any{"a", "b"}) {
		t.Errorf("%v, %+v", ok, w)
	}
	if _, ok = x.wait.End(1, x.aim()); ok || x.wait.On() {
		t.Error("the answer counts twice")
	}
	x.InField(route.TakerFind)
	if w, _ = x.wait.End(2, x.aim()); w.Rest != nil || w.Held != nil {
		t.Errorf("the next has what waited for the first: %+v", w)
	}
}

// Once the keyboard has moved, only the releases of the keys pressed before go on.
func TestPasteIsDroppedWhenTheKeyboardMoved(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "\n", "b.txt": "\n"})
	x.Show(t, "a.txt")
	x.Beside(pasting.After)
	x.wait.Aim(x.aim())
	released := event.KeyReleased{Key: keys.Key{Code: 'd', ShiftedCode: 0, BaseCode: 0, Text: "", Mod: keys.ModCtrl, Repeat: false}}
	x.wait.Hold("key")
	x.wait.Hold(released)
	x.wait.Then([]editkeys.Outcome{editkeys.Erased{}})
	x.Show(t, "b.txt")
	x.wait.Aim(x.aim()) // the place is that of the round that asked
	w, _ := x.wait.End(1, x.aim())
	if !w.Dropped || w.Rest != nil || !slices.Equal(w.Held, []any{released}) {
		t.Errorf("%+v", w)
	}
}

// What asks for the clipboard can still close, as the command line does: it is no move.
func TestPlaceIsKnownOnceTheRoundIsOver(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "\n"})
	x.Show(t, "a.txt")
	x.Regions.SetFocus(regions.FocusExplorer)
	x.Beside(pasting.After)
	x.Regions.SetFocus(regions.FocusEditor)
	x.wait.Aim(x.aim())
	if w, _ := x.wait.End(1, x.aim()); w.Dropped {
		t.Error("the paste is dropped")
	}
}
