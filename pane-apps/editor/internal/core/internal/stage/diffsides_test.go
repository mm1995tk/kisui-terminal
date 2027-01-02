package stage_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// compared turns diff mode on in f, side by side: HEAD has the files as they are, and a.txt is
// changed after that.
func compared(t *testing.T, f shelf) {
	t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "base"}} {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = f.Root
		if err := cmd.Run(); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	if err := os.WriteFile(f.at("a.txt"), []byte("one\nnew\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := f.Desk.Diff()
	for _, o := range g.Show(gitdiff.BaseHead, gitdiff.RightWork, nil) {
		if r, ok := o.(gitdiff.Read); ok {
			g.Apply(gitdiff.Load(r.Gen, f.Root, r.Base, r.Right, r.PR), f.Root)
		}
	}
	if !g.Split() {
		g.ToggleSplit()
	}
}

// Going to the other side of a diff ends insert mode and gives the editor the keys. A file
// that has not changed has no other side.
func TestDiffSidesMoveTheCursorAcross(t *testing.T) {
	f := filesIn(t, regions.FocusExplorer, false)
	compared(t, f)
	x := stage.NewDiffSides(f.Files, func(*desk.Tab) (none desk.Hang) { return none })

	f.Open(f.at("b.txt"))
	if x.DiffFor(f.Desk.CurText()) != nil || x.SetDiffSide(true) {
		t.Error("a file without changes has a diff")
	}

	f.Open(f.at("a.txt"))
	tab := f.Desk.CurText()
	f.keys.StartInsert()
	x.FocusDiffSide(true)
	if side := f.Desk.Side(); side == tab || string(side.Buf.Lines[1]) != "two" {
		t.Error("the cursor is not in the text that HEAD has")
	}
	if m, k := f.keys.Mode(), f.on.Regions.Focus(); m != editkeys.Normal || k != regions.FocusEditor {
		t.Errorf("mode %v, the keys are in %v", m, k)
	}
	x.FocusDiffSide(false)
	if f.Desk.Side() != tab {
		t.Error("the cursor did not come back to the file")
	}
}
