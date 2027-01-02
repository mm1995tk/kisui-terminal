package langserver_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/langserver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// served is what follows from the answers of the language servers in the files of a folder. No
// server runs: the tests hand it the answers.
type served struct {
	opstest.Folder
	langserver.Language
	hover   langserver.HoverPointer
	popup   *lspui.HoverPopup // what hover is the pointer on
	palette *ops.Palette
	tours   *agent.State
}

func open(t *testing.T, files map[string]string) served {
	t.Helper()
	f, tours, palette := opstest.Open(t, files), new(agent.State), ops.NewPalette()
	popup := f.Lang.Popups().Hover()
	copies, pages := langserver.NewHoverCopies(f.Copies(), f.UI, f.Status), ops.NewWebPages(f.UI, f.Status, f.Copies())
	return served{
		Folder: f, hover: langserver.NewHoverPointer(popup, copies, pages), popup: popup, palette: palette, tours: tours,
		Language: langserver.NewLanguage(
			f.Lang, f.Desk, f.Files, f.Disk, ops.NewCompletions(f.Desk, f.Keys, new(snippet.State)), palette, f.Status,
			stage.NewEdits(f.Files, tours, f.Root), copies, pages,
		),
	}
}

// at is the place of character on line of the file name, both from 0.
func (x served) at(name string, line, character int) lspdata.Location {
	p := lspdata.Position{Line: line, Character: character}
	return lspdata.Location{URI: lspdata.URI(x.At(name)), Range: lspdata.Range{Start: p, End: p}}
}

// inserts is the edit that puts text at the start of the file name.
func (x served) inserts(name, text string) lspdata.WorkspaceEdit {
	l := x.at(name, 0, 0)
	return lspdata.WorkspaceEdit{l.URI: {{Range: l.Range, NewText: text}}}
}

// ---- what the servers answer ----

func TestGoingToAPlace(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n", "b.txt": "x\n\tあtwo\n"})
	x.Show(t, "a.txt")
	x.Regions.SetFocus(regions.FocusExplorer)
	x.PopupsDid([]lspui.Outcome{lspui.Goto{To: x.at("b.txt", 1, 2)}})
	x.Shows(t, "b.txt", 1)
	if got := x.Desk.CurText().Buf.Cur.Col; got != 2 || x.Regions.Focus() != regions.FocusEditor {
		t.Errorf("the cursor is on column %d, the keys are in %v", got, x.Regions.Focus())
	}
}

func TestAcceptedCandidateIsPutIn(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "pri\n"})
	b := x.Show(t, "a.txt").Buf
	b.SetCursor(0, 3, false)
	x.PopupsDid([]lspui.Outcome{lspui.Insert{Start: buffer.Pos{Row: 0, Col: 0}, Text: "print", Snippet: false}})
	if got := b.Text(); got != "print\n" {
		t.Errorf("the text is %q", got)
	}
	x.PopupsDid([]lspui.Outcome{lspui.Insert{Start: buffer.Pos{Row: 0, Col: 0}, Text: "f(${1:x})", Snippet: true}})
	if got := b.Text(); got != "f(x)\n" || b.SelectedText() != "x" {
		t.Errorf("the text is %q with %q selected", got, b.SelectedText())
	}
}

// A row that is picked goes on with what it is for.
func TestPickedPlaceIsShown(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n", "b.txt": "two\nthree\n"})
	name := func(p string) string { return p }
	x.Did([]language.Outcome{language.Show{From: language.Server{}, Outs: lspui.Locations(
		msg.S("places"), []lspdata.Location{x.at("a.txt", 0, 0), x.at("b.txt", 1, 0)}, name,
		func(string, int) string { return "" },
	)}})
	if rows := x.palette.Rows(); !x.palette.Open() || len(rows) != 2 {
		t.Fatalf("the rows are %+v", rows)
	}
	x.palette.Picked(1)
	x.Shows(t, "b.txt", 1)
}

// The edits are made in the files, which are opened and not saved.
func TestEditsOfAServer(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	x.PopupsDid([]lspui.Outcome{lspui.Edit{Files: x.inserts("a.txt", "new ")}})
	if tab := x.Desk.CurText(); tab == nil || tab.Buf.Text() != "new one\n" || !tab.Dirty() {
		t.Errorf("the file is %+v", tab)
	}
	x.Holds(t, "a.txt", "one\n")
}

// A tour takes no edits, and what comes after an edit builds on it.
func TestTourRefusesTheEdits(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	x.tours.Begin(agent.NewTour([]agent.Pointer{agent.PointerTo(x.At("a.txt"), 0, 0)}))
	after := lspui.Notice{Msg: msg.S("after"), Bad: false}
	x.PopupsDid([]lspui.Outcome{lspui.Edit{Files: x.inserts("a.txt", "new ")}, after})
	x.Says(t, dict.Current().ReadOnlyInTour(), true)
	x.Status.Clear()
	x.PopupsDid([]lspui.Outcome{lspui.Execute{Command: lspdata.Command{Title: "", Command: "x", Arguments: nil}}, after})
	x.Says(t, dict.Current().ReadOnlyInTour(), true)
	if len(x.Desk.All()) != 0 {
		t.Error("the file is opened")
	}
}

// A file is saved after it was formatted only when it was formatted to be saved.
func TestFormattedToBeSaved(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	tab := x.Show(t, "a.txt")
	tab.Buf.Insert("x")
	x.Did([]language.Outcome{language.Formatted{Tab: tab, Save: false}})
	x.Says(t, dict.Current().Formatted(), false)
	x.Holds(t, "a.txt", "one\n")
	x.Did([]language.Outcome{language.Formatted{Tab: tab, Save: true}})
	x.Holds(t, "a.txt", "xone\n")
}

// A server may have a file shown, and a web page, but nothing else opened.
func TestShowingADocument(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	shows := func(uri string) { x.Did([]language.Outcome{language.ShowDocument{URI: uri}}) }
	shows(lspdata.URI(x.At("a.txt")))
	x.Shows(t, "a.txt", 0)
	shows("https://example.com/a")
	shows("vscode://x")
	if want := []string{"open https://example.com/a"}; !slices.Equal(x.UI.Told, want) {
		t.Errorf("the UI is told %q, want %q", x.UI.Told, want)
	}
	x.Says(t, dict.Current().OpenBadURL("vscode://x"), true)
}

func TestFailureIsTold(t *testing.T) {
	x := open(t, nil)
	x.Did([]language.Outcome{language.Failed{Err: errors.New("no server")}})
	x.Says(t, "no server", true)
}

// ---- what the person asks ----

func TestRenamingAsksForTheName(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "word\n"})
	if x.Rename(nil); x.palette.Open() {
		t.Error("asked with nothing open")
	}
	x.Rename(x.Show(t, "a.txt"))
	if got := x.palette.Input().Value(); !x.palette.Open() || got != "word" {
		t.Fatalf("asked %v with %q", x.palette.Open(), got)
	}
	for _, same := range []string{"word", " word ", ""} {
		if effs := x.palette.Answered(same); effs != nil || !x.Status.Msg().IsZero() {
			t.Errorf("%q: %#v, the status line says %q", same, effs, x.Status.Msg())
		}
	}
	if x.palette.Answered("other"); !x.Status.Bad() { // it goes on to the servers, of which there is none
		t.Errorf("a new name: the status line says %q", x.Status.Msg())
	}
}

func TestFormattingNeedsATextToEdit(t *testing.T) {
	x := open(t, nil)
	if effs := x.Command(excmd.Format); effs != nil || !x.Status.Msg().IsZero() {
		t.Errorf("%#v, the status line says %q", effs, x.Status.Msg())
	}
}

// ---- the hover popup ----

// hovering is x with a hover popup of two sections open.
func hovering(t *testing.T) served {
	t.Helper()
	x := open(t, nil)
	x.popup.Show("```go\nfunc f()\n```\nabout f", nil)
	x.popup.Fit(x.popup.View(40, 20))
	return x
}

// over is the pointer on the cell col of the row of the popup.
func over(row, col int, action, link string) langserver.OverHover {
	return langserver.OverHover{Shown: true, On: true, At: lspui.HoverPt{Row: row, Col: col}, Action: action, Link: link}
}

var (
	press   = ops.PointerAct{Press: true, Release: false, Left: true, Wheel: 0}
	release = ops.PointerAct{Press: false, Release: true, Left: true, Wheel: 0}
	wheel   = ops.PointerAct{Press: true, Release: false, Left: false, Wheel: 1}
)

func TestPressOnTheCopyIcon(t *testing.T) {
	x := hovering(t)
	effs, taken := x.hover.Point(press, over(0, 0, shape.PressHoverCopy+"0", ""))
	if !taken || !slices.Equal(x.UI.Told, []string{"copy func f()"}) {
		t.Errorf("taken %v, the UI is told %q", taken, x.UI.Told)
	}
	x.Says(t, dict.Current().CopiedHover(), false)
	if x.popup.Copied() != 0 {
		t.Errorf("section %d shows the copy", x.popup.Copied())
	}
	x.popup.CopiedFaded(opstest.Only[event.StartTimer](t, effs).Fire.(event.HoverCopiedFade).Copied)
	if x.popup.Copied() != -1 {
		t.Error("the icon does not go back")
	}
	if _, taken = x.hover.Point(release, over(0, 0, shape.PressHoverCopy+"0", "")); !taken || !x.popup.Open() {
		t.Errorf("the release: taken %v, open %v", taken, x.popup.Open())
	}
}

func TestPressOnAHeading(t *testing.T) {
	x := hovering(t)
	x.hover.Point(press, over(0, 0, shape.PressHoverSection+"1", ""))
	x.hover.Press(shape.PressHoverSection + "x")
	if got := x.popup.Focus(); got != 1 || x.UI.Told != nil {
		t.Errorf("section %d is the current one, the UI is told %q", got, x.UI.Told)
	}
}

// A drag copies what it covers. A press and a release on one cell open the link there.
func TestSelectingInThePopup(t *testing.T) {
	x := hovering(t)
	x.hover.Point(press, over(1, 0, "", "https://example.com/"))
	x.hover.Point(release, over(1, 3, "", "https://example.com/"))
	if want := []string{"copy func", "selection copied"}; !slices.Equal(x.UI.Told, want) {
		t.Errorf("a drag: the UI is told %q, want %q", x.UI.Told, want)
	}
	x.UI.Told = nil
	x.hover.Point(press, over(1, 0, "", "https://example.com/"))
	x.hover.Point(release, over(1, 0, "", "https://example.com/"))
	if want := []string{"open https://example.com/"}; !slices.Equal(x.UI.Told, want) {
		t.Errorf("a click: the UI is told %q, want %q", x.UI.Told, want)
	}
}

// A press while a selection is made is of another click: the release was lost.
func TestLostRelease(t *testing.T) {
	x := hovering(t)
	x.hover.Point(press, over(1, 0, "", ""))
	if _, taken := x.hover.Point(press, over(1, 2, "", "")); taken || x.popup.Selecting() {
		t.Errorf("taken %v, selecting %v", taken, x.popup.Selecting())
	}
	x.hover.Point(press, over(1, 0, "", ""))
	gone := over(1, 4, "", "")
	gone.Shown = false
	if _, taken := x.hover.Point(release, gone); !taken || x.popup.Selecting() || x.UI.Told != nil {
		t.Errorf("not shown: taken %v, selecting %v, told %q", taken, x.popup.Selecting(), x.UI.Told)
	}
}

func TestWheelScrollsThePopup(t *testing.T) {
	x := hovering(t)
	if _, taken := x.hover.Point(wheel, over(0, 0, "", "")); !taken || x.popup.Scroll() != 1 {
		t.Errorf("taken %v, scrolled to %d", taken, x.popup.Scroll())
	}
	x.popup.Close()
	if _, taken := x.hover.Point(wheel, over(0, 0, "", "")); taken {
		t.Error("a closed popup takes the wheel")
	}
}

// A restart opens every file again on the servers of its language.
func TestRestartOpensTheFilesAgain(t *testing.T) {
	x := open(t, map[string]string{"a.go": "package a\n", "b.txt": "b\n"})
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := settings.Load(x.Root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	x.Lang.Configure(cfg)
	var started []string
	language.ServersForTest(x.Lang).Launch = func(s *settings.Server, _ string, _ chan<- lsp.Event) (*lsp.Client, error) {
		started = append(started, s.Name)
		return nil, errors.New("it does not start")
	}
	x.Show(t, "a.go")
	x.Says(t, "it does not start", true)
	x.Show(t, "b.txt")
	x.Command(excmd.RestartLSP)
	if want := []string{"gopls", "gopls"}; !slices.Equal(started, want) {
		t.Errorf("started %v, want %v", started, want)
	}
	x.Says(t, dict.Current().ExLSPRestarted(), false)
}
