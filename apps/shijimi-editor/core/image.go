package core

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"io"
	"math"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"sync"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/regular"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

var imageExts = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".bmp": true, ".webp": true, ".tif": true, ".tiff": true}

func isImage(path string) bool {
	return imageExts[strings.ToLower(filepath.Ext(path))]
}

// ImageView is an image that is shown: what was read of the file, and Id, the
// number a UI uses to name the picture. How it is shown is the UI's business:
// the TUI sends the pixels to the terminal out of band (ui/tui).
type ImageView struct {
	Path   string
	Img    image.Image
	Format string
	Size   int64
	Err    error
	Id     uint32 // the picture's number, unique in the process (the TUI names its terminal graphics by it)

	CacheW, CacheH int
	CacheCell      [2]int // cell size the cache was built for
	CacheGen       int    // ThemeGen the cache was built for
	Cache          []string
}

// NewImageView loads the image at path.
func NewImageView(path string) *ImageView {
	imageView := ImageView{
		Path:      path,
		Id:        nextImageID(),
		Img:       nil,
		Format:    "",
		Size:      0,
		Err:       nil,
		CacheW:    0,
		CacheH:    0,
		CacheCell: [2]int{},
		CacheGen:  0,
		Cache:     nil,
	}
	v := &imageView
	f, st, err := regular.Open(path)
	if err != nil {
		v.Err = err
		return v
	}
	defer f.Close()
	v.Size = st.Size()
	v.Img, v.Format, v.Err = decodeImage(f)
	return v
}

// maxImagePixels is the most pixels an image may have to be decoded (8192 x
// 8192, 256 MiB as RGBA). The size is read from the header first, so a small
// file that claims a huge image is not decoded.
const maxImagePixels = 8192 * 8192

// decodeImage decodes an image after checking the size its header claims.
func decodeImage(r io.ReadSeeker) (image.Image, string, error) {
	cfg, format, err := image.DecodeConfig(r)
	if err != nil {
		return nil, "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		return nil, format, msg.Err("image.toolarge", cfg.Width, cfg.Height)
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, "", err
	}
	return image.Decode(r)
}

// NewImageViewFromData shows already-loaded image bytes (for example a
// rendered web page) under the given display name.
func NewImageViewFromData(name string, data []byte) *ImageView {
	imageView := ImageView{
		Path:      name,
		Size:      int64(len(data)),
		Id:        nextImageID(),
		Img:       nil,
		Format:    "",
		Err:       nil,
		CacheW:    0,
		CacheH:    0,
		CacheCell: [2]int{},
		CacheGen:  0,
		Cache:     nil,
	}
	v := &imageView
	v.Img, v.Format, v.Err = decodeImage(bytes.NewReader(data))
	return v
}

// Name is the image's file name.
func (v *ImageView) Name() string { return filepath.Base(v.Path) }

// Info is the line about the image shown under it: its size, or why it could
// not be loaded.
func (v *ImageView) Info() msg.Msg {
	if v.Err != nil {
		return msg.T("image.cantload").Add(v.Err)
	}
	b := v.Img.Bounds()
	return msg.S(fmt.Sprintf("%s  %d×%d  %s", strings.ToUpper(v.Format), b.Dx(), b.Dy(), humanSize(v.Size)))
}

func humanSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// Cell size in pixels, used to keep an image's aspect ratio and to send it at
// the resolution it is shown at. Terminals that do not report it get a
// typical 1:2 cell.
var CellW, CellH = 10, 20

// UpdateCellSize records the cell size the terminal reports; zeros (not
// reported) keep the previous value.
func UpdateCellSize(w, h int) {
	if w > 0 && h > 0 {
		CellW, CellH = w, h
	}
}

var (
	imageIDMu   sync.Mutex
	lastImageID = uint32(rand.IntN(1<<24 - 1))
)

// nextImageID returns a fresh Kitty image id. Ids start at a random point so
// that two shijimi in panes of one terminal do not replace each other's
// images. The id is carried in a 24-bit colour, so it stays below 1<<24.
func nextImageID() uint32 {
	imageIDMu.Lock()
	defer imageIDMu.Unlock()
	lastImageID++
	if lastImageID >= 1<<24 {
		lastImageID = 1
	}
	return lastImageID
}

// FitImage returns the size an image of sw x sh pixels is shown at in a box
// of w x h cells: its pixel size (never enlarged) and the cells it spans.
func FitImage(sw, sh, w, h int) (pw, ph, cols, rows int) {
	maxCols, maxRows := min(w, MaxImageCells), min(h, MaxImageCells)
	scale := min(float64(maxCols*CellW)/float64(sw), float64(maxRows*CellH)/float64(sh), 1)
	pw = max(1, int(math.Round(float64(sw)*scale)))
	ph = max(1, int(math.Round(float64(sh)*scale)))
	cols = Clamp((pw+CellW-1)/CellW, 1, max(1, maxCols))
	rows = Clamp((ph+CellH-1)/CellH, 1, max(1, maxRows))
	return pw, ph, cols, rows
}

// RowsFor returns the rows the image needs when it is w columns wide at most.
func (v *ImageView) RowsFor(w int) int {
	b := v.Img.Bounds()
	_, _, _, rows := FitImage(b.Dx(), b.Dy(), w, MaxImageCells)
	return rows
}

// BuildImagePane makes the Pane of the image tab t, w columns wide and h rows
// high: what the image is (Caption, and Image when it could be read; the pixels
// are what Image.Blob names). It changes nothing.
func (a *Core) BuildImagePane(t *Tab, w, h int) screen.Pane {
	v := t.Image()
	var img *screen.ImageRef
	if v.Err == nil {
		b := v.Img.Bounds()
		imageRef := screen.ImageRef{Blob: BlobFile + v.Path, Width: b.Dx(), Height: b.Dy(), Format: v.Format, Size: v.Size}
		img = &imageRef
	}
	return screen.Pane{
		ID:   v.Path,
		Kind: screen.KindImage,
		Title: screen.Title{
			Text:     v.Name(),
			Dirty:    false,
			ReadOnly: false,
			Peer:     "",
			Copy:     false,
			Copied:   false,
			Added:    0,
			Deleted:  0,
			Note:     msg.Msg{Key: "", Args: nil},
			NoteWarn: false,
		},
		Viewport: screen.Viewport{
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
func (a *Core) BlobImage(blob string) *ImageView {
	if iv := a.Previews.Image(blob); iv != nil {
		return iv
	}
	if path, ok := strings.CutPrefix(blob, BlobFile); ok {
		for _, t := range a.Tabs {
			if t.Kind() == TabImage && t.Image().Path == path {
				return t.Image()
			}
		}
	}
	return nil
}

// RgbParams is the color #rrggbb as the "r;g;b" of an SGR sequence.
func RgbParams(hex string) string {
	var r, g, b int
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("%d;%d;%d", r, g, b)
}

// MaxImageCells is the largest number of rows or columns an image may span.
// A UI whose pictures have such a limit (the TUI's terminal graphics) sets it
// before it draws; until then there is none.
var MaxImageCells = 1 << 20
