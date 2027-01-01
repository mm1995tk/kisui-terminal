package searching

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// searched is the project search of a folder.
type searched struct {
	opstest.Folder
	SearchWindow
	view  SearchView
	tours *agent.State
}

func open(t *testing.T, files map[string]string) searched {
	t.Helper()
	f, tours := opstest.Open(t, files), new(agent.State)
	panel := search.NewPanel(settings.Search{Include: nil, Exclude: nil})
	return searched{Folder: f, tours: tours, view: NewSearchView(panel, f.Desk, f.Regions.Sizes(), f.Root), SearchWindow: NewSearchWindow(
		panel, f.Desk, f.Files, f.Keys,
		stage.NewEdits(f.Files, tours, f.Root), f.Status, f.Root, false,
		settings.Search{Include: nil, Exclude: []string{"vendor/**"}},
	)}
}

// finds searches for the arguments of :grep or :replace, and takes what is found.
func (x searched) finds(t *testing.T, arg string, replace bool) {
	t.Helper()
	x.takes(t, x.OpenArgs(arg, replace))
}

// takes runs the search that effs ask for.
func (x searched) takes(t *testing.T, effs []event.Effect) {
	t.Helper()
	x.panel.Take(opstest.Only[event.RunSearch](t, effs).Run().(event.SearchDone).Found)
}

// press is the key code held with mod, given to the window.
func (x searched) press(code rune, mod keys.Mod) []event.Effect {
	return x.Take(keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: mod, Repeat: false})
}

func TestTypingWaitsBeforeItSearches(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n"})
	x.SearchWindow.Open(search.FQuery)
	first := opstest.Only[event.StartTimer](t, x.Take(keys.Paste{Content: "o"}))
	second := opstest.Only[event.StartTimer](t, x.Take(keys.Paste{Content: "ne"}))
	if effs := x.Did(x.panel.Settled(first.Fire.(event.SearchTick).Typed)); effs != nil {
		t.Errorf("typed since: %#v", effs)
	}
	x.takes(t, x.Did(x.panel.Settled(second.Fire.(event.SearchTick).Typed)))
	if n := len(x.panel.Res().Hits); n != 1 {
		t.Errorf("%d lines are found", n)
	}
}

// What is typed and not saved is searched, and what the settings leave out is not.
func TestSearchesTheTextsAsTheyAreNow(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n", "b.txt": "two\n", "vendor/c.txt": "two\n"})
	x.Show(t, "a.txt").Buf.Insert("two ")
	x.finds(t, "two", false)
	var found []string
	for _, h := range x.panel.Res().Hits {
		found = append(found, h.Path)
	}
	if want := []string{x.At("a.txt"), x.At("b.txt")}; !slices.Equal(found, want) {
		t.Errorf("found in %q, want %q", found, want)
	}
}

// The line that is chosen is shown with the match selected, which n goes on from; Ctrl+O goes
// back.
func TestChosenLineIsShown(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n", "b.txt": "x\nthe two\n"})
	x.Show(t, "a.txt")
	x.finds(t, "two", false)
	x.press(keys.KeyEnter, 0)
	x.Shows(t, "b.txt", 1)
	if got := x.Desk.CurText().Buf.SelectedText(); got != "two" || x.panel.Open() {
		t.Errorf("%q is selected, the window is open %v", got, x.panel.Open())
	}
	if s := x.Keys.Search(); s == nil || s.Cond != (match.Cond{Text: "two", Case: false, Word: false, Regex: false}) {
		t.Errorf("n looks for %+v", s)
	}
}

// The file may have become shorter since the line was found.
func TestChosenLineThatIsGone(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "1\n2\n3 two\n"})
	x.finds(t, "two", false)
	b := x.Show(t, "a.txt").Buf
	b.SelectRange(b.Cur, buffer.Pos{Row: 3, Col: 0})
	b.Insert("z")
	x.press(keys.KeyEnter, 0)
	x.Shows(t, "a.txt", 0)
}

// A replacement is an edit of the open text, which is not saved by it.
func TestReplacingEditsTheTexts(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one two\n", "b.txt": "two\n"})
	x.finds(t, "two => 2", true)
	x.press(keys.KeyEnter, keys.ModAlt)
	for name, want := range map[string]string{"a.txt": "one 2\n", "b.txt": "2\n"} {
		if tab := x.Desk.TextTab(x.At(name)); tab == nil || tab.Buf.Text() != want || !tab.Dirty() {
			t.Errorf("%s: %+v, want %q", name, tab, want)
		}
	}
	x.Holds(t, "a.txt", "one two\n")
}

func TestTourRefusesTheReplacement(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "two\n"})
	x.tours.Begin(agent.NewTour([]agent.Pointer{agent.PointerTo(x.At("a.txt"), 0, 0)}))
	x.finds(t, "two => 2", true)
	x.press(keys.KeyEnter, keys.ModAlt)
	x.Says(t, dict.Current().ReadOnlyInTour(), true)
	if len(x.Desk.All()) != 0 {
		t.Error("the file is opened")
	}
}

func TestSingleFileModeSearchesNoProject(t *testing.T) {
	x := open(t, nil)
	x.single = true
	x.SearchWindow.Open(search.FQuery)
	x.OpenArgs("two", false)
	if x.panel.Open() {
		t.Error("the window opens")
	}
}

// The preview beside the lines is of the open text, or of the file when it is not open.
func TestPreviewOfTheFoundLine(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "two\n", "b.txt": "two\n"})
	x.Show(t, "a.txt").Buf.Insert("typed ")
	x.finds(t, "two", false)
	for _, want := range []string{"typed two", "two"} {
		x.view.Fit()
		if lines := x.panel.View().Lines; len(lines) == 0 || string(lines[0]) != want {
			t.Errorf("the preview is %q, want %q", lines, want)
		}
		x.press(keys.KeyDown, 0)
	}
}

func TestPressingInTheWindow(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "two\ntwo\n"})
	if effs := x.Press(searchTogglesAt, 0); effs != nil || x.panel.CaseSens() {
		t.Error("a press in the closed window does something")
	}
	x.finds(t, "two", false)
	x.view.Fit()
	x.Press(searchTogglesAt, 1)
	x.Press(searchTogglesAt, 9)
	if !x.panel.Word() || x.panel.CaseSens() {
		t.Errorf("word %v, case %v", x.panel.Word(), x.panel.CaseSens())
	}
	x.Press(searchHitsAt, 1)
	if x.panel.Cursor() != 1 {
		t.Errorf("line %d is picked", x.panel.Cursor())
	}
}
