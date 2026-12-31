package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// tourCall sends "tour" and returns the reply with the Effects of the request.
func tourCall(a *State, stops ...ctl.TourStop) (ctl.Response, []event.Effect) {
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
func tourApp(t *testing.T) (a *State, fa, fb string) {
	t.Helper()
	dir := t.TempDir()
	fa, fb = filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	os.WriteFile(fa, []byte(numbered(100)), 0o644)
	os.WriteFile(fb, []byte(numbered(10)), 0o644)
	a, _ = newTestCore(t, dir, fb, 100, 30)
	resized(a, 100, 30)
	a.regions.SetFocus(regions.FocusEditor)
	return a, fa, fb
}

// at checks that the tour shows stop i (0-based) of n at row of file.
func at(t *testing.T, a *State, i, n int, file string, row int) {
	t.Helper()
	if a.link.Agent().Tour() == nil || a.link.Agent().Tour().At != i || len(a.link.Agent().Tour().Stops) != n {
		t.Fatalf("tour = %+v, want stop %d of %d", a.link.Agent().Tour(), i, n)
	}
	tb := a.desk.CurText()
	if tb == nil || tb.Buf.Path != file || tb.Buf.Cur.Row != row {
		t.Fatalf("stop %d: cur = %v", i, tb)
	}
	if _, _, ok := a.link.Lit(tb); !ok {
		t.Errorf("stop %d: the lines are not lit", i)
	}
	if got := a.StatusOf().Tour; !dicttest.Is(got, dict.Dict.TourStatus) || got.String() != msg.T2(dict.Dict.TourStatus, i+1, n).String() {
		t.Errorf("stop %d: status = %v", i, got)
	}
	if a.link.Agent().Point().Cur().Title.String() != msg.T2(dict.Dict.TourTitle, i+1, n).String() {
		t.Errorf("stop %d: title = %v", i, a.link.Agent().Point().Cur().Title)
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
	if h := a.link.Agent().Point().Cur().Hint.String(); !dicttest.In(h, dict.Dict.TourKeyNext) || dicttest.In(h, dict.Dict.TourKeyPrev) || !dicttest.In(h, dict.Dict.TourKeyEnd) {
		t.Errorf("first stop hint = %s", h)
	}
	// p on the first stop does nothing (and does not paste)
	text := a.desk.CurText().Buf.Text()
	pressKeys(a, "p")
	at(t, a, 0, 3, fa, 49)
	if a.desk.CurText().Buf.Text() != text {
		t.Error("p pasted during the tour")
	}
	pressKeys(a, "n")
	at(t, a, 1, 3, fb, 2)
	if h := a.link.Agent().Point().Cur().Hint.String(); !dicttest.In(h, dict.Dict.TourKeyNext) || !dicttest.In(h, dict.Dict.TourKeyPrev) {
		t.Errorf("middle stop hint = %s", h)
	}
	// Esc closes the bubble only; the tour, the light and n stay, and n shows the bubble again
	pressKeys(a, "esc")
	if a.link.Agent().Tour() == nil || a.link.Agent().Point().Cur() == nil || a.link.Agent().Point().Cur().Bubble || !a.link.Agent().Point().Cur().Lit {
		t.Fatalf("Esc: tour=%v point=%+v", a.link.Agent().Tour(), a.link.Agent().Point().Cur())
	}
	pressKeys(a, "j") // another key goes on to the editor
	if a.desk.CurText().Buf.Cur.Row != 3 || a.link.Agent().Tour() == nil {
		t.Fatalf("j: row %d tour %v", a.desk.CurText().Buf.Cur.Row, a.link.Agent().Tour())
	}
	pressKeys(a, "n")
	at(t, a, 2, 3, fa, 9)
	if !a.link.Agent().Point().Cur().Bubble {
		t.Error("n did not show the bubble again")
	}
	if h := a.link.Agent().Point().Cur().Hint.String(); dicttest.In(h, dict.Dict.TourKeyNext) {
		t.Errorf("last stop hint = %s", h)
	}
	pressKeys(a, "p")
	at(t, a, 1, 3, fb, 2)
	pressKeys(a, "n", "n") // n on the last stop ends the tour
	if a.link.Agent().Tour() != nil || a.link.Agent().Point().Cur() != nil || !a.StatusOf().Tour.IsZero() {
		t.Fatalf("n on the last stop: tour=%v point=%v", a.link.Agent().Tour(), a.link.Agent().Point().Cur())
	}
	// n and p are the editor's again
	a.desk.CurText().Buf.SetCursor(0, 0, false)
	pressKeys(a, "y", "p")
	if a.desk.CurText().Buf.Text() == text {
		t.Error("p does not paste after the tour")
	}
}

func TestTourKeysAreTheEditorsOnlyInNormalMode(t *testing.T) {
	a, fa, _ := tourApp(t)
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fa, Line: "5", Text: ""}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	pressKeys(a, "v", "n", "q", "esc")
	if a.link.Agent().Tour() == nil || a.link.Agent().Tour().At != 0 {
		t.Fatalf("n and q in select mode: tour = %+v", a.link.Agent().Tour())
	}
	a.regions.SetFocus(regions.FocusExplorer)
	pressKeys(a, "q")
	if a.link.Agent().Tour() == nil {
		t.Error("q in the file tree ended the tour")
	}
	a.regions.SetFocus(regions.FocusEditor)
	pressKeys(a, "q")
	if a.link.Agent().Tour() != nil {
		t.Error("q in the editor did not end the tour")
	}
}

func TestTourKeyHelp(t *testing.T) {
	a, fa, _ := tourApp(t)
	tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fa, Line: "5", Text: ""}, ctl.TourStop{Path: fa, Line: "7", Text: ""})
	checkHelp(t, a, regions.AreaTour)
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
	if helpKeys(a) != nil || a.link.Agent().Tour().At != 1 {
		t.Fatalf("n with the list open: list %v at %d", helpKeys(a), a.link.Agent().Tour().At)
	}
	pressKeys(a, "n", "?")
	if !dicttest.Is(label("n"), dict.Dict.KeyTourEnd) || !dicttest.Is(label("p"), dict.Dict.KeyTourPrev) {
		t.Errorf("last stop: n=%q p=%q", label("n"), label("p"))
	}
	pressKeys(a, "esc", "q")
	if a.route().Area() == regions.AreaTour {
		t.Error("the tour has the keys after it ended")
	}
}

// Every stop is checked before anything changes: a stop that cannot be shown
// is an error that names it, and the tour that was running goes on.
func TestTourRefusesAStopThatIsNotThere(t *testing.T) {
	a, fa, fb := tourApp(t)
	if r, _ := tourCall(a, ctl.TourStop{Path: fb, Line: "2", Text: ""}, ctl.TourStop{Path: fb, Line: "4", Text: ""}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	pressKeys(a, "n")
	for _, c := range []struct {
		stops []ctl.TourStop
		want  string
	}{
		{stops: nil, want: dict.Current().ControlTourEmpty()},
		{stops: []ctl.TourStop{{Path: fa, Line: "1", Text: ""}, {Path: fa, Line: "102", Text: ""}}, want: dict.Current().ControlTourStop(2) + dict.Current().ControlPointOutside(102, "a.txt", 101)},
		{stops: []ctl.TourStop{{Path: fa, Line: "x", Text: ""}}, want: dict.Current().ControlTourStop(1) + dict.Current().ControlPointBadLine("x")},
		{stops: []ctl.TourStop{{Path: fa, Line: "1", Text: ""}, {Path: "a.txt", Line: "1", Text: ""}}, want: dict.Current().ControlTourStop(2) + dict.Current().ControlCantOpen() + "a.txt"},
		{stops: []ctl.TourStop{{Path: filepath.Join(filepath.Dir(fa), "nosuch"), Line: "1", Text: ""}}, want: dict.Current().ControlTourStop(1) + dict.Current().ControlPointNoFile("nosuch")},
	} {
		r, _ := tourCall(a, c.stops...)
		if r.OK || r.Error != c.want {
			t.Errorf("%v: %+v, want %q", c.stops, r, c.want)
		}
	}
	at(t, a, 1, 2, fb, 3)
	if len(a.desk.All()) != 1 {
		t.Errorf("a refused tour opened a tab: %d", len(a.desk.All()))
	}

	// a new tour replaces the one running
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "20", Text: "new"}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	at(t, a, 0, 1, fa, 19)
	if h := a.link.Agent().Point().Cur().Hint.String(); dicttest.In(h, dict.Dict.TourKeyNext) || dicttest.In(h, dict.Dict.TourKeyPrev) {
		t.Errorf("a tour of one stop: hint = %s", h)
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
	if a.link.Agent().Tour() == nil || a.link.Agent().Point().Cur().Path != fb {
		t.Fatalf("tour=%v point=%+v", a.link.Agent().Tour(), a.link.Agent().Point().Cur())
	}
	pressKeys(a, "esc", "q")
	if a.link.Agent().Tour() != nil || a.link.Agent().Point().Cur() == nil || !a.link.Agent().Point().Cur().Lit {
		t.Errorf("q: tour=%v point=%+v", a.link.Agent().Tour(), a.link.Agent().Point().Cur())
	}
}

// An image, a video or a PDF is not a stop: the tour is refused before
// anything opens, and the tour that was running goes on.
func TestTourRefusesAStopThatIsNotText(t *testing.T) {
	a, fa, fb := tourApp(t)
	if r, _ := tourCall(a, ctl.TourStop{Path: fb, Line: "2", Text: ""}, ctl.TourStop{Path: fb, Line: "4", Text: ""}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	dir := filepath.Dir(fa)
	for _, name := range []string{"pic.png", "clip.mp4", "doc.pdf"} {
		f := filepath.Join(dir, name)
		os.WriteFile(f, []byte("1\n2\n3\n"), 0o644) // lines enough to count
		r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "1", Text: ""}, ctl.TourStop{Path: f, Line: "2", Text: ""})
		if want := dict.Current().ControlTourStop(2) + dict.Current().ControlCantOpen() + name; r.OK || r.Error != want {
			t.Errorf("%s: %+v, want %q", name, r, want)
		}
		if r, _ := pointCall(a, f, "1", ""); r.OK {
			t.Errorf("point %s: %+v", name, r)
		}
	}
	at(t, a, 0, 2, fb, 1)
	if len(a.desk.All()) != 1 {
		t.Errorf("a refused stop opened a tab: %d", len(a.desk.All()))
	}
}

// A stop without text still has a bubble, with its heading and keys only: the
// bubble is where the person sees where the tour is and how to go on.
func TestTourStopWithoutTextHasABareBubble(t *testing.T) {
	a, fa, _ := tourApp(t)
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "50", Text: ""}, ctl.TourStop{Path: fa, Line: "60", Text: "x"}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	tb := a.desk.CurText()
	if s, e, ok := a.link.Bubble(tb); !ok || s != 49 || e != 49 {
		t.Fatalf("bubble = %d %d %v", s, e, ok)
	}
	p := popupNamed(t, a, view.PopupPoint)
	if len(popupText(t, p).Lines) != 0 || !dicttest.In(p.Title, dict.Dict.TourTitle) || p.Hint != " n next  q end " {
		t.Errorf("popup = %+v", p)
	}
	// Esc closes it as any bubble, and n / p show it again
	pressKeys(a, "esc")
	if a.link.Agent().Point().Cur().Bubble {
		t.Error("Esc did not close the bubble")
	}
	pressKeys(a, "n", "p")
	if !a.link.Agent().Point().Cur().Bubble {
		t.Error("p did not show the bubble again")
	}
	// shj point without text still has no bubble
	pointCall(a, fa, "3", "")
	if _, _, ok := a.link.Bubble(a.desk.CurText()); ok {
		t.Error("a pointing without text has a bubble")
	}
}

// The files cannot be edited during a tour, and the person is told why; the
// changes they had can be saved, and the end of the tour gives the keys back.
func TestFilesAreLockedDuringATour(t *testing.T) {
	a, fa, fb := tourApp(t)
	pressKeys(a, "i", "x") // still typing in b.txt when the tour comes
	typed := a.desk.CurText()
	if r, _ := tourCall(a, ctl.TourStop{Path: fa, Line: "3", Text: ""}, ctl.TourStop{Path: fb, Line: "2", Text: ""}); !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	if a.editKeys.Mode() != editkeys.Normal {
		t.Errorf("mode %v", a.editKeys.Mode())
	}
	refused := func(what string, b *buffer.Buffer, text string) {
		t.Helper()
		if got := a.status.Msg().String(); !a.status.Bad() || got != dict.Current().ReadOnlyInTour() {
			t.Errorf("%s: the status line says %q", what, got)
		}
		if b.Text() != text || a.editKeys.Mode() != editkeys.Normal {
			t.Errorf("%s: text changed: %v, mode %v", what, b.Text() != text, a.editKeys.Mode())
		}
	}
	b := a.desk.CurText().Buf
	text := b.Text()
	a.editKeys.Keep("kept")
	for _, key := range []string{"p", "P", "i", "d", "o", "u"} {
		a.status.Clear()
		pressKeys(a, key)
		refused(key, b, text)
	}
	at(t, a, 0, 2, fa, 2)

	a.status.Clear()
	a.language().PopupsDid([]lspui.Outcome{lspui.Edit{Files: lspdata.WorkspaceEdit{}}})
	refused("an edit of a language server", b, text)

	a.status.Clear()
	action := []lspui.Outcome{lspui.Edit{Files: nil}, lspui.Execute{Command: lspdata.Command{Title: "", Command: "x", Arguments: nil}}}
	if effs := a.language().PopupsDid(action); len(effs) != 0 {
		t.Error("the command of a code action runs without its edit")
	}
	refused("a code action", b, text)

	a.status.Clear()
	a.SearchWindow().Did([]search.Outcome{search.Replace{Files: nil}})
	refused("a replacement in the files", b, text)

	pressKeys(a, "n") // to b.txt, which has a change
	text = typed.Buf.Text()
	if _, err := a.saves().Save(); err != nil {
		t.Fatal(err)
	}
	if disk, _ := os.ReadFile(fb); a.desk.CurText() != typed || typed.Dirty() || string(disk) != text {
		t.Errorf("the change was not saved: %q", disk)
	}

	pressKeys(a, "q", "P")
	if typed.Buf.Text() == text {
		t.Error("P does not paste after the tour")
	}
}
