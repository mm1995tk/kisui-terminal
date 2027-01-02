package shapes_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/shapes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

func TestKeyOf(t *testing.T) {
	k, ok := shapes.KeyOf(schema.KeyPress{Code: "a", Shifted: "A", Base: "a", Text: "", Mods: []string{"ctrl", "shift"}, Repeat: true})
	if want := (core.Key{Code: 'a', ShiftedCode: 'A', BaseCode: 'a', Text: "", Mod: core.ModCtrl | core.ModShift, Repeat: true}); !ok || k != want {
		t.Errorf("%v %v, want %v", k, ok, want)
	}
	if _, ok := shapes.KeyOf(schema.KeyPress{Code: "AudioVolumeUp", Shifted: "", Base: "", Text: "", Mods: nil, Repeat: false}); ok {
		t.Error("a key with no name is taken")
	}
}
