package editor

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
)

// splitApp is an app with a.txt open on the left and b.txt on the right.
func splitApp(t *testing.T) (*State, []string) {
	t.Helper()
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt", "c.txt")
	a.Update(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.OpenFile(ps[0])
	a.Tabs.Settle()
	a.OpenFile(a.Tabs.All()[0].Path())
	a.Tabs.Settle()
	pressKeys(a, "space", "w", "v")
	return a, ps
}

func TestSplitCloseFileCollapses(t *testing.T) {
	a, ps := splitApp(t)
	a.CloseTab(true)
	a.Update(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.Tabs.IsSplit() || a.Cur() == nil || a.Cur().Path() != a.Tabs.All()[0].Path() || ps == nil {
		t.Fatalf("split=%v cur=%v", a.Tabs.IsSplit(), a.Cur())
	}
}
