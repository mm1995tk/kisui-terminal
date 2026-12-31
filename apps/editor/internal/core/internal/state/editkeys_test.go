package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

func pressKeys(a *State, ks ...string) {
	for _, k := range ks {
		var m keys.Key
		switch k {
		case "esc":
			m = keys.Key{
				Code:        keys.KeyEscape,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			}
		case "enter":
			m = keys.Key{
				Code:        keys.KeyEnter,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			}
		case "up", "down":
			m = keys.Key{
				Code:        map[string]rune{"up": keys.KeyUp, "down": keys.KeyDown}[k],
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			}
		case "ctrl+c", "ctrl+k", "ctrl+o", "ctrl+q":
			m = keys.Key{
				Code:        rune(k[len(k)-1]),
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         keys.ModCtrl,
				Repeat:      false,
			}
		case "space":
			m = keys.Key{
				Code:        keys.KeySpace,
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
func textKey(s string) keys.Key {
	r, _ := utf8.DecodeRuneInString(s)
	if utf8.RuneCountInString(s) > 1 {
		r = keys.KeyExtended
	}
	return keys.Key{
		Code:        r,
		Text:        s,
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	}
}

// altKey is Alt held with the key that types s.
func altKey(s string) keys.Key {
	r, _ := utf8.DecodeRuneInString(s)
	return keys.Key{
		Code:        r,
		Mod:         keys.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
}

func newCoreWithText(t *testing.T, content string) *State {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte(content), 0o644)
	a := newCoreAt(dir, p)
	resized(a, 100, 30)
	return a
}

func TestCmdline(t *testing.T) {
	a := newCoreWithText(t, "a\nb\nc\n")
	b := a.desk.CurText().Buf
	pressKeys(a, ":")
	if a.cmd.IsOpen() {
		t.Fatal(": opened the command line")
	}
	a.regions.SetFocus(regions.FocusExplorer)
	a.cmd.Open(cmdline.GoTo, "") // Go to line, from the palette, chosen while the tree has the focus
	pressKeys(a, "3", "enter")
	if b.Cur.Row != 2 {
		t.Fatalf("Go to line 3 -> row %d", b.Cur.Row)
	}
	if a.regions.Focus() != regions.FocusEditor {
		t.Errorf("Go to line left the focus on %v", a.regions.Focus())
	}
	pressKeys(a, "/", "b", "enter")
	if b.Cur.Row != 1 {
		t.Fatalf("/b -> %+v", b.Cur)
	}
	pressKeys(a, "i", "X", "esc")
	a.ExecCommand("w")
	data, _ := os.ReadFile(b.Path)
	if string(data) != "a\nXb\nc\n" {
		t.Fatalf("saved %q", data)
	}
}

func TestGroupedRunes(t *testing.T) {
	a := newCoreWithText(t, "a\nb\nc\n")
	b := a.desk.CurText().Buf
	a.Update(textKey("3gx"))
	if b.SelectedText() != "c\n" {
		t.Fatalf("grouped runes -> %+v %q", b.Cur, b.SelectedText())
	}
}

func TestEditKeysSelectRegex(t *testing.T) {
	a := newCoreWithText(t, "a1 b2\nc3\n")
	b := a.desk.CurText().Buf
	pressKeys(a, "%", "s")
	for _, r := range `\d` {
		pressKeys(a, string(r))
	}
	pressKeys(a, "enter", "c", "#", "esc")
	if got := b.Text(); got != "a# b#\nc#\n" {
		t.Fatalf("got %q", got)
	}
}

// unsupported reports whether the status line says that no server has the
// capability, which was asked for.
func unsupported(a *State, capability string) bool {
	m := a.status.Msg()
	return dicttest.Is(m, dict.Dict.LSPUnsupported) && strings.Contains(m.String(), capability)
}

// What the modal editing asks for reaches the rest of the editor.
func TestKeysReachTheEditor(t *testing.T) {
	for _, c := range []struct {
		name string
		keys []keys.Key
		did  func(a *State, f *testFront) bool
	}{
		{name: "K", keys: []keys.Key{textKey("K")}, did: func(a *State, _ *testFront) bool { return unsupported(a, "hoverProvider") }},
		{name: "gd", keys: []keys.Key{textKey("gd")}, did: func(a *State, _ *testFront) bool { return unsupported(a, "definitionProvider") }},
		{name: "gr", keys: []keys.Key{textKey("gr")}, did: func(a *State, _ *testFront) bool { return unsupported(a, "referencesProvider") }},
		{name: "ga", keys: []keys.Key{textKey("ga")}, did: func(a *State, _ *testFront) bool { return dicttest.Is(a.status.Msg(), dict.Dict.NoLast) }},
		{name: "]d", keys: []keys.Key{textKey("]d")}, did: func(a *State, _ *testFront) bool {
			return dicttest.Is(a.status.Msg(), dict.Dict.LSPNoDiagnosticsInFile)
		}},
		{name: "[d", keys: []keys.Key{textKey("[d")}, did: func(a *State, _ *testFront) bool {
			return dicttest.Is(a.status.Msg(), dict.Dict.LSPNoDiagnosticsInFile)
		}},
		{name: "]m", keys: []keys.Key{textKey("]m")}, did: func(a *State, _ *testFront) bool { return dicttest.Is(a.status.Msg(), dict.Dict.MarkNone) }},
		{name: "[m", keys: []keys.Key{textKey("[m")}, did: func(a *State, _ *testFront) bool { return dicttest.Is(a.status.Msg(), dict.Dict.MarkNone) }},
		{name: "zl", keys: []keys.Key{textKey("zl")}, did: func(a *State, _ *testFront) bool { return a.desk.CurText().Buf.ScrollCol > 0 && !a.desk.Follows() }},
		{name: "zlzh", keys: []keys.Key{textKey("zlzh")}, did: func(a *State, _ *testFront) bool { return a.desk.CurText().Buf.ScrollCol == 0 && !a.desk.Follows() }},
		{name: "/", keys: []keys.Key{textKey("/")}, did: func(a *State, _ *testFront) bool { return a.find.Open() }},
		{name: "%s", keys: []keys.Key{textKey("%s")}, did: func(a *State, _ *testFront) bool { return a.cmd.IsOpen() && a.cmd.Prefix().String() == "s" }},
		{name: "Space ?", keys: []keys.Key{textKey(" ?")}, did: func(a *State, _ *testFront) bool { return a.pal.Open() }},
		{name: "ctrl+c", keys: []keys.Key{ctrlKey('c')}, did: func(a *State, _ *testFront) bool {
			return strings.HasPrefix(a.desk.CurText().Buf.Text(), "// ") && a.desk.Follows()
		}},
		{name: "i super+f", keys: []keys.Key{textKey("i"), superKey('f')}, did: func(a *State, _ *testFront) bool { return a.find.Open() }},
		{name: "super+s", keys: []keys.Key{textKey("iab"), superKey('s')}, did: func(a *State, _ *testFront) bool {
			return !a.desk.CurText().Dirty() && a.editKeys.Mode() == editkeys.Insert
		}},
		{name: "i ctrl+x", keys: []keys.Key{textKey("i"), ctrlKey('x')}, did: func(a *State, _ *testFront) bool { return unsupported(a, "completionProvider") }},
		{name: "i ctrl+c ctrl+v", keys: []keys.Key{textKey("i"), ctrlKey('c'), ctrlKey('v')}, did: func(a *State, f *testFront) bool {
			a.Update(event.ClipboardRead{N: f.reads[0], Text: "", Err: event.NoClipboardError{}}) // Ctrl+V falls back on the register
			return f.clip == wideLine && strings.HasPrefix(a.desk.CurText().Buf.Text(), wideLine+wideLine)
		}},
	} {
		dir := t.TempDir()
		p := filepath.Join(dir, "a.zig") // a language with line comments, whose server is not installed
		os.WriteFile(p, []byte(wideLine+"x\n"), 0o644)
		t.Setenv("PATH", "")
		a, f := newTestCore(t, dir, p, 100, 30)
		f.push()
		for _, k := range c.keys {
			a.Update(k)
		}
		if !c.did(a, f) {
			t.Errorf("%s: status %+v, text %q, scroll %d, follow %v", c.name, a.status, a.desk.CurText().Buf.Text(), a.desk.CurText().Buf.ScrollCol, a.desk.Follows())
		}
	}
}

// wideLine is a line longer than the screen of the tests.
var wideLine = strings.Repeat("wide ", 60) + "\n"

func ctrlKey(r rune) keys.Key {
	return keys.Key{Code: r, Mod: keys.ModCtrl, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false}
}

func superKey(r rune) keys.Key {
	return keys.Key{Code: r, Mod: keys.ModSuper, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false}
}

// The keys that scroll half a page; with Alt they move the view only.
var (
	ctrlD    = ctrlKey('d')
	ctrlAltD = keys.Key{Code: 'd', Mod: keys.ModCtrl | keys.ModAlt, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false}
	ctrlAltU = keys.Key{Code: 'u', Mod: keys.ModCtrl | keys.ModAlt, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false}
)

// A step that "." repeats may open another file: the insert ends there, as it
// did when it was typed.
func TestDotStopsInAnotherFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.settings.Config.Keys = settings.Keys{Normal: nil, Insert: map[string]string{"A-left": "jump_backward"}, Select: nil}
	configuring.BindKeys(&a.editKeys, &a.status, a.settings.Config.Keys)
	first := a.desk.CurText()
	other := filepath.Join(a.root, "b.txt")
	os.WriteFile(other, []byte("two\n"), 0o644)
	a.files().Open(other)
	a.desk.MarkJump(a.desk.Cur()) // of b.txt
	a.desk.ShowHere(a.desk.All()[0])
	pressKeys(a, "i", "x")
	a.Update(keys.Key{Code: keys.KeyLeft, Mod: keys.ModAlt, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false})
	if a.desk.CurText().Buf.Path != other || a.editKeys.Mode() != editkeys.Insert {
		t.Fatalf("alt+left: %s, mode %v", a.desk.CurText().Buf.Path, a.editKeys.Mode())
	}
	pressKeys(a, "y", "esc")
	if first.Buf.Text() != "xone\n" || a.desk.CurText().Buf.Text() != "ytwo\n" {
		t.Fatalf("typed: %q, %q", first.Buf.Text(), a.desk.CurText().Buf.Text())
	}
}

// A step that "." repeats may close the file, or leave the pane with none: the
// insert ends there, and "." works again after it.
func TestDotStopsWhenNoFileIsShown(t *testing.T) {
	f4 := keys.Key{Code: keys.KeyF4, Mod: 0, ShiftedCode: 0, BaseCode: 0, Text: "", Repeat: false}
	a := newCoreWithText(t, "one\n")
	path := a.desk.CurText().Buf.Path
	a.settings.Config.Keys = settings.Keys{Normal: nil, Insert: map[string]string{"F4": ":bc"}, Select: nil}
	configuring.BindKeys(&a.editKeys, &a.status, a.settings.Config.Keys)
	pressKeys(a, "i", "x", "esc", "i")
	a.Update(f4) // asks about the unsaved change, and stays in insert mode
	pressKeys(a, "n", "esc")
	a.ExecCommand("w")
	pressKeys(a, ".")
	if a.desk.CurText() != nil || a.editKeys.Mode() != editkeys.Normal {
		t.Fatalf("the file is still shown: %v, mode %v", a.desk.CurText(), a.editKeys.Mode())
	}
	a.files().Open(path)
	a.SetFocus(regions.FocusEditor)
	pressKeys(a, "i", "y", "esc", ".")
	if got := a.desk.CurText().Buf.Text(); got != "yyxone\n" {
		t.Fatalf("the next repeat gives %q", got)
	}
}

// Typing opens the completion with one cursor, and not with several.
func TestTypingAtSeveralCursorsAsksNothing(t *testing.T) {
	a := withServer(t, "a\nb\n", func(string, json.RawMessage) any { return nil })
	pressKeys(a, "i")
	asked := func(s string) int {
		n := 0
		for _, e := range a.HandleKey(textKey(s)) {
			if _, ok := e.(event.RunLSP); ok {
				n++
			}
		}
		return n
	}
	if n := asked("w") + asked("o"); n == 0 {
		t.Error("one cursor: the completion was not asked for")
	}
	pressKeys(a, "esc", "C", "i")
	if n := asked("w") + asked("o"); n != 0 {
		t.Errorf("two cursors: asked %d times", n)
	}
	if got := a.desk.CurText().Buf.Text(); strings.Count(got, "wo") != 3 {
		t.Errorf("text %q", got)
	}
}

// What a key of the modal editing says goes to the status line.
func TestEditKeysSaysOnTheStatusLine(t *testing.T) {
	a := newCoreWithText(t, "foo\n")
	pressKeys(a, "m", "i", "[")
	if !dicttest.Is(a.status.Msg(), dict.Dict.EditingNotFoundC) {
		t.Errorf("status = %+v", a.status)
	}
}
