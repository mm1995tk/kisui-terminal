package core

import "github.com/mm1995tk/shijimi-editor/core/input"

var (
	ctrlD = input.Key{
		Code:        'd',
		Mod:         input.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
)

var (
	ctrlAltD = input.Key{
		Code:        'd',
		Mod:         input.ModCtrl | input.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
	ctrlAltU = input.Key{
		Code:        'u',
		Mod:         input.ModCtrl | input.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	}
)
