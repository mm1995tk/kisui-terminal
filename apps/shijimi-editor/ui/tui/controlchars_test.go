package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// A control character in a file's text or in a file name is drawn as a visible
// stand-in, not written to the terminal as it is.
func TestControlCharsAreDrawnVisibly(t *testing.T) {
	a := newTestApp(t, "safe\x1b[8mhidden\x1b[0m\x07\u009b\n")
	screen := a.render()
	if strings.ContainsAny(screen, "\x07\u009b") || strings.Contains(screen, "\x1b[8mhidden") {
		t.Fatalf("a control character in the text reached the screen: %q", screen)
	}
	if !strings.Contains(screen, "␛") || !strings.Contains(screen, "␇") || !strings.Contains(screen, "␦") {
		t.Fatalf("no stand-in in the screen: %q", screen)
	}

	dir := t.TempDir()
	name := "safe\x1b[8mhidden\x1b[0m.txt"
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	e := core.NewExplorer(dir)
	lines := renderExplorer(e, 60, 4, false, "")
	if got := strings.Join(lines, "\n"); strings.Contains(got, "\x1b[8mhidden") || !strings.Contains(got, "␛[8mhidden") {
		t.Fatalf("explorer = %q", got)
	}
}

// A file name with a control character is drawn as text wherever it shows:
// the title row, the file palette, the confirmation and the status line.
func TestControlCharsInNamesAreDrawnVisibly(t *testing.T) {
	dir := t.TempDir()
	name := "x\x1b[8mhidden\u009b.txt"
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	clean := func(what, screen string) {
		t.Helper()
		if strings.Contains(screen, "\x1b[8mhidden") || strings.Contains(screen, "\u009b") {
			t.Errorf("%s: a control character of the name reached the screen: %q", what, screen)
		}
		if !strings.Contains(screen, "␛[8mhidden␦") {
			t.Errorf("%s: no stand-in for the name: %q", what, screen)
		}
	}
	open := func() *App {
		a := mustNew(dir, p)
		a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		return a
	}

	clean("title row", open().render())

	a := open()
	a.core.Pal.Show(a.core.Root, "")
	clean("file palette", a.render())

	a = open()
	yesNo := core.YesNo{Prompt: msg.S(name + " (y/n)")}
	a.core.Confirm = &yesNo
	clean("confirmation", a.render())

	a = open()
	a.core.Status.Msg = msg.S(name)
	clean("status line", a.render())

	a = open()
	a.core.Pal.Ask(msg.S(name+" (y/n)"), "", func(string) []core.Effect { return nil })
	clean("question in the palette", a.render())
}

// A name with a control character is drawn as text in CHANGES and in the
// header of the diff.
func TestControlCharsInChangesAreDrawnVisibly(t *testing.T) {
	a, _ := gitDiffApp(t)
	name := "x\x1b[8mhidden.txt"
	if err := os.WriteFile(filepath.Join(a.core.Root, name), []byte("n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.core.ApplyChanges(core.LoadChanges(a.core.Gd.Gen, a.core.Root, core.BaseHead, nil).(core.ChangesLoadedMsg))
	list := strings.Join(a.renderChanges(60, 10, false), "\n")
	if strings.Contains(list, "\x1b[8mhidden") || !strings.Contains(list, "␛[8mhidden") {
		t.Errorf("CHANGES = %q", list)
	}
	header := draw.DiffHeader(screen.Title{
		Text:     name,
		Dirty:    false,
		ReadOnly: false,
		Peer:     "",
		Copy:     false,
		Copied:   false,
		Added:    0,
		Deleted:  0,
		Note:     msg.Msg{Key: "", Args: nil},
		NoteWarn: false,
	}, "", 60, false, true)
	if strings.Contains(header, "\x1b[8mhidden") || !strings.Contains(header, "␛[8mhidden") {
		t.Errorf("diff header = %q", header)
	}
}
