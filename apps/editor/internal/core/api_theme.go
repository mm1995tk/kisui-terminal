package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"

// Theme is a complete color scheme for the UI and syntax highlighting.
type Theme = theme.Theme

// DefaultTheme is the theme used when none is configured.
func DefaultTheme() *Theme { return theme.Default() }

// CurTheme is the active theme (ActivateTheme).
func CurTheme() *Theme { return theme.Current() }

// ThemeGen is a number that every ActivateTheme changes, for the caches of
// what was drawn with the theme.
func ThemeGen() int { return theme.Gen() }

// StyleColor is the color the active theme gives to st ("" when it has none).
func StyleColor(st Style) string { return theme.Color(st) }
