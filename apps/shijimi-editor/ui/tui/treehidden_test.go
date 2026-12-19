package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

// The shj in the primary terminal of a GUI workspace has no file tree: the GUI
// shows it.
func TestTreeHiddenUsesFullWidth(t *testing.T) {
	a := newTestApp(t, "hello\n")
	if !strings.Contains(ansi.Strip(a.render()), "EXPLORER") || a.layout().sideW == 0 {
		t.Fatal("the tree is shown by default")
	}
	a.core.SetTreeHidden(true)
	if l := a.layout(); l.sideW != 0 || l.rightX != 0 || l.rightW != a.w {
		t.Errorf("layout %+v", l)
	}
	if strings.Contains(ansi.Strip(a.render()), "EXPLORER") {
		t.Error("the tree is drawn")
	}
	// Nothing brings the tree back.
	a.Update(input.Key{
		Code:        'b',
		Mod:         input.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	a.Update(input.Key{
		Code:        'e',
		Mod:         input.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	a.core.ExecCommand("tree")
	a.core.SpaceMode("e")
	if a.core.Focus != core.FocusEditor || a.layout().sideW != 0 {
		t.Errorf("focus=%v side=%d", a.core.Focus, a.layout().sideW)
	}
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.core.SetTreeHidden(false)
	if a.layout().sideW == 0 {
		t.Error("the tree must come back")
	}
}

func TestTreeHiddenKeepsChangesInDiffMode(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.core.SetTreeHidden(true)
	l := a.layout()
	if l.sideW == 0 || a.core.ExplorerH() != 0 {
		t.Fatalf("layout %+v explorerH %d", l, a.core.ExplorerH())
	}
	view := ansi.Strip(a.render())
	if strings.Contains(view, "EXPLORER") || !strings.Contains(view, "new.txt") {
		t.Errorf("view:\n%s", view)
	}
	a.core.SetFocus(core.FocusEditor)
	a.core.SpaceMode("e")
	if a.core.Focus != core.FocusChanges {
		t.Errorf("Space e: focus=%v", a.core.Focus)
	}
	// Closing diff mode takes the sidebar away and the keys to the editor.
	a.core.ToggleGitDiff()
	if a.core.Focus == core.FocusChanges || a.core.Focus == core.FocusExplorer || a.layout().sideW != 0 {
		t.Errorf("after diff: focus=%v side=%d", a.core.Focus, a.layout().sideW)
	}
}

// With no tab open and no tree, the Space leader still works.
func TestTreeHiddenNoTabSpaceLeader(t *testing.T) {
	a := mustNew(t.TempDir(), "")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.core.SetTreeHidden(true)
	a.Update(input.Key{
		Code:        input.KeySpace,
		Text:        " ",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	a.Update(textKey("f"))
	if !a.core.Pal.Open {
		t.Error("Space f must open the file palette")
	}
}

// The file reporter hears the file at the start and each time it changes.
func TestFileReporter(t *testing.T) {
	a := newTestApp(t, "hello\n")
	var got []string
	a.SetFileReporter(func(f ctl.PrimaryFile) { got = append(got, f.File) })
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	first := a.core.Cur().Path()
	if len(got) != 1 || got[0] != first || first == "" {
		t.Fatalf("at the start: %q", got)
	}
	other := filepath.Join(filepath.Dir(first), "b.txt")
	os.WriteFile(other, []byte("x\n"), 0o644)
	a.core.OpenFile(other)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if len(got) != 2 || got[1] != other {
		t.Errorf("after open: %q", got)
	}
}

// In the primary terminal of a GUI workspace Space e asks the GUI for the file
// explorer. Without the GUI answering, the keys go where they went before.
func TestSpaceEAsksGUIExplorer(t *testing.T) {
	a := newTestApp(t, "hello\n")
	a.core.SetTreeHidden(true)
	calls := 0
	a.core.GUI.SetFocusExplorer(func() error { calls++; return nil })
	a.core.SpaceMode("e")
	if calls != 1 || a.core.Focus != core.FocusEditor {
		t.Errorf("calls=%d focus=%v", calls, a.core.Focus)
	}
	a.core.GUI.SetFocusExplorer(func() error { calls++; return errors.New("unknown op") })
	a.core.SpaceMode("e")
	if calls != 2 || a.core.Focus != core.FocusEditor {
		t.Errorf("refused: calls=%d focus=%v", calls, a.core.Focus)
	}
	// A shj with its own tree (not in a GUI, or not the primary) never asks.
	b := newTestApp(t, "hello\n")
	b.core.GUI.SetFocusExplorer(func() error { calls++; return nil })
	b.core.SpaceMode("e")
	if calls != 2 || b.core.Focus != core.FocusExplorer {
		t.Errorf("own tree: calls=%d focus=%v", calls, b.core.Focus)
	}
}

// With the GUI showing the CHANGES, the reporter hears the list when the diff
// mode starts and an empty state when it ends; the shj draws no list.
func TestFileReporterDiff(t *testing.T) {
	a := newTestApp(t, "hello\n")
	a.core.SetTreeHidden(true)
	a.core.GUI.SetChanges(true)
	var got []ctl.PrimaryFile
	a.SetFileReporter(func(f ctl.PrimaryFile) { got = append(got, f) })
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if len(got) != 1 || got[0].Diff != nil {
		t.Fatalf("at the start: %+v", got)
	}
	a.core.Gd.On, a.core.Gd.Base = true, core.BaseHead
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if len(got) != 2 || got[1].Diff == nil || got[1].File != got[0].File {
		t.Fatalf("diff mode: %+v", got)
	}
	if strings.Contains(ansi.Strip(a.render()), "CHANGES") || a.layout().sideW != 0 {
		t.Errorf("the shj must draw no list; sideW=%d", a.layout().sideW)
	}
	a.core.Gd.On = false
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if len(got) != 3 || got[2].Diff != nil {
		t.Fatalf("diff mode off: %+v", got)
	}
}
