package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp/lsptest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

func TestMain(m *testing.M) {
	lsptest.Relay() // when it was started as a language server of a test

	// The tests run in an otherwise empty config directory, which keeps the
	// developer's own config out of them.
	cfgDir, err := os.MkdirTemp("", "shijimi-ui-test")
	if err != nil {
		panic(err)
	}
	if err := os.MkdirAll(filepath.Join(cfgDir, "shijimi-editor"), 0o755); err != nil {
		panic(err)
	}

	// The folders the tests make are trusted (see trust.go), so that their
	// project settings are read; the tests of trust use a state directory of
	// their own.
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		panic(err)
	}
	kept := filepath.Join(cfgDir, ".local", "state", "shijimi-editor")
	if err := os.MkdirAll(kept, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(kept, "trusted-folders"), []byte(tmp+"\n"), 0o644); err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", cfgDir)
	os.Setenv("HOME", cfgDir)
	// a test that changes HOME keeps the trusted folders
	os.Setenv("XDG_STATE_HOME", filepath.Join(cfgDir, ".local", "state"))
	code := m.Run()
	os.RemoveAll(cfgDir)
	os.Exit(code)
}

// inside is the parts of a, which a test puts the editor into a state with, and looks at where
// Facts, Screen and Popups do not say it.
func inside(a *editor) state.Parts { return state.PartsOf(a.State) }
