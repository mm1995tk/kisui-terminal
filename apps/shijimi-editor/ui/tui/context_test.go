package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

func TestSendContextPreview(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	a := mustNew(dir, f)
	a.w, a.h = 100, 30
	a.pushSizes()
	if a.core.SendContext(); a.core.Ctx == nil || !strings.HasPrefix(a.core.Ctx.Text, "a.txt:1\n") {
		t.Fatalf("ctx = %+v", a.core.Ctx)
	}
	a.core.HandleKey(input.Key{
		Code:        KeyEsc,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.core.Ctx != nil {
		t.Errorf("esc did not close preview")
	}
	b := a.core.CurText().Buf
	b.SelectRange(core.Pos{Row: 0, Col: 1}, core.Pos{Row: 1, Col: 2})
	a.core.SendContext()
	if a.core.Ctx == nil || !strings.HasPrefix(a.core.Ctx.Text, "a.txt:1-2\n```\nne\ntw\n```") {
		t.Errorf("selection ctx = %+v", a.core.Ctx)
	}
	if len(a.render()) == 0 {
		t.Errorf("empty view")
	}
}
