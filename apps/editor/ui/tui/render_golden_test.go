package tui

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// These tests pin what render() draws for a few representative states, so that
// a change of core or of the TUI's drawing that is not meant to change the look
// can be checked not to.
//
// The frames are stored without escape sequences (colors are not compared) in
// testdata/render/<name>.txt. After an intended change of the look, rewrite
// them with
//
//	go test ./ui/tui -run TestRenderGolden -update
//
// and look at the diff.
var updateGolden = flag.Bool("update", false, "rewrite the golden files of TestRenderGolden")

// goldenFrame is what a.render() draws, as plain text with trailing spaces
// trimmed and the temporary directory replaced by <root>.
func goldenFrame(a *App) string {
	rows := strings.Split(ansi.Strip(a.render()), "\n")
	for i, r := range rows {
		rows[i] = strings.TrimRight(r, " ")
	}
	s := strings.Join(rows, "\n") + "\n"
	return strings.ReplaceAll(s, *inside(a).Root, "<root>")
}

func checkGolden(t *testing.T, name string, a *App) {
	t.Helper()
	got := goldenFrame(a)
	path := filepath.Join("testdata", "render", name+".txt")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (create it with -update)", err)
	}
	if got != string(want) {
		t.Errorf("render differs from %s (rewrite with -update if intended)\n--- got ---\n%s--- want ---\n%s", path, got, want)
	}
}

const goldenSrc = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello\")\n\tfor i := 0; i < 3; i++ {\n\t\tfmt.Println(i)\n\t}\n}\n"

// goldenApp is a 100x30 editor on a.txt, a file with no language server, so the status line
// does not depend on what is installed. The UI language is fixed to Japanese.
func goldenApp(t *testing.T) *App {
	t.Helper()
	dict.SetLang(dict.Ja)
	t.Cleanup(func() { dict.SetLang(dict.Default) })
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte(goldenSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return a
}

func TestRenderGolden(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		checkGolden(t, "file", goldenApp(t))
	})

	t.Run("split", func(t *testing.T) {
		a := goldenApp(t)
		a.core.TwoPanes().Split()
		keys(a, "esc") // close the file picker the split opens
		a.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
		if !inside(a).Desk.IsSplit() {
			t.Fatal("the window is not split")
		}
		checkGolden(t, "split", a)
	})

	t.Run("completion", func(t *testing.T) {
		a := goldenApp(t)
		keys(a, "G", "o", "f", "m")
		cur := a.core.Facts().Cur.Text()
		// completing from the start of the word "fm" just typed
		start := core.Pos{Row: cur.Buf.Cur.Row, Col: cur.Buf.Cur.Col - len("fm")}
		a.Update(coretest.Completed(cur.Buf, start, []core.CompletionItem{
			{
				Label:            "fmt",
				Detail:           "package",
				Kind:             9,
				InsertText:       "",
				FilterText:       "",
				SortText:         "",
				TextEdit:         nil,
				InsertTextFormat: 0,
			},
			{
				Label:            "fmt.Println",
				Detail:           "func(a ...any)",
				Kind:             3,
				InsertText:       "",
				FilterText:       "",
				SortText:         "",
				TextEdit:         nil,
				InsertTextFormat: 0,
			},
			{
				Label:            "fmt.Sprintf",
				Detail:           "func(format string, a ...any) string",
				Kind:             3,
				InsertText:       "",
				FilterText:       "",
				SortText:         "",
				TextEdit:         nil,
				InsertTextFormat: 0,
			},
		}))
		if inside(a).LspUI.Completion() == nil {
			t.Fatal("no completion popup")
		}
		checkGolden(t, "completion", a)
	})

	t.Run("hover", func(t *testing.T) {
		a := goldenApp(t)
		keys(a, "j", "j", "j", "j", "j", "w", "l")
		*coretest.HoverParts(inside(a).LspUI).Text = goplsHover
		checkGolden(t, "hover", a)
	})

	t.Run("confirm", func(t *testing.T) {
		a := goldenApp(t)
		inside(a).Ask.Open(coretest.Question{Prompt: core.MsgS("a.txt を閉じますか？"), Yes: core.MsgS("Discard and close"), No: core.MsgS("Keep editing"), OnYes: nil, OnNo: nil, Discards: false})
		checkGolden(t, "confirm", a)
	})

	t.Run("palette-commands", func(t *testing.T) {
		a := goldenApp(t)
		*inside(a).Commands = []core.Command{{Name: core.MsgS("Save"), Key: core.MsgS("Ctrl+S"), Cmd: "", Ex: ""}, {Name: core.MsgS("Save As"), Key: core.MsgS("Ctrl+Shift+S"), Cmd: "", Ex: ""}, {Name: core.MsgS("Quit"), Key: core.MsgS("Ctrl+Q"), Cmd: "", Ex: ""}}
		inside(a).Pal.Show(*inside(a).Root, ">")
		keys(a, "s", "a")
		checkGolden(t, "palette-commands", a)
	})

	t.Run("tree-keys", func(t *testing.T) {
		a := goldenApp(t)
		a.core.SetFocus(core.FocusExplorer)
		keys(a, "?")
		checkGolden(t, "tree-keys", a)
	})

	t.Run("palette-files", func(t *testing.T) {
		a := goldenApp(t)
		inside(a).Pal.Show(*inside(a).Root, "")
		checkGolden(t, "palette-files", a)
	})

	t.Run("palette-prompt", func(t *testing.T) {
		a := goldenApp(t)
		inside(a).Pal.Ask(core.MsgS("名前"), "abc", func(string) []core.Effect { return nil })
		checkGolden(t, "palette-prompt", a)
	})

	t.Run("palette-pick", func(t *testing.T) {
		a := goldenApp(t)
		inside(a).Pal.Pick(core.MsgS("テーマ"), []core.PaletteItem{{Label: core.MsgS("dark"), Detail: core.MsgS("ダーク"), About: nil}, {Label: core.MsgS("light"), Detail: core.MsgS(""), About: nil}, {Label: core.MsgS("solar"), Detail: core.MsgS(""), About: nil}}, func(int) []core.Effect { return nil })
		keys(a, "l")
		checkGolden(t, "palette-pick", a)
	})

	t.Run("palette-nomatch", func(t *testing.T) {
		a := goldenApp(t)
		inside(a).Pal.Show(*inside(a).Root, "zzzzqqq")
		checkGolden(t, "palette-nomatch", a)
	})

	t.Run("search", func(t *testing.T) {
		a := goldenApp(t)
		drive(a, cmdOf(a, a.core.OpenSearchArgs("fmt", false)))
		if !inside(a).Search.Open() || len(inside(a).Search.Res().Hits) == 0 {
			t.Fatalf("search not showing hits: open=%v", inside(a).Search.Open())
		}
		checkGolden(t, "search", a)
	})

	t.Run("cmdline", func(t *testing.T) {
		a := goldenApp(t)
		keys(a, "%", "s", "w", "r", "i")
		if !inside(a).Cmd.IsOpen() {
			t.Fatal("the command line is not open")
		}
		checkGolden(t, "cmdline", a)
	})

	t.Run("find", func(t *testing.T) {
		a := goldenApp(t)
		drive(a, a.effectCmd(a.core.OpenFind(a.core.Facts().Cur.Tab, false)...))
		keys(a, "f", "m", "t")
		if !inside(a).Find.Open() {
			t.Fatal("the find box is not open")
		}
		checkGolden(t, "find", a)
	})

	t.Run("status", func(t *testing.T) {
		a := goldenApp(t)
		keys(a, "i", "x", "esc", "v", "l")
		inside(a).Status.Info(core.MsgS("保存しました"))
		checkGolden(t, "status", a)
	})

	t.Run("diff", func(t *testing.T) {
		// the branch name shows in the status line
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "init.defaultBranch")
		t.Setenv("GIT_CONFIG_VALUE_0", "main")
		a, _ := gitDiffApp(t)
		inside(a).Desk.Diff().Command("split")
		checkGolden(t, "diff", a)
	})
}

// render is the frame renderFrame draws, without the cursor.
func (a *App) render() string {
	a.fit()
	return a.renderFrameText()
}

// renderFrameText is the frame renderFrame draws from the state as it is, without
// fit first.
func (a *App) renderFrameText() string {
	frame, _ := a.renderFrame()
	return frame
}
func TestLineStates(t *testing.T) {
	a := goldenApp(t)
	keys(a, "i", "x", "esc")
	inside(a).Status.Say(core.MsgS("失敗"), true)

	if ti := a.core.Panes().Title(a.core.Facts().Cur.Tab); ti == nil || ti.Text != "a.txt" || !ti.Dirty {
		t.Errorf("title = %+v", ti)
	}
	if p := textPane(a.core, a.core.Facts().Cur.Tab, 40, 3); p.Title.Text != "a.txt" || !p.Title.Dirty {
		t.Errorf("pane title = %+v", p.Title)
	}
	s := a.core.StatusOf()
	if s.Mode != "NOR" || s.Msg.String() != "失敗" || !s.MsgErr || s.Position.String() != "1:2" {
		t.Errorf("status = %+v", s)
	}
	if ps := a.core.Popups(a.room(a.layout())); len(ps) != 0 {
		t.Errorf("lines are open: %+v", ps)
	}
	keys(a, "%", "s", "w", "q")
	if f := boxOf(t, a, core.PopupCmdline).Of.Fields[0]; f.Label != "s" || f.Text != "wq" || f.Cursor != 2 {
		t.Errorf("command line = %+v", f)
	}
}
