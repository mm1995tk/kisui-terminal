package widget_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
)

// The keys of the fields and of the text area go by characters as a person sees
// them, which can be several runes.
func TestKeysGoByCharacters(t *testing.T) {
	key := func(code rune) keys.Key {
		return keys.Key{Text: "", Mod: 0, Code: code, ShiftedCode: 0, BaseCode: 0, Repeat: false}
	}
	left, right := key(keys.KeyLeft), key(keys.KeyRight)
	backspace, del := key(keys.KeyBackspace), key(keys.KeyDelete)
	for _, ch := range []string{"a", "字", "🍣", "👨\u200d👩\u200d👧", "か\u3099", "🇯🇵"} {
		n := len([]rune(ch))
		for _, c := range []struct {
			keys []keys.Key
			text string
			pos  int
		}{
			{keys: []keys.Key{left}, text: "x" + ch, pos: 1},
			{keys: []keys.Key{left, right}, text: "x" + ch, pos: 1 + n},
			{keys: []keys.Key{backspace}, text: "x", pos: 1},
			{keys: []keys.Key{left, del}, text: "x", pos: 1},
		} {
			f := widget.NewInputField(0)
			f.Focus()
			f.SetValue("x" + ch)
			area := widget.NewTextArea("x" + ch)
			for _, k := range c.keys {
				f.Update(k)
				area.Update(k)
			}
			if f.Value() != c.text || f.Position() != c.pos {
				t.Errorf("field with %q after %v: %q at %d", ch, c.keys, f.Value(), f.Position())
			}
			if area.Value() != c.text || area.Column() != c.pos {
				t.Errorf("text area with %q after %v: %q at %d", ch, c.keys, area.Value(), area.Column())
			}
		}
	}
}
