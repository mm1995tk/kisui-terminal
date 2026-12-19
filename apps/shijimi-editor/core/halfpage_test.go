package core

import "github.com/mm1995tk/shijimi-editor/core/input"

var (
	ctrlD = input.Key{Code: 'd', Mod: input.ModCtrl}
)

var (
	ctrlAltD = input.Key{Code: 'd', Mod: input.ModCtrl | input.ModAlt}
	ctrlAltU = input.Key{Code: 'u', Mod: input.ModCtrl | input.ModAlt}
)
