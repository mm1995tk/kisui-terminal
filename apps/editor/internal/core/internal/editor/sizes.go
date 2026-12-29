package editor

// Sizes is how big the screen and the editor's panes are, in cells. The UI
// works it out (a terminal lays its panels out itself; the GUI reports the
// size of each region) and hands it to the core whenever it
// changes. The core never asks the UI for a size: it reads the last Sizes it
// was given.
type Sizes struct {
	// ScreenW and ScreenH are the whole screen, the status line included.
	ScreenW, ScreenH int
	// EditRows is the number of text rows the editor shows.
	EditRows int
	// EditorCols is the width of the editor area, which a split divides.
	EditorCols int
	// TextCols is the width of the focused pane's text, its line numbers
	// included, from which a sideways scroll subtracts GutterWidth.
	TextCols int
	// DiffBaseCols is the width of the base side of a split diff.
	DiffBaseCols int
	// PopupPad is the rows that the frame, the title and the keys of a popup take
	// in this UI beyond those they take in a terminal.
	PopupPad int
	// PopupPadCols is the cells that the frame of a popup as wide as its pane takes
	// beside its text in this UI, beyond those it takes in a terminal.
	PopupPadCols int
}

// SetSizes takes the sizes the UI gave. A new screen size makes the scroll
// follow the cursor again.
func (a *State) SetSizes(s Sizes) {
	if a.sizes.ScreenW != s.ScreenW || a.sizes.ScreenH != s.ScreenH {
		a.follow = true
	}
	a.sizes = s
}

// ScreenW is the width of the screen in cells.
func (a *State) ScreenW() int { return a.sizes.ScreenW }

// ScreenH is the height of the screen in cells.
func (a *State) ScreenH() int { return a.sizes.ScreenH }

// popupH is the height that a popup over the whole screen has room in, in the
// rows it takes in a terminal.
func (a *State) popupH() int { return a.sizes.ScreenH - a.sizes.PopupPad }

// EditRows is the number of text rows the editor shows.
func (a *State) EditRows() int { return a.sizes.EditRows }

// TextCols is the width of the focused pane's text, line numbers included.
func (a *State) TextCols() int { return a.sizes.TextCols }

// DiffBaseCols is the width of the base side of a split diff.
func (a *State) DiffBaseCols() int { return a.sizes.DiffBaseCols }

// EditorCols is the width of the editor area, which a split divides.
func (a *State) EditorCols() int { return a.sizes.EditorCols }

// Sizes is the sizes the core last was given.
func (a *State) Sizes() Sizes { return a.sizes }

// Clamp is v kept within [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
