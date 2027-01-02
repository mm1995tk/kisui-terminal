package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
)

func writeFiles(t *testing.T, dir string, names ...string) []string {
	t.Helper()
	ps := make([]string, len(names))
	for i, n := range names {
		ps[i] = filepath.Join(dir, n)
		if err := os.WriteFile(ps[i], []byte(n+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return ps
}

func TestCloseAllAndOthers(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Facts().Root, "b.txt", "c.txt")
	inside(a).Files.Open(ps[0])
	inside(a).Files.Open(ps[1])
	if len(inside(a).Desk.All()) != 3 {
		t.Fatalf("tabs=%d", len(inside(a).Desk.All()))
	}
	inside(a).Desk.All()[0].Buf.Dirty = true
	a.ExecCommand("bco")
	if len(inside(a).Desk.All()) != 3 || !inside(a).Status.Bad() {
		t.Fatalf("bco with unsaved changes: tabs=%d err=%v", len(inside(a).Desk.All()), inside(a).Status.Bad())
	}
	a.ExecCommand("bca")
	if len(inside(a).Desk.All()) != 3 {
		t.Fatalf("bca with unsaved changes: tabs=%d", len(inside(a).Desk.All()))
	}
	a.ExecCommand("bco!")
	if len(inside(a).Desk.All()) != 1 || a.Facts().Cur.Tab == nil || a.Facts().Cur.Tab.Path() != ps[1] {
		t.Fatalf("bco!: tabs=%d", len(inside(a).Desk.All()))
	}
	inside(a).Files.Open(ps[0])
	a.ExecCommand("bca")
	if len(inside(a).Desk.All()) != 0 {
		t.Fatalf("bca: tabs=%d", len(inside(a).Desk.All()))
	}
}

// atRows is the sight of t in an editor rows high.
func atRows(a *editor, t *desk.Tab, cols, rows int) desk.Sight {
	v := a.Panes().Texts.Sight(t)
	v.Sizes.TextCols, v.Sizes.EditRows = cols, rows
	return v
}

// fit scrolls t to its cursor as a frame with cols by rows cells of text does.
func fit(a *editor, t *desk.Tab, cols, rows int) { inside(a).Desk.Fit(t, atRows(a, t, cols, rows)) }

// textRow is the row of the view that the plain editor shows line of t on.
func textRow(a *editor, t *desk.Tab, line int) int {
	return a.Panes().Texts.Hang(t).Rows.RowOf(t.Buf.ScrollRow, line)
}

// maxScroll is the last scroll of t in an editor rows high.
func maxScroll(a *editor, t *desk.Tab, rows int) int {
	return inside(a).Desk.MaxScroll(t, atRows(a, t, inside(a).Regions.Sizes().TextCols, rows))
}
