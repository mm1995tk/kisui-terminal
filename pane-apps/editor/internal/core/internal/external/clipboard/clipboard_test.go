package clipboard_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/clipboard"
)

// installed makes PATH a folder that has only the tools named, each a script.
func installed(t *testing.T, scripts map[string]string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	return dir
}

func TestWithoutAToolThereIsNoClipboard(t *testing.T) {
	installed(t, nil)
	if clipboard.Write("x") {
		t.Error("Write found a tool")
	}
	if s, ok := clipboard.Read(); ok || s != "" {
		t.Errorf("Read = %q, %v", s, ok)
	}
}

// A tool of a display is not used without that display.
func TestToolNeedsItsDisplay(t *testing.T) {
	installed(t, map[string]string{"xclip": "echo x"})
	if _, ok := clipboard.Read(); ok {
		t.Error("xclip was used without DISPLAY")
	}
	t.Setenv("DISPLAY", ":0")
	if s, ok := clipboard.Read(); !ok || s != "x\n" {
		t.Errorf("Read = %q, %v", s, ok)
	}
}

func TestToolThatFails(t *testing.T) {
	installed(t, map[string]string{"pbcopy": "exit 1", "pbpaste": "exit 1"})
	if s, ok := clipboard.Read(); ok || s != "" {
		t.Errorf("Read = %q, %v", s, ok)
	}
}

func TestWriteGivesTheTextToTheTool(t *testing.T) {
	dir := installed(t, map[string]string{"pbcopy": `while IFS= read -r l; do echo "$l"; done > "$OUT.part"; : > "$OUT"`})
	out := filepath.Join(dir, "out")
	t.Setenv("OUT", out)
	if !clipboard.Write("a\nb\n") {
		t.Fatal("no tool")
	}
	// The tool runs on after Write.
	for range 500 {
		if _, err := os.Stat(out); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got, err := os.ReadFile(out + ".part"); err != nil || string(got) != "a\nb\n" {
		t.Errorf("the tool got %q, %v", got, err)
	}
}
