package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// tourCall sends "tour" and returns the reply with the Effects of the request.
func tourCall(a *editor, stops ...ctl.TourStop) (ctl.Response, []event.Effect) {
	ch := make(chan agentlink.Answer, 1)
	effs := a.Update(event.CtlCall{Req: ctl.Request{
		Cmd:   "tour",
		Stops: stops,
		Op:    "",
		Path:  "",
		Line:  "",
		Text:  "",
	}, Reply: ch})
	for _, e := range effs {
		if rc, ok := e.(event.ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire(), effs
}

// tourApp is an editor with a.txt (100 lines) and b.txt (10 lines) open on
// b.txt, the keys in the editor, and the paths of the two files.
func tourApp(t *testing.T) (a *editor, fa, fb string) {
	t.Helper()
	dir := t.TempDir()
	fa, fb = filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	os.WriteFile(fa, []byte(numbered(100)), 0o644)
	os.WriteFile(fb, []byte(numbered(10)), 0o644)
	a, _ = newTestCore(t, dir, fb, 100, 30)
	resized(a, 100, 30)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	return a, fa, fb
}

// at checks that the tour shows stop i (0-based) of n at row of file.
func at(t *testing.T, a *editor, i, n int, file string, row int) {
	t.Helper()
	if inside(a).Agent.Tour() == nil || inside(a).Agent.Tour().At != i || len(inside(a).Agent.Tour().Stops) != n {
		t.Fatalf("tour = %+v, want stop %d of %d", inside(a).Agent.Tour(), i, n)
	}
	tb := a.Facts().Cur.Text()
	if tb == nil || tb.Buf.Path != file || tb.Buf.Cur.Row != row {
		t.Fatalf("stop %d: cur = %v", i, tb)
	}
	if _, _, ok := inside(a).Agent.Point().LitIn(tb.Path()); !ok {
		t.Errorf("stop %d: the lines are not lit", i)
	}
	if got := a.StatusOf().Tour; !dicttest.Is(got, dict.Dict.TourStatus) || got.String() != msg.T2(dict.Dict.TourStatus, i+1, n).String() {
		t.Errorf("stop %d: status = %v", i, got)
	}
	if inside(a).Agent.Point().Cur().Title.String() != msg.T2(dict.Dict.TourTitle, i+1, n).String() {
		t.Errorf("stop %d: title = %v", i, inside(a).Agent.Point().Cur().Title)
	}
}

func TestTourStepsThroughItsStops(t *testing.T) {
	a, fa, fb := tourApp(t)
	r, effs := tourCall(a,
		ctl.TourStop{Path: fa, Line: "50-52", Text: "one"},
		ctl.TourStop{Path: fb, Line: "3", Text: "two"},
		ctl.TourStop{Path: fa, Line: "10", Text: "three"})
	if !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	if _, ok := fadeTimer(effs); ok {
		t.Error("the light of a stop fades")
	}
	at(t, a, 0, 3, fa, 49)
	if h := inside(a).Agent.Point().Cur().Hint.String(); !dicttest.In(h, dict.Dict.TourKeyNext) || dicttest.In(h, dict.Dict.TourKeyPrev) || !dicttest.In(h, dict.Dict.TourKeyEnd) {
		t.Errorf("first stop hint = %s", h)
	}
	// p on the first stop does nothing (and does not paste)
	text := a.Facts().Cur.Text().Buf.Text()
	pressKeys(a, "p")
	at(t, a, 0, 3, fa, 49)
	if a.Facts().Cur.Text().Buf.Text() != text {
		t.Error("p pasted during the tour")
	}
	pressKeys(a, "n")
	at(t, a, 1, 3, fb, 2)
	if h := inside(a).Agent.Point().Cur().Hint.String(); !dicttest.In(h, dict.Dict.TourKeyNext) || !dicttest.In(h, dict.Dict.TourKeyPrev) {
		t.Errorf("middle stop hint = %s", h)
	}
	// Esc closes the bubble only; the tour, the light and n stay, and n shows the bubble again
	pressKeys(a, "esc")
	if inside(a).Agent.Tour() == nil || inside(a).Agent.Point().Cur() == nil || inside(a).Agent.Point().Cur().Bubble || !inside(a).Agent.Point().Cur().Lit {
		t.Fatalf("Esc: tour=%v point=%+v", inside(a).Agent.Tour(), inside(a).Agent.Point().Cur())
	}
	pressKeys(a, "j") // another key goes on to the editor
	if a.Facts().Cur.Text().Buf.Cur.Row != 3 || inside(a).Agent.Tour() == nil {
		t.Fatalf("j: row %d tour %v", a.Facts().Cur.Text().Buf.Cur.Row, inside(a).Agent.Tour())
	}
	pressKeys(a, "n")
	at(t, a, 2, 3, fa, 9)
	if !inside(a).Agent.Point().Cur().Bubble {
		t.Error("n did not show the bubble again")
	}
	if h := inside(a).Agent.Point().Cur().Hint.String(); dicttest.In(h, dict.Dict.TourKeyNext) {
		t.Errorf("last stop hint = %s", h)
	}
	pressKeys(a, "p")
	at(t, a, 1, 3, fb, 2)
	pressKeys(a, "n", "n") // n on the last stop ends the tour
	if inside(a).Agent.Tour() != nil || inside(a).Agent.Point().Cur() != nil || !a.StatusOf().Tour.IsZero() {
		t.Fatalf("n on the last stop: tour=%v point=%v", inside(a).Agent.Tour(), inside(a).Agent.Point().Cur())
	}
	// n and p are the editor's again
	a.Facts().Cur.Text().Buf.SetCursor(0, 0, false)
	pressKeys(a, "y", "p")
	if a.Facts().Cur.Text().Buf.Text() == text {
		t.Error("p does not paste after the tour")
	}
}

func TestTourKeysAreTheEditorsOnlyInNormalMode(t *testing.T) {
	a, fa, _ := tourApp(t)
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fa, Line: "5", Text: ""}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	pressKeys(a, "v", "n", "q", "esc")
	if inside(a).Agent.Tour() == nil || inside(a).Agent.Tour().At != 0 {
		t.Fatalf("n and q in select mode: tour = %+v", inside(a).Agent.Tour())
	}
	inside(a).Regions.SetFocus(regions.FocusExplorer)
	pressKeys(a, "q")
	if inside(a).Agent.Tour() == nil {
		t.Error("q in the file tree ended the tour")
	}
	inside(a).Regions.SetFocus(regions.FocusEditor)
	pressKeys(a, "q")
	if inside(a).Agent.Tour() != nil {
		t.Error("q in the editor did not end the tour")
	}
}

func TestTourKeyHelp(t *testing.T) {
	a, fa, _ := tourApp(t)
	tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fa, Line: "5", Text: ""}, ctl.TourStop{Path: fa, Line: "7", Text: ""})
	checkHelp(t, a, regions.AreaTour, agent.TourKeys.Items(inside(a).Agent))
	label := func(key string) msg.Msg {
		_, items, _ := a.KeyHelp()
		for _, it := range items {
			if it.Key == key {
				return msg.T(it.Label)
			}
		}
		return msg.S("")
	}
	pressKeys(a, "?")
	if !dicttest.Is(label("n"), dict.Dict.KeyTourNext) || !label("p").IsZero() || !dicttest.Is(label("q"), dict.Dict.KeyTourEnd) {
		t.Errorf("first stop: n=%q p=%q q=%q", label("n"), label("p"), label("q"))
	}
	pressKeys(a, "n") // closes the list and goes on
	if helpKeys(a) != nil || inside(a).Agent.Tour().At != 1 {
		t.Fatalf("n with the list open: list %v at %d", helpKeys(a), inside(a).Agent.Tour().At)
	}
	pressKeys(a, "n", "?")
	if !dicttest.Is(label("n"), dict.Dict.KeyTourEnd) || !dicttest.Is(label("p"), dict.Dict.KeyTourPrev) {
		t.Errorf("last stop: n=%q p=%q", label("n"), label("p"))
	}
	pressKeys(a, "esc", "q")
	if pressKeys(a, "?"); inside(a).Regions.Help() == regions.AreaTour {
		t.Error("the tour has the keys after it ended")
	}
}

// A pointing during a tour shows itself; the tour goes on, and ending it does
// not put out the pointing.
func TestPointDuringATour(t *testing.T) {
	a, fa, fb := tourApp(t)
	tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fa, Line: "5", Text: ""})
	if r, _ := pointCall(a, fb, "2", "look"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	if inside(a).Agent.Tour() == nil || inside(a).Agent.Point().Cur().Path != fb {
		t.Fatalf("tour=%v point=%+v", inside(a).Agent.Tour(), inside(a).Agent.Point().Cur())
	}
	pressKeys(a, "esc", "q")
	if inside(a).Agent.Tour() != nil || inside(a).Agent.Point().Cur() == nil || !inside(a).Agent.Point().Cur().Lit {
		t.Errorf("q: tour=%v point=%+v", inside(a).Agent.Tour(), inside(a).Agent.Point().Cur())
	}
}

// A stop without text still has a bubble, with its heading and keys only: the
// bubble is where the person sees where the tour is and how to go on.
func TestTourStopWithoutTextHasABareBubble(t *testing.T) {
	a, fa, _ := tourApp(t)
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "50", Text: ""}, ctl.TourStop{Path: fa, Line: "60", Text: "x"}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	tb := a.Facts().Cur.Text()
	if s, e, ok := bubbleIn(a, tb); !ok || s != 49 || e != 49 {
		t.Fatalf("bubble = %d %d %v", s, e, ok)
	}
	p := popupNamed(t, a, view.PopupPoint)
	if len(popupText(t, p).Lines) != 0 || !dicttest.In(p.Title, dict.Dict.TourTitle) || p.Hint != " n next  q end " {
		t.Errorf("popup = %+v", p)
	}
	// Esc closes it as any bubble, and n / p show it again
	pressKeys(a, "esc")
	if inside(a).Agent.Point().Cur().Bubble {
		t.Error("Esc did not close the bubble")
	}
	pressKeys(a, "n", "p")
	if !inside(a).Agent.Point().Cur().Bubble {
		t.Error("p did not show the bubble again")
	}
	// shj point without text still has no bubble
	pointCall(a, fa, "3", "")
	if _, _, ok := bubbleIn(a, a.Facts().Cur.Text()); ok {
		t.Error("a pointing without text has a bubble")
	}
}

// The files cannot be edited during a tour, and the person is told why; the
// changes they had can be saved, and the end of the tour gives the keys back.
func TestFilesAreLockedDuringATour(t *testing.T) {
	a, fa, fb := tourApp(t)
	pressKeys(a, "i", "x") // still typing in b.txt when the tour comes
	typed := a.Facts().Cur.Text()
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fb, Line: "2", Text: ""}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	if inside(a).EditKeys.Mode() != editkeys.Normal {
		t.Errorf("mode %v", inside(a).EditKeys.Mode())
	}
	refused := func(what string, b *buffer.Buffer, text string) {
		t.Helper()
		if got := inside(a).Status.Msg().String(); !inside(a).Status.Bad() || got != dict.Current().ReadOnlyInTour() {
			t.Errorf("%s: the status line says %q", what, got)
		}
		if b.Text() != text || inside(a).EditKeys.Mode() != editkeys.Normal {
			t.Errorf("%s: text changed: %v, mode %v", what, b.Text() != text, inside(a).EditKeys.Mode())
		}
	}
	b := a.Facts().Cur.Text().Buf
	text := b.Text()
	inside(a).EditKeys.Keep("kept")
	for _, key := range []string{"p", "P", "i", "d", "o", "u"} {
		inside(a).Status.Clear()
		pressKeys(a, key)
		refused(key, b, text)
	}
	at(t, a, 0, 2, fa, 2)

	inside(a).Status.Clear()
	start := lspdata.Position{Line: 0, Character: 0}
	a.HandleEvent(event.LspEventMsg(lsp.Event{
		Server: "s", Message: "", URI: "", Diagnostics: nil, Err: nil, Document: "", Resolved: nil,
		Edit: lspdata.WorkspaceEdit{lspdata.URI(fa): {{Range: lspdata.Range{Start: start, End: start}, NewText: "new "}}},
	}))
	refused("an edit of a language server", b, text)

	inside(a).Status.Clear()
	a.SearchWindow().Did([]search.Outcome{search.Replace{Files: nil}})
	refused("a replacement in the files", b, text)

	pressKeys(a, "n") // to b.txt, which has a change
	text = typed.Buf.Text()
	a.ExecCommand("w")
	if disk, _ := os.ReadFile(fb); a.Facts().Cur.Text() != typed || typed.Dirty() || string(disk) != text {
		t.Errorf("the change was not saved: %q", disk)
	}

	pressKeys(a, "q", "P")
	if typed.Buf.Text() == text {
		t.Error("P does not paste after the tour")
	}
}
