package pointing_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pointing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// pointed is what the pointer does in the files of a folder.
type pointed struct {
	opstest.Folder
	pointing.TextPointer
	pointing.PopupPointer
	pointing.SidePointer
	bar    pointing.SideBar
	review *review.State
	pal    *ops.Palette
	search *search.Panel
	trust  *trust.State
	left   int      // how many times the find box was left
	peeked []string // the files that a press on the tree shows
}

func open(t *testing.T, files map[string]string) *pointed {
	t.Helper()
	return openIn(t, files, true, false)
}

// openIn is open, with a hover that follows the pointer (the setting mouse-hover) or not, and
// covered by something that owns the keys or not.
func openIn(t *testing.T, files map[string]string, follows, covered bool) *pointed {
	t.Helper()
	f := opstest.Open(t, files)
	link := agentlink.New(f.Root, true, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	texts, pulls := scene.NewTexts(f.Desk, &link, f.Regions.Sizes()), pullreq.New(f.Root, worktree.Repo{Top: "", Branch: ""})
	bar, pal, trusted := pointing.NewSideBar(f.Regions, f.Desk.Diff(), f.Tree), ops.NewPalette(), new(trust.State)
	panel := search.NewPanel(settings.Search{Include: nil, Exclude: nil})
	x := new(pointed)
	*x = pointed{
		Folder:      f,
		TextPointer: pointing.NewTextPointer(f.Desk, texts, f.Keys, f.Stage, stage.NewDiffSides(f.Files, texts.Hang), &pulls, f.Lang, follows, covered),
		PopupPointer: pointing.NewPopupPointer(
			f.Lang.Popups(), pulls.Review(), func() { x.left++ }, pal, panel, trusted,
		),
		SidePointer: pointing.NewSidePointer(
			bar,
			func(outs []explorer.Outcome) []event.Effect { x.peek(outs); return nil },
			func([]gitdiff.Outcome) []event.Effect { return nil }, f.Stage,
		),
		bar: bar, review: pulls.Review(), pal: pal, search: panel, trust: trusted, left: 0, peeked: nil,
	}
	return x
}

// peek does what a press on the tree asks: it records the files to show.
func (x *pointed) peek(outs []explorer.Outcome) {
	for _, o := range outs {
		if o, ok := o.(explorer.Peek); ok {
			x.peeked = append(x.peeked, o.Path)
		}
	}
}

// ---- the text ----

func TestPressMovesTheCursorAndADragSelects(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one two\nthree\n"})
	b := x.Show(t, "a.txt").Buf
	x.Regions.SetFocus(regions.FocusExplorer)
	if !x.Press(false, 1, 2, false, false) || b.Cur != (buffer.Pos{Row: 1, Col: 2}) || x.Regions.Focus() != regions.FocusEditor {
		t.Errorf("the cursor is at %+v, the keys are in %v", b.Cur, x.Regions.Focus())
	}
	x.Press(false, 0, 0, false, false)
	if x.PointAt(0, 2, true); b.SelectedText() != "one" {
		t.Errorf("%q is selected", b.SelectedText())
	}
	if x.Press(false, 0, 5, false, true); b.SelectedText() != "two" {
		t.Errorf("%q is the word that was pressed", b.SelectedText())
	}
}

func TestPressNeedsAText(t *testing.T) {
	x := open(t, nil)
	if x.Press(false, 0, 0, false, false) || x.PointAt(0, 0, false) {
		t.Error("a press on no text begins a drag")
	}
}

// A hover opens for a pointer that rests on a word, only where a popup may open.
func TestHoverOfARestingPointer(t *testing.T) {
	for what, c := range map[string]struct {
		follows, covered bool
		keys             regions.Focus
		waits            bool
	}{
		"on a word":         {follows: true, covered: false, keys: regions.FocusEditor, waits: true},
		"the setting":       {follows: false, covered: false, keys: regions.FocusEditor, waits: false},
		"under a popup":     {follows: true, covered: true, keys: regions.FocusEditor, waits: false},
		"keys in the panel": {follows: true, covered: false, keys: regions.FocusTerminal, waits: false},
	} {
		x := openIn(t, map[string]string{"a.txt": "one\n"}, c.follows, c.covered)
		x.Show(t, "a.txt")
		x.Regions.SetFocus(c.keys)
		if effs := x.RestOnText(false, 0, 1); (len(effs) == 1) != c.waits {
			t.Errorf("%s: %#v", what, effs)
		}
	}
}

func TestPointerThatLeavesTheCardClosesIt(t *testing.T) {
	x := openIn(t, map[string]string{"a.txt": "one\n"}, true, true)
	x.Show(t, "a.txt")
	rest := pointing.Resting{Cell: lspui.ScreenPt{X: 0, Y: 0}, OnText: false, Base: false, Row: 0, Col: 0, OnHover: false, OnCard: true}
	x.review.OpenOnMark(new(prdata.Thread), "a.txt", true)
	if x.Rest(rest); x.review.Card() == nil {
		t.Error("the card closes under the pointer")
	}
	rest.OnCard = false
	if x.Rest(rest); x.review.Card() != nil {
		t.Error("the card stays")
	}
}

// ---- the popups ----

func pressed(wheel int) ops.PointerAct {
	return ops.PointerAct{Press: true, Release: false, Left: wheel == 0, Wheel: wheel}
}

func TestPopupThatOwnsThePointer(t *testing.T) {
	x := open(t, nil)
	if x.Owner() != "" {
		t.Errorf("%q owns the pointer", x.Owner())
	}
	x.pal.State.Ask(msg.S("?"), "")
	x.search.Show(search.FQuery)
	if x.PointOwner(pressed(0), true); x.Owner() != view.PopupSearch {
		t.Errorf("after a press on the search window: %q", x.Owner())
	}
	if x.PointOwner(pressed(0), false); x.Owner() != view.PopupPalette {
		t.Errorf("after a press outside the search window: %q", x.Owner())
	}
	if x.PointOwner(pressed(0), true); x.Owner() != "" {
		t.Errorf("after a press on the palette: %q", x.Owner())
	}
	x.trust.AskForPR()
	if x.PointOwner(pressed(0), false); x.Owner() != view.PopupTrust {
		t.Errorf("a press answers the question of the trust: %q", x.Owner())
	}
}

func TestPressOutsideTheCardClosesIt(t *testing.T) {
	x := open(t, nil)
	x.review.OpenCard(new(prdata.Thread), "a.txt")
	if !x.Point(pressed(0), true) || x.review.Card() == nil {
		t.Error("a press on the card is not for it")
	}
	if x.Point(pressed(1), false) || x.review.Card() == nil {
		t.Error("the wheel beside the card closes it")
	}
	if x.Point(pressed(0), false) || x.review.Card() != nil {
		t.Error("a press beside the card leaves it open")
	}
}

func TestPressElsewhereLeavesTheFindBox(t *testing.T) {
	x := open(t, nil)
	x.review.OpenCard(new(prdata.Thread), "a.txt")
	if x.Dismiss(view.PopupFind); x.left != 1 || x.review.Card() != nil {
		t.Errorf("the box was left %d times, the card is %v", x.left, x.review.Card())
	}
}

// ---- the side bar ----

func TestPressOnTheTree(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "", "b.txt": ""})
	x.PressNode(shape.TreeFiles, 1, false)
	x.Click(1, false) // below the heading: the first file
	x.PressNode(shape.TreeFiles, 9, false)
	if !slices.Equal(x.peeked, []string{x.At("b.txt"), x.At("a.txt")}) {
		t.Errorf("shown: %q", x.peeked)
	}
}

func TestListOfChangesTakesRoomFromTheTree(t *testing.T) {
	x := open(t, map[string]string{"a.txt": ""})
	bar := x.bar
	if bar.TreeH() != bar.BodyH() {
		t.Errorf("the tree has %d of %d rows", bar.TreeH(), bar.BodyH())
	}
	x.Desk.Diff().Toggle()
	if bar.TreeH() >= bar.BodyH() {
		t.Errorf("in diff mode the tree has %d of %d rows", bar.TreeH(), bar.BodyH())
	}
	if x.Click(bar.TreeH(), false); x.Regions.Focus() != regions.FocusChanges {
		t.Errorf("after a press on its heading the keys are in %v", x.Regions.Focus())
	}
}

// ---- the scrolls ----

// The wheel stops with the last row on the bottom row.
func TestWheelStopsAtTheLastRow(t *testing.T) {
	x := open(t, map[string]string{"a.txt": strings.Repeat("line\n", 100)})
	tab := x.Show(t, "a.txt")
	link := agentlink.New(x.Root, true, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	s := pointing.NewScroll(x.Desk, scene.NewTexts(x.Desk, &link, x.Regions.Sizes()))
	s.Wheel(1000)
	if got, want := s.Top(tab), len(tab.Buf.Lines)-x.Regions.Sizes().EditRows; got != want {
		t.Errorf("the top row is %d, want %d", got, want)
	}
	if s.To(tab, 7, 2); s.Top(tab) != 7 || tab.Buf.ScrollCol != 2 {
		t.Errorf("scrolled to %d, %d", s.Top(tab), tab.Buf.ScrollCol)
	}
}
