package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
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
	ps := writeFiles(t, a.root, "b.txt", "c.txt")
	a.files().Open(ps[0])
	a.files().Open(ps[1])
	if len(a.desk.All()) != 3 {
		t.Fatalf("tabs=%d", len(a.desk.All()))
	}
	a.desk.All()[0].Buf.Dirty = true
	a.ExecCommand("bco")
	if len(a.desk.All()) != 3 || !a.status.Bad() {
		t.Fatalf("bco with unsaved changes: tabs=%d err=%v", len(a.desk.All()), a.status.Bad())
	}
	a.ExecCommand("bca")
	if len(a.desk.All()) != 3 {
		t.Fatalf("bca with unsaved changes: tabs=%d", len(a.desk.All()))
	}
	a.ExecCommand("bco!")
	if len(a.desk.All()) != 1 || a.desk.Cur() == nil || a.desk.Cur().Path() != ps[1] {
		t.Fatalf("bco!: tabs=%d", len(a.desk.All()))
	}
	a.files().Open(ps[0])
	a.ExecCommand("bca")
	if len(a.desk.All()) != 0 {
		t.Fatalf("bca: tabs=%d", len(a.desk.All()))
	}
}

// atRows is the sight of t in an editor rows high.
func atRows(a *State, t *desk.Tab, cols, rows int) desk.Sight {
	v := a.texts().Sight(t)
	v.Sizes.TextCols, v.Sizes.EditRows = cols, rows
	return v
}

// fit scrolls t to its cursor as a frame with cols by rows cells of text does.
func fit(a *State, t *desk.Tab, cols, rows int) { a.desk.Fit(t, atRows(a, t, cols, rows)) }

// textRow is the row of the view that the plain editor shows line of t on.
func textRow(a *State, t *desk.Tab, line int) int {
	return a.texts().Hang(t).Rows.RowOf(t.Buf.ScrollRow, line)
}

// maxScroll is the last scroll of t in an editor rows high.
func maxScroll(a *State, t *desk.Tab, rows int) int {
	return a.desk.MaxScroll(t, atRows(a, t, a.regions.Sizes().TextCols, rows))
}
