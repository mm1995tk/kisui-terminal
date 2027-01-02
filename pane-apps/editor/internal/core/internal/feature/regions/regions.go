// Package regions is the regions of the screen as the core knows them: which one
// takes the keys, which are shown, how big they are, and the one whose `?` list is
// open. The UI lays them out and says so; the core never asks the UI.
package regions

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"

// State is the regions. Its zero value has the keys in the editor, and nothing
// shown beside it.
type State struct {
	focus  Focus
	help   Area         // the place whose `?` list is open (AreaNone: none)
	sizes  frame.Sizes  // the last sizes the UI gave
	layout frame.Layout // the last layout the UI gave, and what the core asked of it since
}

// Start is the regions with the keys in f.
func Start(f Focus) State {
	var sizes frame.Sizes
	var layout frame.Layout
	return State{focus: f, help: AreaNone, sizes: sizes, layout: layout}
}

// Focus is the region that takes the keys.
func (s *State) Focus() Focus { return s.focus }

// SetFocus moves the keys to f. The `?` list closes when they leave a region: it
// belongs to the place that had them.
func (s *State) SetFocus(f Focus) {
	if f != s.focus {
		s.help = AreaNone
	}
	s.focus = f
}

// Help is the place whose `?` list is open, or AreaNone.
func (s *State) Help() Area { return s.help }

// OpenHelp opens the `?` list of ar.
func (s *State) OpenHelp(ar Area) { s.help = ar }

// CloseHelp closes the `?` list.
func (s *State) CloseHelp() { s.help = AreaNone }

// Sizes is the sizes the UI last gave.
func (s *State) Sizes() frame.Sizes { return s.sizes }

// Resize takes the sizes the UI gives. It reports whether the screen has another
// size.
func (s *State) Resize(z frame.Sizes) (screen bool) {
	screen = s.sizes.ScreenW != z.ScreenW || s.sizes.ScreenH != z.ScreenH
	s.sizes = z
	return screen
}

// Layout is what is shown.
func (s *State) Layout() frame.Layout { return s.layout }

// LaidOut takes the layout the UI gives.
func (s *State) LaidOut(l frame.Layout) { s.layout = l }

// ShowSide says that the sidebar is being shown or hidden. The core goes on as if
// it were done; the UI's Layout confirms it. ShowTerm is the same for the terminal
// panel.
func (s *State) ShowSide(on bool) { s.layout.SideShown = on }

// ShowTerm says that the terminal panel is being shown or hidden.
func (s *State) ShowTerm(on bool) { s.layout.TermShown = on }

// StartResize gives the keys to the borders.
func (s *State) StartResize() { s.layout.ResizeMode = true }

// ResizeKey is a key pressed while the borders have the keys. It reports whether
// the key ends that.
func (s *State) ResizeKey(key string) (ended bool) {
	if ResizeExitKey(key) {
		s.layout.ResizeMode = false
		return true
	}
	return false
}

// ResizeExitKey reports whether key takes the keys from the borders. The core does
// it itself on these keys, as the UI may not push a Layout back (a GUI keeps its
// borders to itself); the UI still gets the key to stop its own drawing.
func ResizeExitKey(key string) bool {
	switch key {
	case "esc", "enter", "q", "alt+r":
		return true
	}
	return false
}

// ResetShares puts the borders back where they start.
func (s *State) ResetShares() { s.layout.ExplorerShare = 0 }
