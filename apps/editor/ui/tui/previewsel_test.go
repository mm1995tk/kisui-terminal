package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

// previewSelApp opens a Markdown file with its preview beside it.
func previewSelApp(t *testing.T, src string, full bool) (*App, layout) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	os.WriteFile(p, []byte(src), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.core.Preview().Toggle()
	if full {
		a.core.Preview().Toggle()
	}
	a.render()
	return a, a.layout()
}

func drag(a *App, x0, y0, x1, y1 int) {
	a.HandleMouse(a.locate(x0, y0, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x1, y1, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x1, y1, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
}

func TestPreviewDragSelectCopies(t *testing.T) {
	for _, full := range []bool{false, true} {
		a, l := previewSelApp(t, "hello world\n\n- item one\n- item two\n", full)
		px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
		// from "world" to the end of "item one", past the bullet
		drag(a, px+6, py, px+9, py+2)
		if want := "world\n\nitem one"; inside(a).EditKeys.Register() != want {
			t.Fatalf("full %v: clipboard = %q, want %q", full, inside(a).EditKeys.Register(), want)
		}
		if !a.toast.on {
			t.Fatalf("full %v: no Copied notice", full)
		}
		if !strings.Contains(inside(a).Status.Msg().String(), "15") || !*coretest.PreviewParts(inside(a).Previews).Selected {
			t.Fatalf("msg = %q sel = %+v", inside(a).Status.Msg().String(), inside(a).Previews)
		}
		drawn := a.renderFrameText()
		*coretest.PreviewParts(inside(a).Previews).Selected = false
		plain := a.renderFrameText()
		*coretest.PreviewParts(inside(a).Previews).Selected = true
		if drawn == plain || ansi.Strip(drawn) != ansi.Strip(plain) {
			t.Fatalf("full %v: selection should change only the style of the text", full)
		}
		a.Update(core.Key{
			Code:        'l',
			Text:        "l",
			ShiftedCode: 0,
			BaseCode:    0,
			Mod:         0,
			Repeat:      false,
		})
		if *coretest.PreviewParts(inside(a).Previews).Selected {
			t.Fatal("a key press should clear the selection")
		}
	}
}

func TestPreviewClickDoesNotCopy(t *testing.T) {
	a, l := previewSelApp(t, "hello world\n", false)
	inside(a).EditKeys.Keep("keep")
	px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
	drag(a, px+2, py, px+2, py)
	if inside(a).EditKeys.Register() != "keep" || *coretest.PreviewParts(inside(a).Previews).Selected {
		t.Fatalf("a click copied %q (sel %+v)", inside(a).EditKeys.Register(), inside(a).Previews)
	}
}

func TestPreviewSelectionGoneWhenEdited(t *testing.T) {
	a, l := previewSelApp(t, "hello world\n", false)
	px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
	drag(a, px, py, px+4, py)
	if inside(a).EditKeys.Register() != "hello" {
		t.Fatalf("clipboard = %q", inside(a).EditKeys.Register())
	}
	a.core.Facts().Cur.Text().Buf.Insert("x")
	t2 := a.core.Facts().Cur.Text()
	if s0, s1 := a.core.Panes().Previews.SelCols(t2, a.previewW(t2, l), 0, textRow("xhello world")); s0 != s1 {
		t.Fatal("the selection should be gone once the text changed")
	}
}

func TestPreviewClickTogglesDetails(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title</summary>\n\nsecret\n</details>\n\nafter\n", true)
	px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("details should start closed")
	}
	click := func() {
		a.HandleMouse(a.locate(px+2, py, mouse.Event{
			Action: mouse.Press,
			Button: mouse.Left,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}))
		a.HandleMouse(a.locate(px+2, py, mouse.Event{
			Action: mouse.Release,
			Button: mouse.Left,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}))
		a.render()
	}
	click()
	if !strings.Contains(ansi.Strip(a.renderFrameText()), "│ secret") {
		t.Fatalf("a click on the summary should open it:\n%s", ansi.Strip(a.renderFrameText()))
	}
	if inside(a).EditKeys.Register() != "" {
		t.Fatalf("a click on the summary should copy nothing, got %q", inside(a).EditKeys.Register())
	}
	click()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("a second click should close it")
	}
}

func TestClosingPreviewForgetsOpenedDetails(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title</summary>\n\nsecret\n</details>\n", true)
	px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
	a.HandleMouse(a.locate(px+2, py, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(px+2, py, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.render()
	if !strings.Contains(ansi.Strip(a.renderFrameText()), "│ secret") {
		t.Fatal("the click should open it")
	}
	a.core.Preview().Toggle() // closed
	a.core.Preview().Toggle()
	a.core.Preview().Toggle() // full again
	a.render()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "│ secret") {
		t.Fatal("reopening the preview should show it closed again")
	}
}

func TestPreviewDragOnSummaryCopies(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title text</summary>\n\nsecret\n</details>\n", true)
	px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
	drag(a, px+2, py, px+6, py)
	if inside(a).EditKeys.Register() != "Title" {
		t.Fatalf("clipboard = %q", inside(a).EditKeys.Register())
	}
	a.render()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("a drag should not open the details")
	}
}

func TestPreviewClickBelowTextLeavesDetails(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title</summary>\n\nsecret\n</details>\n", true)
	px, py := a.previewOrigin(a.core.Facts().Cur.Text(), l)
	a.HandleMouse(a.locate(px+2, py+5, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(px+2, py+5, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.render()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("a click below the text should not open the details")
	}
}
