package regions

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"

// MinSideSectionH is the least height of a section of the side bar in diff mode:
// a header and two rows.
const MinSideSectionH = 3

// The rows of the screen that are not the side bar's: the status line, and in diff mode the
// header and the help line too.
const (
	rowsBeside     = 1
	diffRowsBeside = 3
)

// defaultTreeTenths is the share of the file tree in diff mode until the person moves the
// border, in tenths.
const defaultTreeTenths = 7

// SideHeights is the height of the side bar, body, and that of the file tree in it: all of
// it, or in diff mode the person's share, with the list of changes below. Each of the two
// keeps at least MinSideSectionH rows. bandRows is the rows of the notice above the side bar
// in diff mode.
func (s *State) SideHeights(diff bool, bandRows int) (body, tree int) {
	if !diff {
		body = max(0, s.sizes.ScreenH-rowsBeside)
		return body, body
	}
	body = max(0, s.sizes.ScreenH-diffRowsBeside-bandRows)
	share := s.layout.ExplorerShare
	if share <= 0 {
		return body, body * defaultTreeTenths / 10
	}
	return body, frame.Clamp(body*share/100, MinSideSectionH, max(MinSideSectionH, body-MinSideSectionH))
}
