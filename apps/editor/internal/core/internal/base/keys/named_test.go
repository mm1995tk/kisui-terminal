package keys

import "testing"

func TestNamed(t *testing.T) {
	for name, want := range map[string]rune{"enter": KeyEnter, "esc": KeyEscape, "pgup": KeyPgUp, "space": KeySpace, "delete": KeyDelete, "f12": KeyF12} {
		if code, ok := Named(name); !ok || code != want {
			t.Errorf("Named(%q) = %d %v, want %d", name, code, ok, want)
		}
	}
	if _, ok := Named("a"); ok {
		t.Error("a letter has a name")
	}
}
