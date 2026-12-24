// Package keys is what the user types: keys and pastes, in a form that does not
// depend on where they came from. The UI makes them and the core reads them.
package keys

// Event is one piece of typing. The TUI turns bubbletea messages into Events
// (see ui/tui/inputtea.go); only that adapter knows tea.
//
//sumtype:decl
type Event interface{ typed() }

// Mod is a set of modifier keys.
type Mod uint8

const (
	ModShift Mod = 1 << iota
	ModAlt
	ModCtrl
	ModMeta
	ModHyper
	ModSuper
)

// Has reports whether every modifier in m2 is held.
func (m Mod) Has(m2 Mod) bool { return m&m2 == m2 }

// Key is a key press.
//
// Code is the key: a printable character, or one of the Key* constants for a
// named key. Text is what typing the key produces ("" for named keys and
// Ctrl/Alt combinations). ShiftedCode and BaseCode are filled where the source
// knows them (the Kitty keyboard protocol).
type Key struct {
	Code        rune
	ShiftedCode rune
	BaseCode    rune
	Text        string
	Mod         Mod
	Repeat      bool
}

func (Key) typed() {}

// Typed returns the text k types, or "" for keys that type nothing
// (named keys and Ctrl/Alt combinations).
func Typed(k Key) string {
	if k.Mod.Has(ModCtrl) || k.Mod.Has(ModAlt) {
		return ""
	}
	return k.Text
}

// Paste is text pasted in one piece.
type Paste struct {
	Content string
}

func (Paste) typed() {}
