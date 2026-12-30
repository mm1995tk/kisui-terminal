package state

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// UpdateCellSize records the cell size in pixels the UI's terminal reports;
// zeros (not reported) keep the previous value.
func UpdateCellSize(w, h int) { picture.SetCellSize(w, h) }

// LimitImageCells sets the largest number of rows or columns an image may span.
// A UI whose pictures have such a limit (the TUI's terminal graphics) sets it
// before it draws; until then there is none.
func LimitImageCells(n int) { picture.LimitCells(n) }

// BuildImagePane makes the Pane of the image tab t, w columns wide and h rows
// high: what the image is (Caption, and Image when it could be read; the pixels
// are what Image.Blob names). It changes nothing.
func (a *State) BuildImagePane(t *desk.Tab, w, h int) Pane {
	v := t.Image()
	var img *PaneImage
	if v.Err == nil {
		b := v.Img.Bounds()
		imageRef := PaneImage{Blob: picture.BlobFile + v.Path, Width: b.Dx(), Height: b.Dy(), Format: v.Format, Size: v.Size}
		img = &imageRef
	}
	return Pane{
		ID:   v.Path,
		Kind: KindImage,
		Title: shape.Title{
			Text:     v.Name(),
			Dirty:    false,
			ReadOnly: false,
			Peer:     "",
			Copy:     false,
			Copied:   false,
			Added:    0,
			Deleted:  0,
			Note:     msg.S(""),
			NoteWarn: false,
		},
		Viewport: style.Viewport{
			Rows:  h,
			Cols:  w,
			Top:   0,
			Left:  0,
			Total: 0,
		},
		Caption:    v.Info(),
		Lines:      nil,
		CurLine:    0,
		Cursors:    nil,
		Selections: nil,
		Image:      img,
		Diff:       nil,
		Preview:    nil,
		Dim:        false,
	}
}

// BlobImage is the image that a Blob names (the TUI draws it, image_draw.go): a local file, which may
// be open in a tab, or a mermaid diagram of the preview. nil when it is gone.
func (a *State) BlobImage(blob string) *picture.View {
	if iv := a.desk.Previews().Image(blob); iv != nil {
		return iv
	}
	if path, ok := strings.CutPrefix(blob, picture.BlobFile); ok {
		for _, t := range a.desk.All() {
			if t.Kind() == desk.TabImage && t.Image().Path == path {
				return t.Image()
			}
		}
	}
	return nil
}
