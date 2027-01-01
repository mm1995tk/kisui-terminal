// Package core is the part of the editor that does not depend on a terminal:
// no bubbletea, no lipgloss, no terminal cell widths. tui draws it
// to a terminal. `kisui serve` does not hold a core: the GUI shows terminals, and the
// editor runs in one of them as the TUI. See docs/editor/design/core-and-ui.md.
//
// This package only names what the UIs may use of it (api_*.go); the editor
// itself is internal/core/internal/state.
package core
