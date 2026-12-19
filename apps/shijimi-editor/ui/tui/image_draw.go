package tui

import (
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// sendImage sends v (nil: none) to the terminal at the size draw.ImageBody shows it
// in w x h cells, unless the terminal already holds it at that size. fit calls
// it for the images about to be drawn, so drawing sends nothing.
func sendImage(v *core.ImageView, w, h int) {
	if v == nil || v.Err != nil || v.Img == nil || h <= 0 || w <= 0 {
		return
	}
	src := v.Img.Bounds()
	pw, ph, cols, rows := core.FitImage(src.Dx(), src.Dy(), w, h)
	sendPixels(v, pw, ph, cols, rows)
}

// sendMdImages sends the images of a Markdown document drawn w cells wide
// (draw.MdRows) to the terminal.
func (a *App) sendMdImages(images []screen.PreviewImage, w int) {
	for _, im := range images {
		sendImage(a.core.Previews.Image(im.Image.Blob), max(0, w-im.Col), im.Rows)
	}
}

// sendImagePane sends the image of the image tab t, drawn in w x h cells
// (imageLines), to the terminal.
func (a *App) sendImagePane(t *core.Tab, w, h int) {
	if p := a.core.BuildImagePane(t, w, h); p.Image != nil {
		sendImage(a.core.BlobImage(p.Image.Blob), w, h-1)
	}
}

// imageLines draws the image tab t in an area w x h.
func (a *App) imageLines(t *core.Tab, w, h int) []string {
	p := a.core.BuildImagePane(t, w, h)
	var iv *core.ImageView
	if p.Image != nil {
		iv = a.core.BlobImage(p.Image.Blob)
	}
	return draw.ImagePane(p, iv, w, h)
}
