package previewing_test

import (
	"image"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/previewing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// previewed is the Markdown preview in the files of a folder.
type previewed struct {
	opstest.Folder
	previewing.Preview
	previewing.Media
	previewing.Text
	kept  *markdown.State
	shown scene.Previews
}

// open is a folder with files and the image a.png. A diagram is drawn as that image.
func open(t *testing.T, files map[string]string) previewed {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	f := opstest.Open(t, files)
	out, err := os.Create(f.At("a.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := png.Encode(out, image.NewRGBA(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	draw := "cp " + markdown.ShellQuote(f.At("a.png")) + " {out}"
	kept, pulls := f.Desk.Previews(), pullreq.New(f.Root, worktree.Repo{Top: "", Branch: ""})
	shown := scene.NewPreviews(kept, draw)
	return previewed{
		Folder:  f,
		Preview: previewing.NewPreview(f.Desk, f.Keys, f.Lang.Popups(), f.Status),
		Media:   previewing.NewMedia(kept, draw, f.Desk, &pulls, f.UI.ImageClosed),
		Text:    previewing.NewText(kept, shown, f.Desk, f.Copies(), f.Status, f.UI),
		kept:    kept,
		shown:   shown,
	}
}

// beside is the text of the file name with its preview beside it.
func (x previewed) beside(t *testing.T, name string) *desk.Tab {
	t.Helper()
	tab := x.Folder.Show(t, name)
	x.Preview.Show()
	return tab
}

// ---- showing ----

func TestTogglingGoesRound(t *testing.T) {
	x := open(t, map[string]string{"a.md": "# a\n"})
	tab := x.Folder.Show(t, "a.md")
	x.Keys.StartInsert()
	x.Lang.Popups().Hover().Show("about", nil)
	x.Toggle()
	if tab.Preview().Mode() != markdown.PreviewSplit || x.Keys.Mode() != editkeys.Insert || x.Lang.Popups().Hover().Open() {
		t.Errorf("beside: %v, the mode is %v, the hover is open %v", tab.Preview().Mode(), x.Keys.Mode(), x.Lang.Popups().Hover().Open())
	}
	x.Toggle()
	if tab.Preview().Mode() != markdown.PreviewFull || x.Keys.Mode() != editkeys.Normal {
		t.Errorf("full: %v, the mode is %v: keys edit a text that is not shown", tab.Preview().Mode(), x.Keys.Mode())
	}
	if x.Toggle(); tab.Preview().Mode() != markdown.PreviewOff {
		t.Errorf("off: %v", tab.Preview().Mode())
	}
}

func TestPreviewIsOfMarkdownOnly(t *testing.T) {
	x := open(t, map[string]string{"a.md": "# a\n", "b.txt": "b\n"})
	tab := x.beside(t, "b.txt")
	if tab.Preview().Mode() != markdown.PreviewOff || !x.Status.Msg().IsZero() {
		t.Errorf("at the start: %v, the status line says %q", tab.Preview().Mode(), x.Status.Msg())
	}
	x.Toggle()
	x.Says(t, dict.Current().PreviewNeedMd(), true)
	tab = x.beside(t, "a.md")
	if x.Preview.Show(); tab.Preview().Mode() != markdown.PreviewSplit {
		t.Errorf("shown again: %v", tab.Preview().Mode())
	}
}

// ---- images and diagrams ----

func TestDiagramIsDrawnOnceItStays(t *testing.T) {
	x := open(t, map[string]string{"a.md": "```mermaid\nA-->B\n```\n", "b.txt": "b\n"})
	tab := x.beside(t, "a.md")
	wait := opstest.Only[event.StartTimer](t, x.Sync()).Fire.(event.MermaidStartMsg)

	x.Folder.Show(t, "b.txt")
	if effs := x.StartDiagram(wait); effs != nil {
		t.Errorf("the file is left, and yet: %#v", effs)
	}
	x.Folder.Show(t, "a.md")
	wait = opstest.Only[event.StartTimer](t, x.Sync()).Fire.(event.MermaidStartMsg)
	x.DiagramDone(opstest.Only[event.Run](t, x.StartDiagram(wait)).Run().(event.MermaidDoneMsg))
	if images := x.shown.Pane(tab, 40, 20).Preview.Images; len(images) != 1 {
		t.Errorf("the preview has the images %+v", images)
	}
}

// The UI is told of an image that is in the text no more, so that it frees it.
func TestImageThatLeavesTheText(t *testing.T) {
	x := open(t, map[string]string{"a.md": "![alt](a.png)\n"})
	tab := x.beside(t, "a.md")
	x.ImageDone(opstest.Only[event.Run](t, x.Sync()).Run().(event.MdImageDoneMsg))
	if images := x.shown.Pane(tab, 40, 20).Preview.Images; len(images) != 1 || x.UI.Told != nil {
		t.Fatalf("the preview has the images %+v, the UI is told %q", images, x.UI.Told)
	}
	tab.Buf.Insert("text ")
	if x.Sync(); len(x.UI.Told) != 1 || !strings.HasPrefix(x.UI.Told[0], "image closed ") {
		t.Errorf("the UI is told %q", x.UI.Told)
	}
}

// ---- the pointer ----

func TestSelectionIsCopied(t *testing.T) {
	x := open(t, map[string]string{"a.md": "```go\nfunc main() {  }\n```\n"})
	tab := x.beside(t, "a.md")
	x.SelStart(tab, 40, markdown.TextPos{Row: 0, Col: 0})
	rows := x.shown.Pane(tab, 40, 20).Viewport.Total
	x.SelMove(tab, 40, markdown.TextPos{Row: rows - 1, Col: 39}, true)
	const want = "func main() {  }"
	if told := []string{"copy " + want, "selection copied"}; !slices.Equal(x.UI.Told, told) || x.Keys.Register() != want {
		t.Errorf("the UI is told %q, the register has %q", x.UI.Told, x.Keys.Register())
	}
	x.Says(t, dict.Current().PreviewSelCopied(len(want)), false)
}

// A drag past an end of the view scrolls the preview by a row.
func TestDragScrolls(t *testing.T) {
	x := open(t, map[string]string{"a.md": strings.Repeat("a line\n\n", 40)})
	tab := x.beside(t, "a.md")
	x.SelStart(tab, 40, markdown.TextPos{Row: 12, Col: 0})
	for name, c := range map[string]struct{ row, top int }{
		"in view": {row: 14, top: 10}, "above": {row: 7, top: 9}, "below": {row: 30, top: 11},
	} {
		tab.Preview().ScrollTo(10)
		if x.Drag(tab, 40, 10, 8, markdown.TextPos{Row: c.row, Col: 0}, false); tab.Preview().Top() != c.top {
			t.Errorf("%s: the top is %d, want %d", name, tab.Preview().Top(), c.top)
		}
	}
}

// The wheel keeps a drag, a press ends one whose release was lost, and a text that went away
// drops it.
func TestDragThatIsLeft(t *testing.T) {
	x := open(t, map[string]string{"a.md": "a line\n", "b.txt": "b\n"})
	at := previewing.OverPreview{Cols: 40, Height: 20, Row: 0, Col: 3}
	begin := func() {
		x.SelStart(x.beside(t, "a.md"), 40, markdown.TextPos{Row: 0, Col: 0})
	}
	begin()
	if taken := x.Point(ops.PointerAct{Press: true, Release: false, Left: false, Wheel: 1}, at); taken || !x.kept.Dragging() {
		t.Errorf("the wheel: taken %v, dragging %v", taken, x.kept.Dragging())
	}
	if taken := x.Point(ops.PointerAct{Press: true, Release: false, Left: true, Wheel: 0}, at); taken || x.kept.Dragging() {
		t.Errorf("a press: taken %v, dragging %v", taken, x.kept.Dragging())
	}
	begin()
	x.Folder.Show(t, "b.txt")
	if taken := x.Point(ops.PointerAct{Press: false, Release: true, Left: true, Wheel: 0}, at); !taken || x.kept.Dragging() || x.UI.Told != nil {
		t.Errorf("another text: taken %v, dragging %v, told %q", taken, x.kept.Dragging(), x.UI.Told)
	}
}

func TestPressOnTheScrollBar(t *testing.T) {
	x := open(t, map[string]string{"a.md": strings.Repeat("a line\n\n", 40)})
	tab := x.beside(t, "a.md")
	x.BarClick(tab, 40, 10, 7) // the last of the 8 rows that text is in
	if top := tab.Preview().Top(); top == 0 {
		t.Error("a press at the end of the bar scrolls nothing")
	}
	top := tab.Preview().Top()
	if x.BarClick(tab, 40, 10, 8); tab.Preview().Top() != top {
		t.Error("a press under the bar scrolls")
	}
}
