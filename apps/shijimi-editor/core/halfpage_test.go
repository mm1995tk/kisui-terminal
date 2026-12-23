package core

import "github.com/mm1995tk/shijimi-editor/core/internal/base/keys"

var (
	ctrlD = keys.Key{
		Code:        'd',
		Mod:         keys.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
)

var (
	ctrlAltD = keys.Key{
		Code:        'd',
		Mod:         keys.ModCtrl | keys.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlAltU = keys.Key{
		Code:        'u',
		Mod:         keys.ModCtrl | keys.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
)
