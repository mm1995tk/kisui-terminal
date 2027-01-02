package keys_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
)

func TestNamed(t *testing.T) {
	for name, want := range map[string]rune{"enter": keys.KeyEnter, "esc": keys.KeyEscape, "pgup": keys.KeyPgUp, "space": keys.KeySpace, "delete": keys.KeyDelete, "f12": keys.KeyF12} {
		if code, ok := keys.Named(name); !ok || code != want {
			t.Errorf("Named(%q) = %d %v, want %d", name, code, ok, want)
		}
	}
	if _, ok := keys.Named("a"); ok {
		t.Error("a letter has a name")
	}
}
