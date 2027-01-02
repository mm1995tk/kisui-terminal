package browser_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/browser"
)

func TestOpenMissingCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := browser.Open("https://example.com"); err == nil {
		t.Fatal("expected error when opener is missing")
	}
}

func TestSSHDetection(t *testing.T) {
	for _, k := range []string{"SSH_CONNECTION", "SSH_TTY"} {
		t.Setenv("SSH_CONNECTION", "")
		t.Setenv("SSH_TTY", "")
		if browser.Remote() {
			t.Fatal("not remote")
		}
		t.Setenv(k, "x")
		if !browser.Remote() {
			t.Fatalf("%s must mean remote", k)
		}
	}
}
