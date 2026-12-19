package core

import "github.com/mm1995tk/shijimi-editor/core/input"

// SetSizes takes the sizes the UI gave. A new screen size makes the scroll
// follow the cursor again.
func (a *Core) SetSizes(s input.Sizes) {
	if a.sizes.ScreenW != s.ScreenW || a.sizes.ScreenH != s.ScreenH {
		a.Follow = true
	}
	a.sizes = s
}

// ScreenW is the width of the screen in cells.
func (a *Core) ScreenW() int { return a.sizes.ScreenW }

// ScreenH is the height of the screen in cells.
func (a *Core) ScreenH() int { return a.sizes.ScreenH }

// EditRows is the number of text rows the editor shows.
func (a *Core) EditRows() int { return a.sizes.EditRows }

// TextCols is the width of the focused pane's text, line numbers included.
func (a *Core) TextCols() int { return a.sizes.TextCols }

// DiffBaseCols is the width of the base side of a split diff.
func (a *Core) DiffBaseCols() int { return a.sizes.DiffBaseCols }

// EditorCols is the width of the editor area, which a split divides.
func (a *Core) EditorCols() int { return a.sizes.EditorCols }

// Sizes is the sizes the core last was given.
func (a *Core) Sizes() input.Sizes { return a.sizes }
