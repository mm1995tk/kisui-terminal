package tui_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

func newSingleApp(t *testing.T, name, content string) (*testApp, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if content != "" {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, err := newApp(tui.Options{Dir: "", File: p, Single: true, Preview: false, Build: testBuild()})
	if err != nil {
		t.Fatal(err)
	}
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return a, p
}

func TestSingleOpensOnlyThatFile(t *testing.T) {
	a, p := newSingleApp(t, "a.txt", "hello\n")
	if len(inside(a).Desk.All()) != 1 || inside(a).Desk.All()[0].Path() != p {
		t.Fatalf("tabs = %d", len(inside(a).Desk.All()))
	}
	if a.core.Facts().Layout.SideShown || inside(a).Regions.Focus() != core.FocusEditor || coretest.PullParts(inside(a).Pulls).Repo.Top != "" {
		t.Fatalf("side=%v focus=%v", a.core.Facts().Layout.SideShown, inside(a).Regions.Focus())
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
			Code:        tui.KeyF1,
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
			if inside(a).Pal.Open() || a.core.Facts().Layout.SideShown || a.core.Facts().Layout.TermShown || inside(a).Desk.Diff().On() || len(inside(a).Desk.All()) != 1 || inside(a).Regions.Focus() != core.FocusEditor {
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
		if inside(a).Pal.Open() || a.core.Facts().Layout.SideShown || a.core.Facts().Layout.TermShown || inside(a).Desk.Diff().On() || inside(a).Search.Open() || len(inside(a).Desk.All()) != 1 {
			t.Fatalf(":%s opened something", c)
		}
	}
}

func TestSingleQuitAndClose(t *testing.T) {
	a, _ := newSingleApp(t, "a.txt", "hello\n")
	a.core.ExecCommand("q")
	if !isQuit(a.settle()) {
		t.Fatal(":q did not quit")
	}
	a, _ = newSingleApp(t, "a.txt", "hello\n")
	a.core.Closing().Close(false)
	if !isQuit(a.settle()) {
		t.Fatal("closing the file did not quit")
	}
	a, _ = newSingleApp(t, "a.txt", "hello\n")
	inside(a).Desk.All()[0].Buf.Insert("x")
	a.core.Closing().Close(false)
	if isQuit(a.settle()) {
		t.Fatal("closing a modified file quit without asking")
	}
	a.core.ExecCommand("q")
	if isQuit(a.settle()) {
		t.Fatal(":q quit with unsaved changes")
	}
	if isQuit(keys(a, "n")) || a.core.Facts().Cur.Text() == nil {
		t.Fatal("n quit")
	}
	a.core.Closing().Close(false)
	if !isQuit(keys(a, "y")) {
		t.Fatal("y did not quit")
	}
}

// Opened with its preview, a Markdown file has it beside its text.
func TestSingleStartsWithThePreview(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.md")
	if err := os.WriteFile(p, []byte("# Title\n\n- item\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := newApp(tui.Options{Dir: "", File: p, Single: true, Preview: true, Build: testBuild()})
	if err != nil {
		t.Fatal(err)
	}
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if s := ansi.Strip(a.render()); !strings.Contains(s, "• item") || !strings.Contains(s, "- item") {
		t.Errorf("no preview beside the text:\n%s", s)
	}
}

// A mistake in the settings is an error, and there is no app.
func TestMistakeInTheSettings(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, "shijimi-editor", "config.toml")
	if err := errors.Join(os.MkdirAll(filepath.Dir(config), 0o755), os.WriteFile(config, []byte("[editor]\ntheme = 1\n"), 0o644)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", home)
	_, err := newApp(tui.Options{Dir: t.TempDir(), File: "", Single: false, Preview: false, Build: testBuild()})
	if _, ok := errors.AsType[*core.ConfigError](err); !ok {
		t.Errorf("err = %v, want a *core.ConfigError", err)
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
	a.core.ExecCommand("wq")
	if !isQuit(a.settle()) {
		t.Fatal(":wq did not quit")
	}
	got, err := os.ReadFile(p)
	if err != nil || string(got) != "hi\n" && string(got) != "hi" {
		t.Fatalf("file = %q, %v", got, err)
	}
}

func isQuit(cmd tea.Cmd) bool {
	return slices.ContainsFunc(collect(cmd), func(m tea.Msg) bool {
		_, ok := m.(tea.QuitMsg)
		return ok
	})
}
