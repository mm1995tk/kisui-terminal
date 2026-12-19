package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// In a list to choose a row from, Ctrl+J goes down and Ctrl+K goes up (the
// arrows stay); Ctrl+N and Ctrl+P do nothing there. A list in front takes
// Ctrl+K before the input's "delete to the end of the line".
func TestListRowKeysAreCtrlJK(t *testing.T) {
	ctrlJ, ctrlK := input.Key{Code: 'j', Mod: input.ModCtrl}, input.Key{Code: 'k', Mod: input.ModCtrl}
	ctrlN, ctrlP := input.Key{Code: 'n', Mod: input.ModCtrl}, input.Key{Code: 'p', Mod: input.ModCtrl}
	a := newCoreAt(t.TempDir(), "")
	a.Pal.Pick(msg.Msg{}, []PaletteItem{{Label: msg.Msg{}}, {Label: msg.Msg{}}, {Label: msg.Msg{}}}, nil)
	a.Pal.filter(a.Commands)
	for _, c := range []struct {
		key  input.Key
		want int
	}{{ctrlJ, 1}, {ctrlJ, 2}, {ctrlK, 1}, {input.Key{Code: input.KeyDown}, 2}, {input.Key{Code: input.KeyUp}, 1}, {ctrlN, 0}, {ctrlP, 0}} {
		a.handlePaletteKey(c.key)
		if a.Pal.Sel != c.want {
			t.Fatalf("palette %v: Sel = %d, want %d", c.key, a.Pal.Sel, c.want)
		}
	}

	// The popup of the file shown, with the cursor on its word.
	f := filepath.Join(a.Root, "a.txt")
	os.WriteFile(f, []byte("x\n"), 0o644)
	a.OpenFile(f)
	a.Comp = &CompletionPopup{Tab: a.CurText(), Items: make([]lsp.CompletionItem, 3)}
	for _, c := range []struct {
		key  input.Key
		want int
	}{{ctrlN, 0}, {ctrlJ, 1}, {ctrlP, 1}, {ctrlK, 0}} {
		a.handleCompletionKey(c.key)
		if a.Comp.Sel != c.want {
			t.Fatalf("completion %v: Sel = %d, want %d", c.key, a.Comp.Sel, c.want)
		}
	}
}

// A text prompt (Palette.Ask) has no list, so Ctrl+K stays the input's
// "delete to the end of the line".
func TestPromptKeepsCtrlKEditing(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.Pal.Ask(msg.S("name"), "foo bar", func(string) []Effect { return nil })
	a.Pal.Input.SetCursor(3)
	a.handlePaletteKey(input.Key{Code: 'k', Mod: input.ModCtrl})
	if got := a.Pal.Input.Value(); got != "foo" {
		t.Errorf("Ctrl+K in a prompt: %q, want %q", got, "foo")
	}
}
