package frame

// DiffGeom is where the parts of a diff view sit on screen, in cells.
type DiffGeom struct {
	Top, H         int // first content row and number of content rows
	LeftW          int // width of the base pane (0 when unified)
	RightX, RightW int // the editable pane
	BarX           int // the change bar at the right edge
}

// PaneRoom is the room a UI has for one pane of the editor, in cells.
type PaneRoom struct {
	Width       int      // the whole pane: the text, the scroll bar and the preview
	Cols        int      // the text with its line numbers; 0 while a full preview hides it
	Rows        int      // the rows of text
	PreviewCols int      // the text of the Markdown preview; 0 = none is shown
	Diff        DiffGeom // the parts of the diff view

	// Hold and HoldPreview are the rows of the text and of its preview to make,
	// for a UI that scrolls by itself and holds rows around those in view. With
	// none, the rows in view are made.
	Hold, HoldPreview RowRange
}

// RowRange is the display rows [From, To) of a text.
type RowRange struct{ From, To int }

// OrView is r within the total rows of a text, or without any row, the rows in
// view: rows of them from top on.
func (r RowRange) OrView(top, rows, total int) RowRange {
	if r.From >= r.To {
		return RowRange{From: top, To: top + rows}
	}
	from := clamp(r.From, 0, total)
	return RowRange{From: from, To: clamp(r.To, from, total)}
}

// Room is the room a UI has for the parts of the screen, in cells.
type Room struct {
	Main     PaneRoom // the pane with the focus
	Other    PaneRoom // the other one while the editor is split
	Split    bool     // the editor is wide enough for two panes and has them
	SideRows int      // the height of the side bar
	Whole    bool     // the trees have all their nodes, for a UI that scrolls them by itself
}

func clamp(v, lo, hi int) int { return max(lo, min(v, hi)) }
