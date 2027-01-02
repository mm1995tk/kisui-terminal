package tui

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

// send queues v (nil: none) for the terminal at the size draw.ImageBody shows it
// in w x h cells, unless the terminal already holds it at that size. fit calls
// it for the images about to be drawn, so drawing sends nothing.
func (s *sentImages) send(v *core.ImageView, w, h int) {
	if v == nil || v.Err != nil || v.Img == nil || h <= 0 || w <= 0 {
		return
	}
	src := v.Img.Bounds()
	pw, ph, cols, rows := core.FitImage(src.Dx(), src.Dy(), w, h)
	s.sendPixels(v, pw, ph, cols, rows)
}

// sendTextImages sends the images of a text drawn w cells wide to the terminal.
func (a *App) sendTextImages(images []core.TextImage, w int) {
	for _, im := range images {
		a.images.send(a.core.Images().Preview(im.Blob), max(0, w-im.Col), im.Rows)
	}
}

// sendImagePane sends the image of the image tab t, drawn in w x h cells
// (drawBody), to the terminal.
func (a *App) sendImagePane(t *core.Tab, w, h int) {
	if p := core.ImagePane(t.Image(), w, h); p.Image != nil {
		a.images.send(a.core.Images().Named(p.Image.Blob), w, h-1)
	}
}

// imageOf looks up the images on the text the pane of t shows.
func (a *App) imageOf(t *core.Tab) draw.ImageOf {
	if t.IsText() {
		return a.core.Images().Preview
	}
	return a.core.Images().Named
}
