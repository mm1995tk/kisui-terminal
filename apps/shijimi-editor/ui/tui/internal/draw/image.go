package draw

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/kitty"
)

// ImageOf looks up the image of a blob (core.PaneImage.Blob); nil when it
// is gone.
type ImageOf func(blob string) *core.ImageView

// ImageBody draws the image on the w x h cells that are given to it, centred,
// as the placeholders of the image that was sent to the terminal at that size.
// Blank when it could not be read.
func ImageBody(v *core.ImageView, w, h int) []string {
	cw, ch := core.CellSize()
	cell := [2]int{cw, ch}
	if v.Cache != nil && v.CacheW == w && v.CacheH == h && v.CacheCell == cell && v.CacheGen == core.ThemeGen() {
		return v.Cache
	}
	out := make([]string, 0, h)
	blank := theme.StEmpty.Render(strings.Repeat(" ", max(0, w)))
	if v.Err != nil || v.Img == nil || h <= 0 || w <= 0 {
		for len(out) < h {
			out = append(out, blank)
		}
		return out
	}
	src := v.Img.Bounds()
	_, _, cols, rows := core.FitImage(src.Dx(), src.Dy(), w, h)

	padL := (w - cols) / 2
	padT := (h - rows) / 2
	for range padT {
		out = append(out, blank)
	}
	// The cells under a transparent image show the editor background.
	bg := fmt.Sprintf("\x1b[48;2;%sm", rgbParams(theme.CEditorBg))
	for _, line := range kitty.Placeholders(v.Id, cols, rows) {
		if len(out) >= h {
			break
		}
		out = append(out, theme.StEmpty.Render(strings.Repeat(" ", padL))+bg+line+"\x1b[0m"+
			theme.StEmpty.Render(strings.Repeat(" ", max(0, w-padL-cols))))
	}
	for len(out) < h {
		out = append(out, blank)
	}
	v.CacheW, v.CacheH, v.CacheCell, v.CacheGen, v.Cache = w, h, cell, core.ThemeGen(), out
	return out
}

// ImagePane draws the Pane of an image as h lines of w cells: the caption
// line, then the image iv (nil: none) in the terminal (see ImageBody).
func ImagePane(p core.Pane, iv *core.ImageView, w, h int) []string {
	out := make([]string, 0, h)
	out = append(out, theme.StPanelDim.Render(core.FitCells("  "+i18n.Text(p.Caption), w)))
	if iv == nil {
		imageView := core.ImageView{
			Path:      "",
			Img:       nil,
			Format:    "",
			Size:      0,
			Err:       nil,
			Id:        0,
			CacheW:    0,
			CacheH:    0,
			CacheCell: [2]int{},
			CacheGen:  0,
			Cache:     nil,
		}
		iv = &imageView // unreadable or gone: blank
	}
	if h-1 > 0 {
		out = append(out, ImageBody(iv, w, h-1)...)
	}
	blank := theme.StEmpty.Render(strings.Repeat(" ", max(0, w)))
	for len(out) < h {
		out = append(out, blank)
	}
	return out
}

// rgbParams is the color #rrggbb as the "r;g;b" of an SGR sequence.
func rgbParams(hex string) string {
	var r, g, b int
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("%d;%d;%d", r, g, b)
}
