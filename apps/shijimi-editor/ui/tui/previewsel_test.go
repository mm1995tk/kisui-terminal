package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
)

// previewSelApp opens a Markdown file with its preview beside it.
func previewSelApp(t *testing.T, src string, full bool) (*App, layout) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	os.WriteFile(p, []byte(src), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.TogglePreview()
	if full {
		a.TogglePreview()
	}
	a.render()
	return a, a.layout()
}

func drag(a *App, x0, y0, x1, y1 int) {
	a.HandleMouse(a.locate(x0, y0, core.Mouse{Action: core.MousePress, Button: core.MouseLeft}))
	a.HandleMouse(a.locate(x1, y1, core.Mouse{Action: core.MouseMotion, Button: core.MouseLeft}))
	a.HandleMouse(a.locate(x1, y1, core.Mouse{Action: core.MouseRelease, Button: core.MouseLeft}))
}

func TestPreviewDragSelectCopies(t *testing.T) {
	for _, full := range []bool{false, true} {
		a, l := previewSelApp(t, "hello world\n\n- item one\n- item two\n", full)
		px, py := a.previewOrigin(a.CurText(), l)
		// from "world" to the end of "item one", past the bullet
		drag(a, px+6, py, px+9, py+2)
		if want := "world\n\nitem one"; a.Clipboard != want {
			t.Fatalf("full %v: clipboard = %q, want %q", full, a.Clipboard, want)
		}
		if !strings.Contains(tr(a.Msg), "15") || !a.PrevSel.On {
			t.Fatalf("msg = %q sel = %+v", tr(a.Msg), a.PrevSel)
		}
		drawn := a.renderFrameText()
		a.PrevSel.On = false
		plain := a.renderFrameText()
		a.PrevSel.On = true
		if drawn == plain || ansi.Strip(drawn) != ansi.Strip(plain) {
			t.Fatalf("full %v: selection should change only the style of the text", full)
		}
		a.Update(core.Key{Code: 'l', Text: "l"})
		if a.PrevSel.On {
			t.Fatal("a key press should clear the selection")
		}
	}
}

func TestPreviewClickDoesNotCopy(t *testing.T) {
	a, l := previewSelApp(t, "hello world\n", false)
	a.Clipboard = "keep"
	px, py := a.previewOrigin(a.CurText(), l)
	drag(a, px+2, py, px+2, py)
	if a.Clipboard != "keep" || a.PrevSel.On {
		t.Fatalf("a click copied %q (sel %+v)", a.Clipboard, a.PrevSel)
	}
}

func TestPreviewSelectionGoneWhenEdited(t *testing.T) {
	a, l := previewSelApp(t, "hello world\n", false)
	px, py := a.previewOrigin(a.CurText(), l)
	drag(a, px, py, px+4, py)
	if a.Clipboard != "hello" {
		t.Fatalf("clipboard = %q", a.Clipboard)
	}
	a.CurText().Buf.Insert("x")
	t2 := a.CurText()
	if s0, s1 := a.PreviewSelCols(t2, a.previewW(t2, l), 0, core.MdRow(core.PlainSpan("xhello world"))); s0 != s1 {
		t.Fatal("the selection should be gone once the text changed")
	}
}
