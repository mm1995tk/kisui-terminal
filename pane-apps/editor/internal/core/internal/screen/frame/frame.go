// Package frame is what a UI says of the regions it lays out: which are shown, how
// big they are, and the borders between them.
package frame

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

// PopupH is the height that a popup over the whole screen has room in, in the
// rows it takes in a terminal.
func (s Sizes) PopupH() int { return s.ScreenH - s.PopupPad }

// Layout is what the UI shows of the regions it lays out, as far as the core
// needs to know: whether the sidebar and the terminal panel are open, and
// the shares the user dragged the borders to. The UI owns
// them (a GUI keeps its own) and hands the core a Layout whenever
// one changes. The core asks for a change through the Port (ShowSide, ...) and
// reads the last Layout it was given.
type Layout struct {
	SideShown, TermShown bool
	// ExplorerShare is the file tree's share of the diff mode sidebar in
	// percent (0 = automatic).
	ExplorerShare int
	// ResizeMode is whether the keys move the borders.
	ResizeMode bool
	// TermInPane is whether the terminal is not a panel of the UI but a pane
	// of something outside it (kisui-terminal). The core then leaves
	// showing, focusing and hiding it to the UI: it says TermToggle, ShowTerm,
	// TermRun and TermPaste, and keeps neither TermShown nor the terminal focus.
	TermInPane bool
}

// ResizeTarget is a border the user drags or moves with the keys.
type ResizeTarget int

const (
	ResizeNone ResizeTarget = iota
	ResizeSide
	ResizeTerm
	ResizePreview
	ResizeDiff
	ResizeExplorer
)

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
