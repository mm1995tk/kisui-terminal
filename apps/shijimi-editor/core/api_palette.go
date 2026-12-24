package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/palette"

// PaletteItem is a row of the palette.
type PaletteItem = palette.Item

// MaxPaletteItems is the most rows the palette shows at once.
const MaxPaletteItems = palette.MaxItems

// PaletteLabel is what precedes the input on the palette's first row.
func PaletteLabel(title, prefix string) string { return palette.Label(title, prefix) }
