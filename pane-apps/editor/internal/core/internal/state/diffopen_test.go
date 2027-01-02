package state_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
)

// The diff is read after diff mode has opened, and frames are drawn in between. The rows of
// the deleted lines come above the cursor when it arrives, and must not push it out of view.
func TestCursorStaysInViewWhenTheDiffArrives(t *testing.T) {
	const cols, rows, lines, deleted = 80, 20, 60, 15
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	var text strings.Builder
	for i := range lines {
		fmt.Fprintf(&text, "line %d\n", i)
	}
	kept, gone := text.String(), strings.Repeat("gone\n", deleted)
	at := strings.Index(kept, "line 50\n")
	gitIn(t, dir, "init", "-q", "-b", "main")
	os.WriteFile(file, []byte(kept[:at]+gone+kept[at:]), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	os.WriteFile(file, []byte(kept), 0o644)

	a := newCoreAt(dir, file)
	resized(a, 120, 40)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	tab := a.Facts().Cur.Text()
	tab.Buf.GotoLine(lines)
	inside(a).Desk.Follow()
	fit(a, tab, cols, rows)

	effs := a.Diffs().Open(gitdiff.BaseHead)
	fit(a, tab, cols, rows) // a frame before the diff is read
	settle(a, effs)
	fit(a, tab, cols, rows)

	dv := a.Panes().Texts.DiffOf(tab)
	if dv == nil {
		t.Fatal("setup: no diff")
	}
	if row := dv.NewRow(tab.Buf.Cur.Row) - dv.Start(tab.Buf.ScrollRow); row < 0 || row >= rows {
		t.Errorf("the cursor is on row %d of a view of %d rows", row, rows)
	}

	// a view that was scrolled away from the cursor stays where it is
	settle(a, a.Diffs().Toggle())
	fit(a, tab, cols, rows)
	a.Scroll().To(tab, 0, 0)
	fit(a, tab, cols, rows)
	effs = a.Diffs().Open(gitdiff.BaseHead)
	a.Scroll().Stay()
	fit(a, tab, cols, rows)
	settle(a, effs)
	fit(a, tab, cols, rows)
	fit(a, tab, cols, rows-3) // the bars of the diff take rows
	if tab.Buf.ScrollRow != 0 {
		t.Errorf("the view that was scrolled away went to line %d", tab.Buf.ScrollRow)
	}
}
