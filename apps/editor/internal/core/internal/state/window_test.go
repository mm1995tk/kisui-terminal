package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
)

// splitApp is an app with a.txt open on the left and b.txt on the right.
func splitApp(t *testing.T) (*State, []string) {
	t.Helper()
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt", "c.txt")
	a.Update(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.files().Open(ps[0])
	a.desk.Settle()
	a.files().Open(a.desk.All()[0].Path())
	a.desk.Settle()
	pressKeys(a, "space", "w", "v")
	return a, ps
}

func TestSplitCloseFileCollapses(t *testing.T) {
	a, ps := splitApp(t)
	a.Closing().Close(true)
	a.Update(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.desk.IsSplit() || a.desk.Cur() == nil || a.desk.Cur().Path() != a.desk.All()[0].Path() || ps == nil {
		t.Fatalf("split=%v cur=%v", a.desk.IsSplit(), a.desk.Cur())
	}
}
