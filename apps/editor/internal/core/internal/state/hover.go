package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/langserver"

// HoverPointer is the pointer while the hover popup may be open.
func (a *State) HoverPointer() langserver.HoverPointer {
	return langserver.NewHoverPointer(a.lang.Popups().Hover(), a.hoverCopies(), a.webPages())
}
