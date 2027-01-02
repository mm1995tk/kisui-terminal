package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"

type (
	// Focus is the part of the screen that takes the keys.
	Focus = regions.Focus
)

const (
	FocusEditor   = regions.FocusEditor
	FocusExplorer = regions.FocusExplorer
	FocusTerminal = regions.FocusTerminal
	FocusChanges  = regions.FocusChanges
)

// ResizeExitKey reports whether key leaves the resize mode.
func ResizeExitKey(key string) bool { return regions.ResizeExitKey(key) }
