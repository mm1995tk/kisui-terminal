package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

// driftDiffApp is gitDiffApp with its branch pushed to a remote of its own and
// one commit made after, so HEAD is ahead of its upstream. The diff mode is
// HEAD <- working tree.
func driftDiffApp(t *testing.T) *App {
	t.Helper()
	a, _ := gitDiffApp(t)
	remote := filepath.Join(t.TempDir(), "remote.git")
	gitIn(t, *inside(a).Root, "init", "-q", "--bare", remote)
	gitIn(t, *inside(a).Root, "remote", "add", "origin", remote)
	gitIn(t, *inside(a).Root, "push", "-q", "-u", "origin", "HEAD")
	os.WriteFile(filepath.Join(*inside(a).Root, "c.txt"), []byte("c\n"), 0o644)
	gitIn(t, *inside(a).Root, "add", "c.txt")
	gitIn(t, *inside(a).Root, "commit", "-q", "-m", "c")
	reloadSides(a)
	return a
}

func reloadSides(a *App) {
	a.core.Apply(func() []core.Effect {
		a.core.ApplyChanges(core.LoadSides(inside(a).Desk.Diff().Gen(), *inside(a).Root, inside(a).Desk.Diff().Base(), *coretest.DiffParts(inside(a).Desk.Diff()).Right, inside(a).Desk.Diff().Pr()).(core.ChangesLoadedMsg))
		return nil
	})
}

func TestHeadDriftGraysTheHeadSide(t *testing.T) {
	a := driftDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	tb := a.core.CurText()
	panes := a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), a.core.EditorOpts(tb, true).PaneOpts)
	left, right := panes[0], panes[1]
	if !left.Dim || right.Dim {
		t.Fatalf("pane dim: left=%v right=%v", left.Dim, right.Dim)
	}
	for i, l := range left.Lines {
		if l.Dim == l.Blank {
			t.Errorf("left line %d: dim=%v blank=%v", i, l.Dim, l.Blank)
		}
	}
	for i, l := range right.Lines {
		if l.Dim {
			t.Errorf("right line %d is gray", i)
		}
	}

	view := ansi.Strip(a.render())
	if !strings.Contains(view, "HEAD が origin/") || !strings.Contains(view, "1 commit 先・未 push") || !strings.Contains(view, "HEAD の側を灰色にしています") {
		t.Errorf("no band\n%s", view)
	}

	// unified: only what comes from HEAD (the deleted line) is gray
	inside(a).Desk.Diff().Command("unified")
	tb = a.core.CurText()
	panes = a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), a.core.EditorOpts(tb, true).PaneOpts)
	for i, l := range panes[0].Lines {
		if l.Dim != draw.IsDeletedLine(l) {
			t.Errorf("unified line %d: dim=%v deleted=%v", i, l.Dim, draw.IsDeletedLine(l))
		}
	}

	// the gray rows have no color of their own: no green background is drawn
	inside(a).Desk.Diff().Command("split")
	raw := a.render()
	if strings.Count(raw, theme.CDelBg) != 0 {
		t.Errorf("the HEAD side still draws the deleted-line background %s", theme.CDelBg)
	}
}

func TestHeadDriftGraysTheRightWhenHeadIsOnTheRight(t *testing.T) {
	a := driftDiffApp(t)
	*coretest.DiffParts(inside(a).Desk.Diff()).Base, *coretest.DiffParts(inside(a).Desk.Diff()).Right = core.BasePR, core.RightHead
	info := core.PrInfo{
		Number:      7,
		BaseRefName: "main",
		HeadRefName: "elsewhere",
		HeadRefOid:  gitOut(t, *inside(a).Root, "rev-parse", "HEAD~1"),
		ID:          "",
		Title:       "",
		URL:         "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	*coretest.DiffParts(inside(a).Desk.Diff()).Pr = &info
	gitIn(t, *inside(a).Root, "branch", "-f", "main", "HEAD~1")
	reloadSides(a)
	inside(a).Desk.Diff().Command("split")
	a.core.OpenChange(inside(a).Desk.Diff().File())
	tb := a.core.CurText()
	panes := a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), a.core.EditorOpts(tb, true).PaneOpts)
	if len(panes) == 2 && (panes[0].Dim || !panes[1].Dim) {
		t.Errorf("pane dim: left=%v right=%v", panes[0].Dim, panes[1].Dim)
	}
	if len(panes) == 1 && !panes[0].Dim {
		t.Errorf("one pane is not gray")
	}
	if view := ansi.Strip(a.render()); !strings.Contains(view, "HEAD が PR #7 と一致していません") {
		t.Errorf("no band\n%s", view)
	}
}

func TestHeadDriftBandGoesWhenPushed(t *testing.T) {
	a := driftDiffApp(t)
	body := a.core.BodyH()
	gitIn(t, *inside(a).Root, "push", "-q")
	reloadSides(a)
	view := ansi.Strip(a.render())
	if strings.Contains(view, "一致していません") {
		t.Errorf("the band stays after the push\n%s", view)
	}
	if a.core.BodyH() != body+1 {
		t.Errorf("the body is %d rows, want %d without the band", a.core.BodyH(), body+1)
	}
}
