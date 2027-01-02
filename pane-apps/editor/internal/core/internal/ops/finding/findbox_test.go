package finding_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/finding"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// found is the find box in the files of a folder.
type found struct {
	opstest.Folder
	finding.FindBox
	box *find.Box
}

func open(t *testing.T, files map[string]string) found {
	t.Helper()
	f, box := opstest.Open(t, files), find.New()
	link := agentlink.New(f.Root, true, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	return found{Folder: f, box: &box, FindBox: finding.NewFindBox(
		&box, f.Desk, f.Keys, f.Stage, f.Status, scene.NewTexts(f.Desk, &link, f.Regions.Sizes()),
	)}
}

func typed(code rune, text string) keys.Key {
	return keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: text, Mod: 0, Repeat: false}
}

// at fails unless the cursor of the text that is shown is at row and col. At a match it is at
// its end.
func (x found) at(t *testing.T, row, col int) {
	t.Helper()
	if got := x.Desk.CurText().Buf.Cur; got != (buffer.Pos{Row: row, Col: col}) {
		t.Errorf("the cursor is at %+v, want %d:%d", got, row, col)
	}
}

func TestSearchGoesOnWithTheKeys(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\ntwo\ntwo\n"})
	x.FindBox.Open(x.Show(t, "a.txt"), false)
	x.Take(keys.Paste{Content: "two"})
	x.at(t, 1, 3)
	x.Take(typed(keys.KeyDown, ""))
	x.at(t, 2, 3)
	if x.Take(typed(keys.KeyEnter, "")); x.box.Open() || x.Keys.Search() == nil {
		t.Errorf("after Enter: open %v, n looks for %v", x.box.Open(), x.Keys.Search())
	}
	x.at(t, 2, 3)
}

func TestEscGoesBackToWhereTheSearchBegan(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\ntwo\n"})
	x.FindBox.Open(x.Show(t, "a.txt"), false)
	x.Take(keys.Paste{Content: "two"})
	if x.Take(typed(keys.KeyEscape, "")); x.box.Open() || x.Keys.Search() != nil {
		t.Errorf("after Esc: open %v, n looks for %v", x.box.Open(), x.Keys.Search())
	}
	x.at(t, 0, 0)
}

func TestSelectedTextIsSearchedInInsertMode(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one two\n"})
	tab := x.Show(t, "a.txt")
	x.Keys.StartInsert()
	tab.Buf.SetCursor(0, 3, true)
	x.Regions.SetFocus(regions.FocusExplorer)
	x.FindBox.Open(tab, false)
	if x.box.Input().Value() != "one" || x.Regions.Focus() != regions.FocusEditor {
		t.Errorf("it looks for %q, the keys are in %v", x.box.Input().Value(), x.Regions.Focus())
	}
}

// Another file can be shown without a key, by an agent for example.
func TestBoxFollowsTheTextWithTheCursor(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\n", "b.txt": "-\none\n"})
	x.FindBox.Open(x.Show(t, "a.txt"), false)
	x.Show(t, "b.txt")
	x.Settle()
	x.Take(keys.Paste{Content: "one"})
	x.at(t, 1, 3)
	for x.Desk.CurTab() != nil {
		x.Desk.Close(x.Desk.CurTab())
	}
	if x.Settle(); x.box.Open() {
		t.Error("the box is open with no text to search")
	}
}

func TestPressOnTheBox(t *testing.T) {
	x := open(t, map[string]string{"a.txt": "one\ntwo\ntwo\n"})
	x.FindBox.Open(x.Show(t, "a.txt"), false)
	x.Take(keys.Paste{Content: "two"})
	moves, down := opstest.ItemAt(t, shape.Find(x.Shown()), shape.KeyName("down"))
	x.Press(moves, down)
	x.at(t, 2, 3)
	x.Press(moves, 9) // below the last one
	x.Press(9, 0)
	if x.at(t, 2, 3); !x.box.Open() {
		t.Error("a press on nothing closed the box")
	}
	if x.Leave(); x.box.Open() || x.Keys.Mode() != editkeys.Normal {
		t.Error("the box is open once it is left")
	}
}
