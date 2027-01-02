package scene_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
)

// caretOn is the caret of an editor that shows f.txt, with the keys in the region on.
func caretOn(t *testing.T, on regions.Focus) scene.Caret {
	t.Helper()
	x, _ := shown(t, "one\n")
	r, pal, line, box := regions.Start(on), palette.New(), cmdline.New(), find.New()
	r.Resize(sizes())
	r.LaidOut(frame.Layout{SideShown: true, TermShown: false, ResizeMode: false, TermInPane: false, ExplorerShare: 0})
	return scene.Caret{
		Taker: route.TakerNone, Regions: &r, Search: search.NewPanel(settings.Search{Include: nil, Exclude: nil}),
		Side: scene.Side{
			Desk: x.desk, Tree: explorer.New(x.desk.Top()), Pulls: nil, Link: nil, Root: x.desk.Top(), TreeRows: 20, OnTree: true, OnChanges: false,
		},
		Palette: &pal, PaletteW: 60, Review: new(review.State), Line: &line, Find: &box,
	}
}

// What is typed goes to what takes every key, and else to the region with the keys.
func TestTypingGoesWhereTheKeysAre(t *testing.T) {
	for _, c := range []struct {
		on    regions.Focus
		taker route.Taker
		want  scene.TypingIn
	}{
		{on: regions.FocusEditor, taker: route.TakerNone, want: scene.TypingText},
		{on: regions.FocusTerminal, taker: route.TakerNone, want: scene.TypingTerminal},
		{on: regions.FocusExplorer, taker: route.TakerNone, want: scene.TypingNowhere},
		{on: regions.FocusTerminal, taker: route.TakerPalette, want: scene.TypingPalette},
		{on: regions.FocusEditor, taker: route.TakerFind, want: scene.TypingFind},
		{on: regions.FocusEditor, taker: route.TakerCmdline, want: scene.TypingCmdline},
		{on: regions.FocusEditor, taker: route.TakerConfirm, want: scene.TypingNowhere},
	} {
		x := caretOn(t, c.on)
		x.Taker = c.taker
		if got := x.Typing(); got.In != c.want || got.Shown != (c.want != scene.TypingNowhere) {
			t.Errorf("keys in %v, taken by %v: typing goes to %+v, want %v", c.on, c.taker, got, c.want)
		}
	}
}

// With no file open the keys of the editor type nowhere.
func TestTypingNowhereWithoutAFile(t *testing.T) {
	x := caretOn(t, regions.FocusEditor)
	x.Side.Desk.Close(x.Side.Desk.Cur())
	if got := x.Typing(); got.In != scene.TypingNowhere || got.Shown {
		t.Errorf("typing goes to %+v", got)
	}
}

func TestCaretOfTheSideBar(t *testing.T) {
	x := caretOn(t, regions.FocusExplorer)
	x.Side.Tree.SelectRow(0)
	if row, _, ok := x.OnSide(); !ok || row != 1 { // below the title
		t.Errorf("row %d, %v", row, ok)
	}
	x.Regions.SetFocus(regions.FocusEditor)
	if _, _, ok := x.OnSide(); ok {
		t.Error("the side bar has a cursor without the keys")
	}
	x.Regions.SetFocus(regions.FocusExplorer)
	x.Regions.LaidOut(frame.Layout{SideShown: false, TermShown: false, ResizeMode: false, TermInPane: false, ExplorerShare: 0})
	if _, _, ok := x.OnSide(); ok {
		t.Error("a side bar that is not shown has a cursor")
	}
}

// The guide of Ctrl is there while Ctrl is held in insert mode, with nothing over the text.
func TestGuideOfCtrl(t *testing.T) {
	x, tab := shown(t, "one\n")
	var k editkeys.State
	typing := scene.TextKeys{Desk: x.desk, Keys: &k, Focus: regions.FocusEditor, Taker: route.TakerNone, CtrlHeld: true, Field: false}
	guide := func(x scene.TextKeys) bool { _, _, ok := x.CtrlGuide(); return ok }
	if guide(typing) || !typing.WantsReleases() || typing.TypedInto() != nil {
		t.Error("normal mode is taken for insert mode")
	}
	k.StartInsert()
	if !guide(typing) || typing.WantsReleases() || typing.TypedInto() != tab.Buf {
		t.Error("insert mode is not seen")
	}
	let, under, away := typing, typing, typing
	let.CtrlHeld, under.Taker, away.Focus = false, route.TakerFind, regions.FocusTerminal
	if guide(let) || guide(under) || guide(away) {
		t.Errorf("shown with Ctrl let go %v, under the find box %v, with the keys in the terminal %v", guide(let), guide(under), guide(away))
	}
}
