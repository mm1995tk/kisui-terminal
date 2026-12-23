package core

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
)

func TestSendContextLineSelection(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	a := newCoreAt(dir, f)
	b := a.CurText().Buf
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 2, Col: 0})
	a.SendContext()
	want := "a.txt:1-2\n```\none\ntwo\n```\n"
	if a.Agent.Context == nil || a.Agent.Context.Text != want {
		t.Fatalf("got %+v want %q", a.Agent.Context, want)
	}

	// Enter opens the terminal panel, moves the keys there and pastes the text
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	front := a.port.(*testFront)
	if a.Agent.Context != nil || !front.term || a.Focus != FocusTerminal || !slices.Equal(front.termPasted, []string{want}) {
		t.Errorf("box %v, panel %v, focus %v, pasted %q", a.Agent.Context, front.term, a.Focus, front.termPasted)
	}
}

func TestSendReviewCommentsRelativeToRoot(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.GitTop = a.Root
	a.Root = filepath.Join(a.GitTop, "sub")
	if got := a.ReviewToRoot("sub/pkg/x.go"); got != "pkg/x.go" {
		t.Errorf("got %q", got)
	}
}
