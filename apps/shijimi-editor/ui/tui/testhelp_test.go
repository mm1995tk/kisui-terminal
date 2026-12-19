package tui

import (
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	uicfg "github.com/mm1995tk/shijimi-editor/ui/internal/config"
	tuicfg "github.com/mm1995tk/shijimi-editor/ui/tui/config"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

func TestMain(m *testing.M) {
	// The assertions read the Japanese strings, so the tests run with
	// ui-language = "ja" in an otherwise empty config directory (which also
	// keeps the developer's own config out of the tests).
	cfgDir, err := os.MkdirTemp("", "shijimi-ui-test")
	if err != nil {
		panic(err)
	}
	if err := os.MkdirAll(filepath.Join(cfgDir, "shijimi-editor"), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "shijimi-editor", "config.toml"), []byte("ui-language = \"ja\"\n"), 0o644); err != nil {
		panic(err)
	}
	// The folders the tests make are trusted (see trust.go), so that their
	// project settings are read; the tests of trust use a state directory of
	// their own.
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		panic(err)
	}
	state := filepath.Join(cfgDir, ".local", "state", "shijimi-editor")
	if err := os.MkdirAll(state, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(state, "trusted-folders"), []byte(tmp+"\n"), 0o644); err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", cfgDir)
	os.Setenv("HOME", cfgDir)
	// a test that changes HOME keeps the trusted folders
	os.Setenv("XDG_STATE_HOME", filepath.Join(cfgDir, ".local", "state"))
	i18n.SetLang(i18n.Japanese)
	code := m.Run()
	os.RemoveAll(cfgDir)
	os.Exit(code)
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// gitDiffApp makes a repository with a committed file a.txt (a..e) whose
// working copy has "b" removed and "x" added after "d", plus an untracked file.
func gitDiffApp(t *testing.T) (*App, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("a\nb\nc\nd\ne\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	os.WriteFile(file, []byte("a\nc\nd\nx\ne\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("n1\nn2\n"), 0o644)
	a := mustNew(dir, file)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.core.Gd.On = true
	a.core.Gd.Base = core.BaseHead
	a.core.ApplyChanges(core.LoadChanges(a.core.Gd.Gen, a.core.Root, core.BaseHead, nil).(core.ChangesLoadedMsg))
	return a, file
}

func openNewFile(t *testing.T, a *App) *core.DiffView {
	t.Helper()
	for i, f := range a.core.Gd.Files {
		if f.Path() == "new.txt" {
			a.core.Gd.Sel = i
		}
	}
	a.core.OpenChange(a.core.Gd.File())
	dv := a.core.DiffFor(a.core.CurText())
	if dv == nil {
		t.Fatal("no diff view")
	}
	return dv
}

var (
	ctrlD = input.Key{
		Code:        'd',
		Mod:         input.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlU = input.Key{
		Code:        'u',
		Mod:         input.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
)

var (
	ctrlAltD = input.Key{
		Code:        'd',
		Mod:         input.ModCtrl | input.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlAltU = input.Key{
		Code:        'u',
		Mod:         input.ModCtrl | input.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
)

func keys(a *App, ks ...string) {
	for _, k := range ks {
		var m input.Key
		switch k {
		case "esc":
			m = input.Key{
				Code:        KeyEscape,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			}
		case "enter":
			m = input.Key{
				Code:        KeyEnter,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			}
		case "space":
			m = input.Key{
				Code:        KeySpace,
				Text:        " ",
				ShiftedCode: 0,
				BaseCode:    0,
				Mod:         0,
				Repeat:      false,
			}
		default:
			m = textKey(k)
		}
		a.Update(m)
	}
}

// textKey is a key press that types s (several runes arrive as one message).
func textKey(s string) input.Key {
	r, _ := utf8.DecodeRuneInString(s)
	if utf8.RuneCountInString(s) > 1 {
		r = KeyExtended
	}
	return input.Key{
		Code:        r,
		Text:        s,
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	}
}

// altKey is Alt held with the key that types s.
func altKey(s string) input.Key {
	r, _ := utf8.DecodeRuneInString(s)
	return input.Key{
		Code:        r,
		Mod:         input.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
}

func newTestApp(t *testing.T, content string) *App {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte(content), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return a
}

func newGoApp(t *testing.T, src string) (*App, *core.Tab) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.go")
	os.WriteFile(p, []byte(src), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return a, a.core.CurText()
}

const goplsHover = "```go\nfunc Println(a ...any) (n int, err error)\n```\n\n---\n\nPrintln formats using the default formats for its operands and writes to standard output. See `fmt` for [details](https://pkg.go.dev/fmt).\n"

var backslash = input.Key{
	Code:        '\\',
	Text:        "\\",
	ShiftedCode: 0,
	BaseCode:    0,
	Mod:         0,
	Repeat:      false,
}

const mdSample = "# 見出し\n\n段落に **太字** と `code` と [リンク](http://x)。\n\n- 項目1\n- 項目2\n  - 入れ子\n\n1. 一\n2. 二\n\n```go\nfunc main() {}\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```mermaid\ngraph TD; A-->B\n```\n"

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, image.NewRGBA(image.Rect(0, 0, w, h)))
	f.Close()
}

func paneTab(src string) *core.Tab {
	b := core.NewBuffer()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return core.NewTab(b)
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// prApp makes a repository whose branch "feature" is the head of pull
// request #7 against "main": a.txt (lines 1..20) has line 10 changed and
// b.txt is added. The working tree equals the head commit, and diff mode
// compares with the pull request's base.
func prApp(t *testing.T) (*App, string) {
	t.Helper()
	return prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return lines
	})
}

// prAppWith is prApp with the pull request's a.txt made by edit from the
// base's 20 lines (linea … linet).
func prAppWith(t *testing.T, edit func(lines []string) []string) (*App, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	var lines []string
	for i := 1; i <= 20; i++ {
		lines = append(lines, "line"+string(rune('a'+i-1)))
	}
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	gitIn(t, dir, "checkout", "-q", "-b", "feature")
	lines = edit(lines)
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b1\nb2\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "change")
	a := mustNew(dir, file)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	info := core.PrInfo{
		ID:          "PR_1",
		Number:      7,
		Title:       "t",
		State:       "OPEN",
		BaseRefName: "main",
		HeadRefName: "feature",
		HeadRefOid:  gitOut(t, dir, "rev-parse", "HEAD"),
		URL:         "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	a.core.ShowDiff(core.BasePR, pr)
	a.core.ApplyChanges(core.LoadChanges(a.core.Gd.Gen, a.core.Root, core.BasePR, pr).(core.ChangesLoadedMsg))
	a.core.Focus = core.FocusEditor
	return a, file
}

func writeFiles(t *testing.T, dir string, names ...string) []string {
	t.Helper()
	ps := make([]string, len(names))
	for i, n := range names {
		ps[i] = filepath.Join(dir, n)
		if err := os.WriteFile(ps[i], []byte(n+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return ps
}

// splitApp is an app with a.txt open on the left and b.txt on the right.
func splitApp(t *testing.T) (*App, []string) {
	t.Helper()
	a := newTestApp(t, "one\n")
	ps := writeFiles(t, a.core.Root, "b.txt", "c.txt")
	a.Update(input.Key{
		Code:        KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.core.OpenFile(ps[0])
	a.core.TrackLast()
	a.core.OpenFile(a.core.Tabs[0].Path())
	a.core.TrackLast()
	keys(a, "space", "w", "v")
	return a, ps
}

// appOf is an App around c, for a Core made by hand: c is drawn by the App it
// returns.
func appOf(c *core.Core) *App {
	app := App{
		core:     c,
		caret:    nil,
		cellSize: nil,
		w:        0,
		h:        0,
		term:     nil,
		hsel: hoverSel{
			text:     "",
			dragging: false,
			on:       false,
			a:        core.HoverPt{Row: 0, Col: 0},
			b:        core.HoverPt{Row: 0, Col: 0},
		},
		hview: hoverViewCache{
			text:  "",
			diags: nil,
			boxW:  0,
			boxH:  0,
			fill:  false,
			gen:   0,
			v:     core.HoverView{Width: 0, Height: 0},
			ok:    false,
		},
		toast: copiedToast{seq: 0, on: false},
		mux: muxPane{
			b:          nil,
			resolved:   false,
			cfg:        nil,
			id:         "",
			visible:    false,
			offTold:    false,
			newBackend: nil,
			parents:    nil,
			gui:        nil,
		},
		areas: areaSizes{
			showSide:    false,
			showTerm:    false,
			sideW:       0,
			panelH:      0,
			previewPct:  0,
			diffLeftPct: 0,
			explorerPct: 0,
			resizeMode:  false,
			resizing:    0,
		},
		ptr: pointerState{
			capture:    0,
			lastClick:  click{x: 0, y: 0, at: time.Time{}},
			dragButton: false,
			wheelAxis: wheelLock{
				last:       time.Time{},
				horizontal: false,
				otherSince: time.Time{},
				otherLast:  time.Time{},
				otherCount: 0,
				now:        nil,
			},
		},
		askReleases: false,
		quitting:    false,
		later:       nil,
		report: fileReport{to: nil, last: ctl.PrimaryFile{
			File:       "",
			Diff:       nil,
			Restricted: false,
			Git:        nil,
		}, done: false},
	}
	a := &app
	c.SetPort(a)
	return a
}

// appWithTabs is an App whose editor, made by New on an empty folder, shows
// tabs with the focus on the editor; cfg, when not nil, takes the place of the
// configuration read.
func appWithTabs(t *testing.T, cfg *config.Config, tabs ...*core.Tab) *App {
	t.Helper()
	a := mustNew(t.TempDir(), "")
	if cfg != nil {
		a.core.Cfg = cfg
	}
	a.core.Tabs = tabs
	a.core.Active = 0
	a.core.SetFocus(core.FocusEditor)
	return a
}

// mustNew is New for a configuration that must be valid.
func mustNew(dir, file string) *App {
	a, err := New(dir, file, testBuild())
	if err != nil {
		panic(err)
	}
	return a
}

// testBuild is the Build of the TUI: it reads the settings the UIs share and its own.
func testBuild() core.Build {
	return core.Build{
		Version: "dev",
		Config:  config.Options{Sections: []config.Section{uicfg.Section, tuicfg.Section(false)}, DirSuffix: "", NoProject: false},
	}
}
