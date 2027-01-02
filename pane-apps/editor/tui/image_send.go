package tui

import (
	"bytes"
	"image"
	"image/png"
	"strings"

	"golang.org/x/image/draw"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/kittyproto"
)

// The pixels of an image go to the terminal with the Kitty graphics protocol,
// out of band, and the frame only holds the Unicode placeholder cells the
// terminal draws the image on. core knows none of this: it holds the image
// (core.ImageView) and what limit a picture has (core.LimitImageCells).

func init() {
	core.LimitImageCells(kittyproto.MaxCells)
}

// sentImages is the images that the terminal holds, and what is to be written to it of
// them.
type sentImages struct {
	placed map[uint32]placement // by the id of the image
	// queued holds Kitty graphics sequences (image data, deletions) waiting to be written
	// to the terminal. fit queues them; View writes them before the frame that shows the
	// placeholders.
	queued []string
}

// placement is how large an image is that the terminal holds: the cells it is placed on
// and the pixels that were sent.
type placement struct{ cols, rows, pw, ph int }

func newSentImages() sentImages {
	return sentImages{placed: map[uint32]placement{}, queued: nil}
}

// take returns the queued sequences and empties the queue.
func (s *sentImages) take() string {
	data := strings.Join(s.queued, "")
	s.queued = nil
	return data
}

// sendPixels queues the image scaled to pw x ph pixels, placed on cols x rows
// cells, unless the terminal already holds exactly that.
func (s *sentImages) sendPixels(v *core.ImageView, pw, ph, cols, rows int) {
	want := placement{cols: cols, rows: rows, pw: pw, ph: ph}
	if s.placed[v.Id] == want {
		return
	}
	src := v.Img.Bounds()
	img := v.Img
	if pw != src.Dx() || ph != src.Dy() {
		dst := image.NewRGBA(image.Rect(0, 0, pw, ph))
		draw.CatmullRom.Scale(dst, dst.Bounds(), v.Img, src, draw.Src, nil)
		img = dst
	}
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buf, img); err != nil {
		return
	}
	s.queued = append(s.queued, kittyproto.Transmit(v.Id, buf.Bytes(), cols, rows))
	s.placed[v.Id] = want
}

// ImageClosed (core.Port) frees in the terminal the image id, which is not shown any more.
func (a *App) ImageClosed(id uint32) {
	if _, ok := a.images.placed[id]; ok {
		a.images.queued = append(a.images.queued, kittyproto.Delete(id))
		delete(a.images.placed, id)
	}
}
