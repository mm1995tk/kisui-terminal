package shapes

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// mods are the modifier keys by the names of the messages.
var mods = map[string]core.Mod{
	"shift": core.ModShift, "alt": core.ModAlt, "ctrl": core.ModCtrl, "meta": core.ModMeta, "hyper": core.ModHyper, "super": core.ModSuper,
}

// KeyOf is p as the core has it; ok is false for a key it has no name for.
func KeyOf(p schema.KeyPress) (k core.Key, ok bool) {
	one := func(s string) rune {
		if r, n := utf8.DecodeRuneInString(s); n > 0 && n == len(s) {
			return r
		}
		return 0
	}
	code := one(p.Code)
	if code == 0 {
		if code, ok = core.KeyNamed(p.Code); !ok {
			return k, false
		}
	}
	k = core.Key{Code: code, ShiftedCode: one(p.Shifted), BaseCode: one(p.Base), Text: p.Text, Mod: 0, Repeat: p.Repeat}
	for _, m := range p.Mods {
		k.Mod |= mods[m]
	}
	return k, true
}
