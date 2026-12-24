package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/cells"

// Text in terminal cells: core and the UIs measure it with the same functions
// (package cells).

// FitCells truncates or pads s (which may contain ANSI codes) to exactly w cells.
func FitCells(s string, w int) string { return cells.Fit(s, w) }

// VisibleText is s with its control characters as signs, so that text from a
// file or another program is drawn as text.
func VisibleText(s string) string { return cells.Visible(s) }

// VisibleRune is r as VisibleText shows it.
func VisibleRune(r rune) rune { return cells.VisibleRune(r) }

// OverlayCells draws box lines over base lines starting at (x, y).
func OverlayCells(base, box []string, x, y int) []string { return cells.Overlay(base, box, x, y) }
