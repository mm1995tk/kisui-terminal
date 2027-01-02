// Package picture is an image as the editor shows it: read from a file or from
// data (View), and fitted to a box of cells (Fit).
package picture

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"sync"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

var exts = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".bmp": true, ".webp": true, ".tif": true, ".tiff": true}

// Readable reports whether path is an image the editor can show, by its
// extension.
func Readable(path string) bool {
	return exts[strings.ToLower(filepath.Ext(path))]
}

// View is an image that is shown: what was read of the file, and Id, the
// number a UI uses to name the picture. How it is shown is the UI's business:
// the TUI sends the pixels to the terminal out of band (tui).
type View struct {
	Path   string
	Img    image.Image
	Format string
	Size   int64
	Err    error
	Id     uint32 // the picture's number, unique in the process (the TUI names its terminal graphics by it)

	CacheW, CacheH int
	CacheCell      [2]int // cell size the cache was built for
	CacheGen       int    // theme.Gen the cache was built for
	Cache          []string
}

// Load loads the image at path.
func Load(path string) *View {
	view := View{
		Path:      path,
		Id:        nextID(),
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
	v := &view
	f, st, err := regular.Open(path)
	if err != nil {
		v.Err = err
		return v
	}
	defer f.Close()
	v.Size = st.Size()
	v.Img, v.Format, v.Err = decode(f)
	return v
}

// maxPixels is the most pixels an image may have to be decoded (8192 x
// 8192, 256 MiB as RGBA). The size is read from the header first, so a small
// file that claims a huge image is not decoded.
const maxPixels = 8192 * 8192

// decode decodes an image after checking the size its header claims.
func decode(r io.ReadSeeker) (image.Image, string, error) {
	cfg, format, err := image.DecodeConfig(r)
	if err != nil {
		return nil, "", err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil, format, msg.Err2(dict.Dict.ImageTooLarge, cfg.Width, cfg.Height)
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, "", err
	}
	return image.Decode(r)
}

// FromData shows already-loaded image bytes (for example a
// rendered web page) under the given display name.
func FromData(name string, data []byte) *View {
	view := View{
		Path:      name,
		Size:      int64(len(data)),
		Id:        nextID(),
		Img:       nil,
		Format:    "",
		Err:       nil,
		CacheW:    0,
		CacheH:    0,
		CacheCell: [2]int{},
		CacheGen:  0,
		Cache:     nil,
	}
	v := &view
	v.Img, v.Format, v.Err = decode(bytes.NewReader(data))
	return v
}

// Name is the image's file name.
func (v *View) Name() string { return filepath.Base(v.Path) }

// Info is the line about the image shown under it: its size, or why it could
// not be loaded.
func (v *View) Info() msg.Msg {
	if v.Err != nil {
		return msg.T(dict.Dict.ImageCantLoad).Add(v.Err)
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
var cellW, cellH = 10, 20

// CellSize is the cell size in pixels that images are sized with.
func CellSize() (w, h int) { return cellW, cellH }

// SetCellSize records the cell size the terminal reports; zeros (not
// reported) keep the previous value.
func SetCellSize(w, h int) {
	if w > 0 && h > 0 {
		cellW, cellH = w, h
	}
}

var (
	idMu   sync.Mutex
	lastID = uint32(rand.IntN(1<<24 - 1))
)

// nextID returns a fresh Kitty image id. Ids start at a random point so
// that two shijimi in panes of one terminal do not replace each other's
// images. The id is carried in a 24-bit colour, so it stays below 1<<24.
func nextID() uint32 {
	idMu.Lock()
	defer idMu.Unlock()
	lastID++
	if lastID >= 1<<24 {
		lastID = 1
	}
	return lastID
}

// Fit returns the size an image of sw x sh pixels is shown at in a box
// of w x h cells: its pixel size (never enlarged) and the cells it spans.
func Fit(sw, sh, w, h int) (pw, ph, cols, rows int) {
	maxCols, maxRows := min(w, maxCells), min(h, maxCells)
	scale := min(float64(maxCols*cellW)/float64(sw), float64(maxRows*cellH)/float64(sh), 1)
	pw = max(1, int(math.Round(float64(sw)*scale)))
	ph = max(1, int(math.Round(float64(sh)*scale)))
	cols = max(1, min((pw+cellW-1)/cellW, maxCols))
	rows = max(1, min((ph+cellH-1)/cellH, maxRows))
	return pw, ph, cols, rows
}

// RowsFor returns the rows the image needs when it is w columns wide at most.
func (v *View) RowsFor(w int) int {
	b := v.Img.Bounds()
	_, _, _, rows := Fit(b.Dx(), b.Dy(), w, maxCells)
	return rows
}

// maxCells is the largest number of rows or columns an image may span.
var maxCells = 1 << 20

// LimitCells sets the largest number of rows or columns an image may span.
// Until it is called there is no limit an image reaches.
func LimitCells(n int) { maxCells = n }

// BlobFile, with the path of a file after it, is how a Pane names a picture
// read from that file.
const BlobFile = "file:"
