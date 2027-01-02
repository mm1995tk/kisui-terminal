package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A folder that is not trusted shows the question over the screen; after
// Don't trust, the status line says restricted mode.
func TestTrustQuestionAndRestrictedStatus(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[editor]\n"), 0o644)
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte("a\n"), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	frame := a.render()
	if !strings.Contains(frame, "Don't trust") || !strings.Contains(frame, "Trust parent folder") {
		t.Fatalf("the question is not shown:\n%s", frame)
	}
	keys(a, "esc")
	frame = a.render()
	if strings.Contains(frame, "Don't trust") {
		t.Fatalf("the question is still shown:\n%s", frame)
	}
	if !strings.Contains(frame, "Restricted Mode") && !strings.Contains(frame, "制限モード") {
		t.Fatalf("the status line does not say restricted mode:\n%s", frame)
	}
}

// In a short pane the rows to pick stay on the screen.
func TestTrustQuestionInAShortPane(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".shijimi-editor"), 0o755)
	os.WriteFile(filepath.Join(dir, ".shijimi-editor", "config.toml"), []byte("[editor]\n"), 0o644)
	p := filepath.Join(dir, "a.txt")
	os.WriteFile(p, []byte("a\n"), 0o644)
	a := mustNew(dir, p)
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 9})
	frame := a.render()
	for _, s := range []string{"Trust parent folder", "Don't trust"} {
		if !strings.Contains(frame, s) {
			t.Fatalf("%q is not shown:\n%s", s, frame)
		}
	}
}
