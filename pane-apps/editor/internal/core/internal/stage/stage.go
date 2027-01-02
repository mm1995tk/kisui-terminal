package stage

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"

// UI is what the screen does for the stage. It means what event.Port says of the same names.
type UI interface {
	ShowSide(on bool)
	ShowTerm(on bool)
	TermFocus(on bool)
	TermToggle()
	TermRun(line string)
	TermPaste(s string)
}

// Stage is which region of the screen has the keys, and whether the side bar and the terminal
// panel are shown. The regions go on as if the UI had done what it is asked; its Layout
// confirms it.
type Stage struct {
	Regions *regions.State
	UI      UI
	Single  bool // single-file mode, which has only the editor
}

// Focus moves the keys to f (always the editor in single-file mode). After
// the start nothing else moves them, so that the `?` list closes with them.
func (s Stage) Focus(f regions.Focus) {
	if s.Single {
		f = regions.FocusEditor
	}
	s.Regions.SetFocus(f)
	s.UI.TermFocus(f == regions.FocusTerminal)
}

// ShowSide shows or hides the side bar.
func (s Stage) ShowSide(on bool) {
	s.Regions.ShowSide(on)
	s.UI.ShowSide(on)
}

// ToggleSide shows or hides the side bar. The keys do not stay in one that is hidden.
func (s Stage) ToggleSide() {
	if s.Single {
		return
	}
	on := !s.Regions.Layout().SideShown
	s.ShowSide(on)
	if f := s.Regions.Focus(); !on && (f == regions.FocusExplorer || f == regions.FocusChanges) {
		s.Focus(regions.FocusEditor)
	}
}

// ToSide shows the side bar and moves the keys to f in it.
func (s Stage) ToSide(f regions.Focus) {
	s.ShowSide(true)
	s.Focus(f)
}

// showTerm shows or hides the terminal panel.
func (s Stage) showTerm(on bool) {
	s.Regions.ShowTerm(on)
	s.UI.ShowTerm(on)
}

// toTerm shows the terminal panel and moves the keys to it. A terminal in a pane outside the
// editor shows itself.
func (s Stage) toTerm() {
	if !s.Regions.Layout().TermInPane {
		s.showTerm(true)
		s.Focus(regions.FocusTerminal)
	}
}

// ToggleTerm shows or hides the terminal panel and moves the focus with it.
func (s Stage) ToggleTerm() {
	l := s.Regions.Layout()
	switch {
	case s.Single:
	case l.TermInPane:
		s.UI.TermToggle()
	case l.TermShown && s.Regions.Focus() == regions.FocusTerminal:
		s.showTerm(false)
		s.Focus(regions.FocusEditor)
	default:
		s.toTerm()
	}
}

// Run runs command in the terminal, which it shows; "" shows or hides it. In a terminal
// outside the editor, "hide" hides it.
func (s Stage) Run(command string) {
	switch {
	case command == "":
		s.ToggleTerm()
	case command == "hide" && s.Regions.Layout().TermInPane:
		s.UI.ShowTerm(false)
	default:
		s.toTerm()
		s.UI.TermRun(command)
	}
}

// Paste puts text into the terminal, which it shows, for the person to go on with.
func (s Stage) Paste(text string) {
	s.toTerm()
	s.UI.TermPaste(text)
}
