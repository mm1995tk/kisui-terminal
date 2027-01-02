package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
)

// splitApp is an app with a.txt open on the left and b.txt on the right.
func splitApp(t *testing.T) (*editor, []string) {
	t.Helper()
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Facts().Root, "b.txt", "c.txt")
	a.Update(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	inside(a).Files.Open(ps[0])
	inside(a).Desk.Settle()
	inside(a).Files.Open(inside(a).Desk.All()[0].Path())
	inside(a).Desk.Settle()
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
	if inside(a).Desk.IsSplit() || a.Facts().Cur.Tab == nil || a.Facts().Cur.Tab.Path() != inside(a).Desk.All()[0].Path() || ps == nil {
		t.Fatalf("split=%v cur=%v", inside(a).Desk.IsSplit(), a.Facts().Cur.Tab)
	}
}
