package core

var (
	ctrlD = Key{Code: 'd', Mod: ModCtrl}
)

var (
	ctrlAltD = Key{Code: 'd', Mod: ModCtrl | ModAlt}
	ctrlAltU = Key{Code: 'u', Mod: ModCtrl | ModAlt}
)
