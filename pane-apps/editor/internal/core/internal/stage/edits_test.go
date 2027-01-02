package stage_test

import (
	"os"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// The edits a language server asks for are made in a file that was not open, and are not
// written: the person can undo them.
func TestEditsOpenTheFileAndLeaveItUnsaved(t *testing.T) {
	f := filesIn(t, regions.FocusExplorer, false)
	x := stage.NewEdits(f.Files, new(agent.State), f.Root)
	start := lspdata.Position{Line: 0, Character: 0}
	x.Apply(lspdata.WorkspaceEdit{
		lspdata.URI(f.at("b.txt")): {{Range: lspdata.Range{Start: start, End: start}, NewText: "new "}},
	})
	tab := f.Desk.CurText()
	if tab == nil || tab.Path() != f.at("b.txt") || string(tab.Buf.Lines[0]) != "new one" || !tab.Dirty() {
		t.Fatalf("the edit is not in b.txt: %v", tab)
	}
	if got, _ := os.ReadFile(f.at("b.txt")); string(got) != "one\ntwo\nthree\n" {
		t.Errorf("the file on disk is %q", got)
	}
	if f.Status.Bad() || f.Status.Msg().IsZero() {
		t.Errorf("the person is told %q", f.Status.Msg())
	}
}

// A tour allows no edits, and the person is told so.
func TestEditsAreRefusedInATour(t *testing.T) {
	f := filesIn(t, regions.FocusEditor, false)
	var tours agent.State
	x := stage.NewEdits(f.Files, &tours, f.Root)
	if x.RefusedByTour() || f.Status.Bad() {
		t.Error("edits are refused without a tour")
	}
	tours.Begin(agent.NewTour([]agent.Pointer{{
		Path: f.at("a.txt"), Start: 0, End: 0, Text: "", Title: msg.S(""), Hint: msg.S(""), Lit: true, Bubble: true, Bare: true,
	}}))
	if !x.RefusedByTour() || !f.Status.Bad() {
		t.Errorf("in a tour the person is told %q", f.Status.Msg())
	}
}
