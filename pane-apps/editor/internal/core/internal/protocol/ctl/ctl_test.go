package ctl_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
)

func TestSocketPathIsSeparatePerChannel(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	stable, err := ctl.SocketPath("")
	if err != nil {
		t.Fatal(err)
	}
	nightly, err := ctl.SocketPath("-nightly")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(stable) == filepath.Dir(nightly) {
		t.Fatalf("stable and nightly share the directory %s", filepath.Dir(stable))
	}
	if base := filepath.Base(filepath.Dir(nightly)); !strings.HasPrefix(base, "shijimi-nightly-") {
		t.Fatalf("nightly dir = %s", base)
	}
	if base := filepath.Base(filepath.Dir(stable)); !strings.HasPrefix(base, "shijimi-") || strings.Contains(base, "nightly") {
		t.Fatalf("stable dir = %s", base)
	}
}
