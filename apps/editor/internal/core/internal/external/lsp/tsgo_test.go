package lsp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestIsGoTSC(t *testing.T) {
	for out, want := range map[string]bool{
		"Version 7.0.2\n":              true,
		"Version 7.0.0-dev.20250101\n": true,
		"Version 10.1.0":               true,
		"Version 6.0.2\n":              false,
		"Version 5.9.3":                false,
		"":                             false,
		"tsc: command not found":       false,
	} {
		if got := isGoTSC(out); got != want {
			t.Errorf("%q: %v, want %v", out, got, want)
		}
	}
}

// runVersion returns when its time is up, even if a child of a wrapper keeps
// the output open.
func TestRunVersionTimeout(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	script := filepath.Join(t.TempDir(), "tsc")
	os.WriteFile(script, []byte("#!"+sh+"\nsleep 30 &\nsleep 30\n"), 0o755)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := runVersion(ctx, script); err == nil {
		t.Error("no error")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("took %v", d)
	}
}
