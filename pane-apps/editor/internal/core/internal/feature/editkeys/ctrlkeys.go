package editkeys

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// CtrlKey is a key that goes with Ctrl in insert mode, as the guide shows it.
type CtrlKey struct {
	Name  string // a capital letter, or a sign
	Label dict.Sentence
}

// ctrlKeys is what the guide of Ctrl lists. What the keys do is in typeKey and modeless,
// and that of S in the keys of the whole editor; a test finds one that does nothing.
var ctrlKeys = []CtrlKey{
	{Name: "B", Label: dict.Dict.KeyInsertLeft},
	{Name: "F", Label: dict.Dict.KeyInsertRight},
	{Name: "P", Label: dict.Dict.KeyUp},
	{Name: "N", Label: dict.Dict.KeyDown},
	{Name: "A", Label: dict.Dict.KeyInsertLineStart},
	{Name: "E", Label: dict.Dict.KeyInsertLineEnd},
	{Name: "W", Label: dict.Dict.KeyInsertDeleteWord},
	{Name: "U", Label: dict.Dict.KeyInsertDeleteToStart},
	{Name: "X", Label: dict.Dict.KeyInsertComplete},
	{Name: "C", Label: dict.Dict.SpaceCopy},
	{Name: "V", Label: dict.Dict.KeyInsertPaste},
	{Name: "Z", Label: dict.Dict.KeyInsertUndo},
	{Name: "Y", Label: dict.Dict.KeyInsertRedo},
	{Name: "/", Label: dict.Dict.KeyInsertComment},
	{Name: "S", Label: dict.Dict.SpaceSave},
}

// AllCtrlKeys is every key the guide of Ctrl may list, for a test of the labels.
func AllCtrlKeys() []CtrlKey { return slices.Clone(ctrlKeys) }

// CtrlKeys is the keys that go with Ctrl in insert mode, without those the settings
// have bound to something else.
func (s *State) CtrlKeys() []CtrlKey {
	return slices.DeleteFunc(slices.Clone(ctrlKeys), func(k CtrlKey) bool {
		_, bound := s.keymap.insert["ctrl+"+strings.ToLower(k.Name)]
		return bound
	})
}
