package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/coretest"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

// previewSelApp opens a Markdown file with its preview beside it.
func previewSelApp(t *testing.T, src string, full bool) (*App, layout) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	os.WriteFile(p, []byte(src), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.core.TogglePreview()
	if full {
		a.core.TogglePreview()
	}
	a.render()
	return a, a.layout()
}

func drag(a *App, x0, y0, x1, y1 int) {
	a.HandleMouse(a.locate(x0, y0, input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x1, y1, input.Mouse{
		Action: input.MouseMotion,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x1, y1, input.Mouse{
		Action: input.MouseRelease,
		Button: input.MouseLeft,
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
		px, py := a.previewOrigin(a.core.CurText(), l)
		// from "world" to the end of "item one", past the bullet
		drag(a, px+6, py, px+9, py+2)
		if want := "world\n\nitem one"; a.core.Clipboard != want {
			t.Fatalf("full %v: clipboard = %q, want %q", full, a.core.Clipboard, want)
		}
		if !a.toast.on {
			t.Fatalf("full %v: no Copied notice", full)
		}
		if !strings.Contains(tr(a.core.Status.Msg), "15") || !a.core.PrevSel.On {
			t.Fatalf("msg = %q sel = %+v", tr(a.core.Status.Msg), a.core.PrevSel)
		}
		drawn := a.renderFrameText()
		a.core.PrevSel.On = false
		plain := a.renderFrameText()
		a.core.PrevSel.On = true
		if drawn == plain || ansi.Strip(drawn) != ansi.Strip(plain) {
			t.Fatalf("full %v: selection should change only the style of the text", full)
		}
		a.Update(input.Key{
			Code:        'l',
			Text:        "l",
			ShiftedCode: 0,
			BaseCode:    0,
			Mod:         0,
			Repeat:      false,
		})
		if a.core.PrevSel.On {
			t.Fatal("a key press should clear the selection")
		}
	}
}

func TestPreviewClickDoesNotCopy(t *testing.T) {
	a, l := previewSelApp(t, "hello world\n", false)
	a.core.Clipboard = "keep"
	px, py := a.previewOrigin(a.core.CurText(), l)
	drag(a, px+2, py, px+2, py)
	if a.core.Clipboard != "keep" || a.core.PrevSel.On {
		t.Fatalf("a click copied %q (sel %+v)", a.core.Clipboard, a.core.PrevSel)
	}
}

func TestPreviewSelectionGoneWhenEdited(t *testing.T) {
	a, l := previewSelApp(t, "hello world\n", false)
	px, py := a.previewOrigin(a.core.CurText(), l)
	drag(a, px, py, px+4, py)
	if a.core.Clipboard != "hello" {
		t.Fatalf("clipboard = %q", a.core.Clipboard)
	}
	a.core.CurText().Buf.Insert("x")
	t2 := a.core.CurText()
	if s0, s1 := a.core.PreviewSelCols(t2, a.previewW(t2, l), 0, coretest.MdRow(coretest.PlainSpan("xhello world"))); s0 != s1 {
		t.Fatal("the selection should be gone once the text changed")
	}
}

func TestPreviewClickTogglesDetails(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title</summary>\n\nsecret\n</details>\n\nafter\n", true)
	px, py := a.previewOrigin(a.core.CurText(), l)
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("details should start closed")
	}
	click := func() {
		a.HandleMouse(a.locate(px+2, py, input.Mouse{
			Action: input.MousePress,
			Button: input.MouseLeft,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}))
		a.HandleMouse(a.locate(px+2, py, input.Mouse{
			Action: input.MouseRelease,
			Button: input.MouseLeft,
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
	if a.core.Clipboard != "" {
		t.Fatalf("a click on the summary should copy nothing, got %q", a.core.Clipboard)
	}
	click()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("a second click should close it")
	}
}

func TestClosingPreviewForgetsOpenedDetails(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title</summary>\n\nsecret\n</details>\n", true)
	px, py := a.previewOrigin(a.core.CurText(), l)
	a.HandleMouse(a.locate(px+2, py, input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(px+2, py, input.Mouse{
		Action: input.MouseRelease,
		Button: input.MouseLeft,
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
	a.core.TogglePreview() // closed
	a.core.TogglePreview()
	a.core.TogglePreview() // full again
	a.render()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "│ secret") {
		t.Fatal("reopening the preview should show it closed again")
	}
}

func TestPreviewDragOnSummaryCopies(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title text</summary>\n\nsecret\n</details>\n", true)
	px, py := a.previewOrigin(a.core.CurText(), l)
	drag(a, px+2, py, px+6, py)
	if a.core.Clipboard != "Title" {
		t.Fatalf("clipboard = %q", a.core.Clipboard)
	}
	a.render()
	if strings.Contains(ansi.Strip(a.renderFrameText()), "secret") {
		t.Fatal("a drag should not open the details")
	}
}

func TestPreviewClickBelowTextLeavesDetails(t *testing.T) {
	a, l := previewSelApp(t, "<details>\n<summary>Title</summary>\n\nsecret\n</details>\n", true)
	px, py := a.previewOrigin(a.core.CurText(), l)
	a.HandleMouse(a.locate(px+2, py+5, input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(px+2, py+5, input.Mouse{
		Action: input.MouseRelease,
		Button: input.MouseLeft,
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
