package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

func TestSendContextPreview(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	a := mustNew(dir, f)
	a.w, a.h = 100, 30
	a.pushSizes()
	if a.core.Agents().SendContext(); inside(a).Agent.Context() == nil || !strings.HasPrefix(inside(a).Agent.Context().Text, "a.txt:1\n") {
		t.Fatalf("ctx = %+v", inside(a).Agent.Context())
	}
	a.core.HandleKey(core.Key{
		Code:        KeyEsc,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Agent.Context() != nil {
		t.Errorf("esc did not close preview")
	}
	b := a.core.Facts().Cur.Text().Buf
	b.SelectRange(core.Pos{Row: 0, Col: 1}, core.Pos{Row: 1, Col: 2})
	a.core.Agents().SendContext()
	if inside(a).Agent.Context() == nil || !strings.HasPrefix(inside(a).Agent.Context().Text, "a.txt:1-2\n```\nne\ntw\n```") {
		t.Errorf("selection ctx = %+v", inside(a).Agent.Context())
	}
	if len(a.render()) == 0 {
		t.Errorf("empty view")
	}
}
