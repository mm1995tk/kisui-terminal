package arranging_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/arranging"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// arranged is how the screen on the files of a folder is arranged.
type arranged struct {
	opstest.Folder
	arranging.Regions
	arranging.TwoPanes
	arranging.BufferPicker
	pal *ops.Palette
}

func open(t *testing.T, names ...string) arranged {
	t.Helper()
	files := map[string]string{}
	for _, n := range names {
		files[n] = n + "\n"
	}
	f, pal := opstest.Open(t, files), ops.NewPalette()
	sides := stage.NewDiffSides(f.Files, func(*desk.Tab) (none desk.Hang) { return none })
	return arranged{
		Folder: f, pal: pal,
		Regions:      arranging.NewRegions(f.Regions, f.Desk, f.Lang.Popups(), f.Status, f.UI),
		TwoPanes:     arranging.NewTwoPanes(f.Desk, f.Files, f.Stage, sides, pal, f.Root, 160),
		BufferPicker: arranging.NewBufferPicker(f.Desk, f.Files, pal, f.Root),
	}
}

// Splitting leaves the file on the left and shows the last one on the right, which gets the
// keys; the cursor then goes from one to the other.
func TestSplitShowsTheLastFileBeside(t *testing.T) {
	x := open(t, "a.txt", "b.txt")
	a := x.Show(t, "a.txt")
	x.Desk.Settle()
	b := x.Show(t, "b.txt")
	x.Desk.Settle()
	x.Split()
	if x.Desk.Other() != b || x.Desk.Cur() != a || x.pal.Open() {
		t.Fatalf("%v beside %v, asked %v", x.Desk.Cur(), x.Desk.Other(), x.pal.Open())
	}
	x.TwoPanes.Focus(0)
	if x.Desk.Cur() != b {
		t.Errorf("the left pane shows %v", x.Desk.Cur())
	}
	x.FocusOther()
	if x.Desk.Cur() != a {
		t.Errorf("the other pane shows %v", x.Desk.Cur())
	}
}

func TestSplitAsksForAFileWhenThereIsNoOther(t *testing.T) {
	x := open(t, "a.txt")
	x.Show(t, "a.txt")
	x.Split()
	if !x.pal.Open() {
		t.Error("nothing asks for the file of the right pane")
	}
}

// The file seen last is the first row, and picking it shows it.
func TestBufferPickerGoesBackToTheFileBefore(t *testing.T) {
	x := open(t, "a.txt", "b.txt")
	x.Show(t, "a.txt")
	x.Desk.Settle()
	x.Show(t, "b.txt")
	x.Desk.Settle()
	x.Pick()
	if !x.pal.Open() {
		t.Fatal("no list")
	}
	x.pal.Picked(0)
	x.Shows(t, "a.txt", 0)
}

// Only a screen of another size makes the scroll follow the cursor again.
func TestScrollFollowsTheCursorOnANewScreen(t *testing.T) {
	x := open(t, "a.txt")
	s := x.Folder.Regions.Sizes()
	x.Desk.Stay()
	s.EditRows--
	x.SetSizes(s)
	if x.Desk.Follows() || x.Folder.Regions.Sizes() != s {
		t.Errorf("follows %v, sizes %+v", x.Desk.Follows(), x.Folder.Regions.Sizes())
	}
	s.ScreenW++
	x.SetSizes(s)
	if !x.Desk.Follows() {
		t.Error("the screen changed, and the scroll does not follow the cursor")
	}
}

// Left and right move the border beside what has the keys.
func TestBorderBesideTheKeys(t *testing.T) {
	x := open(t, "a.md")
	x.Show(t, "a.md").Preview().Restore(markdown.PreviewSplit)
	if got := x.BorderAcross(); got != frame.ResizePreview {
		t.Errorf("in a text beside its preview: %v", got)
	}
	x.Folder.Regions.SetFocus(regions.FocusExplorer)
	if got := x.BorderAcross(); got != frame.ResizeSide {
		t.Errorf("in the file tree: %v", got)
	}
}
