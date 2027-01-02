package tui_test

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Space p has pasted before the next key comes.
func TestSpacePPastesAtOnce(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"pbcopy": "exit 0", "pbpaste": "printf XY"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	a := newTestApp(t, "ab\n")
	for _, r := range " p" {
		a.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if got := inside(a).Desk.CurText().Buf.Text(); got != "aXYb\n" {
		t.Errorf("pasted %q", got)
	}
}
