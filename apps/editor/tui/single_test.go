package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
)

func newSingleApp(t *testing.T, name, content string) (*App, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, err := NewSingle(p, testBuild())
	if err != nil {
		t.Fatal(err)
	}
	a.w, a.h = 100, 30
	a.pushSizes()
	return a, p
}

func TestSingleOpensOnlyThatFile(t *testing.T) {
	a, p := newSingleApp(t, "a.txt", "hello\n")
	if len(inside(a).Desk.All()) != 1 || inside(a).Desk.All()[0].Path() != p {
		t.Fatalf("tabs = %d", len(inside(a).Desk.All()))
	}
	if a.areas.showSide || inside(a).Regions.Focus() != core.FocusEditor || coretest.PullParts(inside(a).Pulls).Repo.Top != "" {
		t.Fatalf("side=%v focus=%v", a.areas.showSide, inside(a).Regions.Focus())
	}
	if inside(a).Desk.All()[0].Lang() != nil {
		t.Fatal("language server attached")
	}
	if l := a.layout(); l.sideW != 0 {
		t.Fatalf("layout = %+v", l)
	}
	a.render()
}

func TestSingleBlocksOtherViews(t *testing.T) {
	ctrl := func(r rune) core.Key {
		return core.Key{
			Code:        r,
			Mod:         core.ModCtrl,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}
	}
	keys := []core.Key{ctrl('p'), ctrl('b'), ctrl('`'), ctrl('j'), ctrl('g'), ctrl('e'), ctrl('n'), ctrl('k'),
		{
			Code:        'i',
			Mod:         core.ModAlt,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Repeat:      false,
		}, {
			Code:        KeyF1,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}}
	for _, mode := range []core.EditMode{core.ModeNormal, core.ModeInsert} {
		a, _ := newSingleApp(t, "a.txt", "hello\n")
		if mode == core.ModeInsert {
			inside(a).EditKeys.StartInsert()
		}
		for _, k := range keys {
			a.core.HandleKey(k)
			if inside(a).Pal.Open() || a.areas.showSide || a.areas.showTerm || inside(a).Desk.Diff().On() || len(inside(a).Desk.All()) != 1 || inside(a).Regions.Focus() != core.FocusEditor {
				t.Fatalf("mode=%v %s opened something", mode, k)
			}
		}
		if len(*inside(a).Commands) != 0 {
			t.Fatal("palette commands are available")
		}
	}
	a, _ := newSingleApp(t, "a.txt", "hello\n")
	for _, c := range []string{"tree", "sh", "gd", "grep x", "e other.txt", "new"} {
		a.core.ExecCommand(c)
		if inside(a).Pal.Open() || a.areas.showSide || a.areas.showTerm || inside(a).Desk.Diff().On() || inside(a).Search.Open() || len(inside(a).Desk.All()) != 1 {
			t.Fatalf(":%s opened something", c)
		}
	}
}

func TestSingleQuitAndClose(t *testing.T) {
	a, _ := newSingleApp(t, "a.txt", "hello\n")
	if !isQuit(a.effectCmd(a.core.ExecCommand("q")...)) {
		t.Fatal(":q did not quit")
	}
	a, _ = newSingleApp(t, "a.txt", "hello\n")
	if !isQuit(a.effectCmd(a.core.Closing().Close(false)...)) {
		t.Fatal("closing the file did not quit")
	}
	a, _ = newSingleApp(t, "a.txt", "hello\n")
	inside(a).Desk.All()[0].Buf.Insert("x")
	if isQuit(a.effectCmd(a.core.Closing().Close(false)...)) {
		t.Fatal("closing a modified file quit without asking")
	}
	if isQuit(a.effectCmd(a.core.ExecCommand("q")...)) {
		t.Fatal(":q quit with unsaved changes")
	}
	if isQuit(a.effectCmd(a.core.HandleKey(textKey("n"))...)) || a.core.Facts().Cur.Text() == nil {
		t.Fatal("n quit")
	}
	a.core.Closing().Close(false)
	if !isQuit(a.effectCmd(a.core.HandleKey(textKey("y"))...)) {
		t.Fatal("y did not quit")
	}
}

func TestSingleNewFileCreatedOnSave(t *testing.T) {
	a, p := newSingleApp(t, "new.txt", "")
	if len(inside(a).Desk.All()) != 1 || inside(a).Desk.All()[0].Buf.Text() != "" {
		t.Fatal("not an empty buffer")
	}
	if _, err := os.Stat(p); err == nil {
		t.Fatal("file created before saving")
	}
	inside(a).Desk.All()[0].Buf.Insert("hi")
	if !isQuit(a.effectCmd(a.core.ExecCommand("wq")...)) {
		t.Fatal(":wq did not quit")
	}
	got, err := os.ReadFile(p)
	if err != nil || string(got) != "hi\n" && string(got) != "hi" {
		t.Fatalf("file = %q, %v", got, err)
	}
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}
