package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// In a list to choose a row from, Ctrl+J goes down and Ctrl+K goes up (the
// arrows stay); Ctrl+N and Ctrl+P do nothing there. A list in front takes
// Ctrl+K before the input's "delete to the end of the line".
func TestListRowKeysAreCtrlJK(t *testing.T) {
	ctrlJ, ctrlK := keys.Key{
		Code:        'j',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}, keys.Key{
		Code:        'k',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlN, ctrlP := keys.Key{
		Code:        'n',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}, keys.Key{
		Code:        'p',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	a := newCoreAt(t.TempDir(), "")
	a.Pal.Pick(msg.Msg{Key: "", Args: nil}, []PaletteItem{{
		Label:   msg.Msg{Key: "", Args: nil},
		Detail:  msg.Msg{Key: "", Args: nil},
		matched: nil,
		index:   0,
	}, {
		Label:   msg.Msg{Key: "", Args: nil},
		Detail:  msg.Msg{Key: "", Args: nil},
		matched: nil,
		index:   0,
	}, {
		Label:   msg.Msg{Key: "", Args: nil},
		Detail:  msg.Msg{Key: "", Args: nil},
		matched: nil,
		index:   0,
	}}, nil)
	a.Pal.filter(a.Commands)
	for _, c := range []struct {
		key  keys.Key
		want int
	}{{key: ctrlJ, want: 1}, {key: ctrlJ, want: 2}, {key: ctrlK, want: 1}, {key: keys.Key{
		Code:        keys.KeyDown,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}, want: 2}, {key: keys.Key{
		Code:        keys.KeyUp,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}, want: 1}, {key: ctrlN, want: 0}, {key: ctrlP, want: 0}} {
		a.handlePaletteKey(c.key)
		if a.Pal.Sel != c.want {
			t.Fatalf("palette %v: Sel = %d, want %d", c.key, a.Pal.Sel, c.want)
		}
	}

	// The popup of the file shown, with the cursor on its word.
	f := filepath.Join(a.Root, "a.txt")
	os.WriteFile(f, []byte("x\n"), 0o644)
	a.OpenFile(f)
	completionPopup := CompletionPopup{
		Tab:   a.CurText(),
		Items: make([]lspdata.CompletionItem, 3),
		start: buffer.Pos{Row: 0, Col: 0},
		All:   nil,
		Sel:   0,
	}
	a.Comp = &completionPopup
	for _, c := range []struct {
		key  keys.Key
		want int
	}{{key: ctrlN, want: 0}, {key: ctrlJ, want: 1}, {key: ctrlP, want: 1}, {key: ctrlK, want: 0}} {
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
	a.handlePaletteKey(keys.Key{
		Code:        'k',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if got := a.Pal.Input.Value(); got != "foo" {
		t.Errorf("Ctrl+K in a prompt: %q, want %q", got, "foo")
	}
}
