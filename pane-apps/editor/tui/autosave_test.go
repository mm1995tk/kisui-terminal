package tui_test

import (
	"os"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui"
)

func TestScheduleAutoSave(t *testing.T) {
	a := newTestApp(t, "one\n")
	inside(a).Cfg.Editor.AutoSaveDelay = time.Millisecond
	tb := a.core.Facts().Cur.Text()

	// no edit: nothing is scheduled
	if _, cmd := a.Update(core.Key{
		Code:        tui.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	}); cmd != nil && tb.Timed() != 0 {
		t.Fatal("scheduled without an edit")
	}

	// an edit schedules a timer; running it yields the save message
	keys(a, "i")
	_, cmd := a.Update(textKey("x"))
	if cmd == nil || tb.Timed() != tb.Buf.Version {
		t.Fatalf("edit did not schedule auto-save (autoVer=%d, version=%d)", tb.Timed(), tb.Buf.Version)
	}
	var msg core.AutoSaveDue
	found := false
	for _, m := range collect(cmd) {
		if am, ok := m.(core.AutoSaveDue); ok {
			msg, found = am, true
		}
	}
	if !found {
		t.Fatal("no AutoSaveDue produced")
	}

	// same Version: not scheduled twice
	if _, cmd := a.Update(tea.WindowSizeMsg{Width: 100, Height: 30}); len(collect(cmd)) != 0 {
		t.Fatal("timer re-registered for an unchanged version")
	}

	a.Update(msg)
	if b, _ := os.ReadFile(tb.Buf.Path); string(b) != "xone\n" {
		t.Fatalf("not saved: %q", b)
	}
}

func TestAutoSaveDisabled(t *testing.T) {
	a := newTestApp(t, "one\n")
	inside(a).Cfg.Editor.AutoSave = false
	keys(a, "i")
	_, cmd := a.Update(textKey("x"))
	for _, m := range collect(cmd) {
		if _, ok := m.(core.AutoSaveDue); ok {
			t.Fatal("scheduled while disabled")
		}
	}
}
