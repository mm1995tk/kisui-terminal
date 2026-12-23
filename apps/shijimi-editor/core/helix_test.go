package core

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
)

func pressKeys(a *Core, ks ...string) {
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

func newCoreWithText(t *testing.T, content string) *Core {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte(content), 0o644)
	a := newCoreAt(dir, p)
	resized(a, 100, 30)
	return a
}

func TestHelixLineOps(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	b := a.CurText().Buf
	pressKeys(a, "2", "g")
	if b.Cur.Row != 1 {
		t.Fatalf("2g -> row %d", b.Cur.Row)
	}
	pressKeys(a, "x", "d")
	if got := b.Text(); got != "one\nthree\n" {
		t.Fatalf("xd -> %q", got)
	}
	pressKeys(a, "g", "g", "P")
	if got := b.Text(); got != "two\none\nthree\n" {
		t.Fatalf("ggP -> %q", got)
	}
	pressKeys(a, "u", "u")
	if got := b.Text(); got != "one\ntwo\nthree\n" {
		t.Fatalf("uu -> %q", got)
	}
}

func TestHelixWordChangeAndInsert(t *testing.T) {
	a := newCoreWithText(t, "foo bar\n")
	b := a.CurText().Buf
	pressKeys(a, "w")
	if got := b.SelectedText(); got != "foo " {
		t.Fatalf("w selects %q", got)
	}
	pressKeys(a, ";", "g", "h", "e", "c")
	pressKeys(a, "b", "a", "z", "esc")
	if got := b.Text(); got != "baz bar\n" {
		t.Fatalf("ec -> %q", got)
	}
	pressKeys(a, "A", "!", "esc", "o", "x", "esc")
	if got := b.Text(); got != "baz bar!\nx\n" {
		t.Fatalf("A/o -> %q", got)
	}
}

func TestCmdline(t *testing.T) {
	a := newCoreWithText(t, "a\nb\nc\n")
	b := a.CurText().Buf
	pressKeys(a, ":")
	if a.Cmd.Open {
		t.Fatal(": opened the command line")
	}
	a.Focus = FocusExplorer
	a.Cmd.open("#", a.CurText()) // Go to line, from the palette, chosen while the tree has the focus
	pressKeys(a, "3", "enter")
	if b.Cur.Row != 2 {
		t.Fatalf("Go to line 3 -> row %d", b.Cur.Row)
	}
	if a.Focus != FocusEditor {
		t.Errorf("Go to line left the focus on %v", a.Focus)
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
	b := a.CurText().Buf
	a.Update(textKey("3gx"))
	if b.SelectedText() != "c\n" {
		t.Fatalf("grouped runes -> %+v %q", b.Cur, b.SelectedText())
	}
}

func TestHelixMultiCursor(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	b := a.CurText().Buf
	pressKeys(a, "C", "C")
	if len(b.Extra()) != 2 {
		t.Fatalf("cursors = %d", len(b.Extra())+1)
	}
	pressKeys(a, "i", "X", "Y", "esc")
	if got := b.Text(); got != "XYone\nXYtwo\nXYthree\n" {
		t.Fatalf("insert -> %q", got)
	}
	pressKeys(a, "h", "h", "d")
	if got := b.Text(); got != "Yone\nYtwo\nYthree\n" {
		t.Fatalf("hhd -> %q", got)
	}
	pressKeys(a, "c", "-", "esc")
	if got := b.Text(); got != "-one\n-two\n-three\n" {
		t.Fatalf("c -> %q", got)
	}
	pressKeys(a, ",")
	if b.HasExtra() {
		t.Fatal(", should collapse to one cursor")
	}
	a.Update(altKey("C"))
	if !b.HasExtra() || b.Cur.Row != 1 {
		t.Fatalf("alt+C -> extra=%v row=%d", b.HasExtra(), b.Cur.Row)
	}
}

func TestHelixSelectRegex(t *testing.T) {
	a := newCoreWithText(t, "a1 b2\nc3\n")
	b := a.CurText().Buf
	pressKeys(a, "%", "s")
	for _, r := range `\d` {
		pressKeys(a, string(r))
	}
	pressKeys(a, "enter", "c", "#", "esc")
	if got := b.Text(); got != "a# b#\nc#\n" {
		t.Fatalf("got %q", got)
	}
}

func TestAutoCloseBracketHelixInsert(t *testing.T) {
	a := newCoreWithText(t, "")
	b := a.CurText().Buf
	pressKeys(a, "i", "{")
	if got := b.Text(); got != "{}" || b.Cur.Col != 1 {
		t.Fatalf("text = %q cur = %v", got, b.Cur)
	}
	a.Update(keys.Key{
		Code:        keys.KeyBackspace,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if got := b.Text(); got != "" {
		t.Fatalf("after backspace = %q", got)
	}
}

func TestAutoCloseBracketInsertMode(t *testing.T) {
	a := newCoreWithText(t, "")
	a.Helix.Mode = ModeInsert
	b := a.CurText().Buf
	pressKeys(a, "(", ")")
	if got := b.Text(); got != "()" || b.Cur.Col != 2 {
		t.Fatalf("text = %q cur = %v", got, b.Cur)
	}
}

func TestHelixMatchTextObjects(t *testing.T) {
	a := newCoreWithText(t, "foo (bar baz) \"q r\"\n")
	b := a.CurText().Buf
	b.SetCursor(0, 6, false)
	pressKeys(a, "m", "i", "(")
	if got := b.SelectedText(); got != "bar baz" {
		t.Fatalf("mi( = %q", got)
	}
	pressKeys(a, "esc")
	b.SetCursor(0, 6, false)
	pressKeys(a, "m", "a", ")")
	if got := b.SelectedText(); got != "(bar baz)" {
		t.Fatalf("ma) = %q", got)
	}
	pressKeys(a, "esc")
	b.SetCursor(0, 16, false)
	pressKeys(a, "m", "i", "\"")
	if got := b.SelectedText(); got != "q r" {
		t.Fatalf("mi\" = %q", got)
	}
	pressKeys(a, "esc")
	b.SetCursor(0, 1, false)
	pressKeys(a, "m", "a", "w")
	if got := b.SelectedText(); got != "foo " {
		t.Fatalf("maw = %q", got)
	}
	// select mode works too
	pressKeys(a, "esc")
	b.SetCursor(0, 6, false)
	pressKeys(a, "v", "m", "i", "w")
	if got := b.SelectedText(); got != "bar" {
		t.Fatalf("v miw = %q", got)
	}
	// not found keeps the selection and reports it
	pressKeys(a, "m", "i", "[")
	if got := b.SelectedText(); got != "bar" || a.Status.Msg.IsZero() {
		t.Fatalf("mi[ = %q msg %q", got, a.Status.Msg)
	}
}

func TestHelixMatchTextObjectMultiCursor(t *testing.T) {
	a := newCoreWithText(t, "ab cd\nef gh\n")
	b := a.CurText().Buf
	b.SetCursor(0, 0, false)
	b.CopySelection(1)
	pressKeys(a, "m", "i", "w")
	if !b.HasExtra() {
		t.Fatal("lost the extra cursor")
	}
	var got []string
	b.ForEachCursor(func() { got = append(got, b.SelectedText()) })
	if len(got) != 2 || got[0] != "ab" && got[0] != "ef" || got[1] != "ab" && got[1] != "ef" || got[0] == got[1] {
		t.Fatalf("selections = %q", got)
	}
}
