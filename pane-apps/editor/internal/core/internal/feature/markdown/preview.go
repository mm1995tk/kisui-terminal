package markdown

import (
	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The Markdown preview: a read-only rendering shown to the right of the
// buffer, or in its place.

// PreviewMode is how a Markdown tab shows its preview.
type PreviewMode int

const (
	PreviewOff   PreviewMode = iota
	PreviewSplit             // beside the buffer
	PreviewFull              // the preview alone, using the whole editor area
)

// Preview is the Markdown preview of one buffer.
type Preview struct {
	mode  PreviewMode
	cache *Doc
	w     int // the width cache was rendered at
	ver   int
	gen   int
	// where the preview is scrolled to (a row of the rendered document), and
	// the cursor position it was made for: a cursor that moved takes the preview
	// along, the wheel moves it alone.
	top int
	cur buffer.Pos
	// the <details> of the preview opened or closed with a click, by their ID
	// (DetailsRow); the others are as written
	detailsOpen map[int]bool

	// mermaid fences and image sources found at scanVer (scanned reports
	// whether that is valid)
	scanned    bool
	scanVer    int
	scanBlocks []string
	scanImages []string
}

// NewPreview is a preview that is not shown.
func NewPreview() Preview {
	return Preview{
		mode:        PreviewOff,
		cache:       nil,
		w:           0,
		ver:         0,
		gen:         0,
		top:         0,
		cur:         buffer.Pos{Row: 0, Col: 0},
		detailsOpen: nil,
		scanned:     false,
		scanVer:     0,
		scanBlocks:  nil,
		scanImages:  nil,
	}
}

// Shown is a preview as the screen shows it: that of the buffer Buf, Width columns
// of text wide, made with Kit.
type Shown struct {
	*Preview
	Buf   *buffer.Buffer
	Width int
	Kit   Kit
}

// Mode is how the preview is shown.
func (p *Preview) Mode() PreviewMode { return p.mode }

// Top is the row of the rendered document the preview is scrolled to.
func (p *Preview) Top() int { return p.top }

// Width is the width it was last made for.
func (p *Preview) Width() int { return p.w }

// Next cycles off → beside the buffer → full width → off.
func (p *Preview) Next() {
	p.mode = (p.mode + 1) % (PreviewFull + 1)
	if p.mode == PreviewOff {
		p.detailsOpen, p.cache = nil, nil // a <details> opened in the preview is closed again
	}
	p.scanned = false
}

// ShowText puts a preview that hides the buffer beside it.
func (p *Preview) ShowText() {
	if p.mode == PreviewFull {
		p.mode, p.scanned = PreviewSplit, false
	}
}

// Restore shows the preview in mode, as it was when the editor was left.
func (p *Preview) Restore(mode PreviewMode) { p.mode = mode }

// ScrollTo puts row row of the rendered document at the top, and leaves the cursor
// of the buffer where it is.
func (p *Preview) ScrollTo(row int) { p.top = max(0, row) }

// Scroll moves the preview by rows of the rendered document, and leaves the
// cursor of the buffer where it is.
func (p *Preview) Scroll(rows int) {
	p.top = max(0, p.top+rows) // Window clamps it to the end
}

// Diagrams returns the mermaid fences of b, the buffer of the preview.
func (p *Preview) Diagrams(b *buffer.Buffer) []string {
	p.scan(b)
	return p.scanBlocks
}

// Images returns the sources of the images of b, the buffer of the preview,
// that have a line of their own.
func (p *Preview) Images(b *buffer.Buffer) []string {
	p.scan(b)
	return p.scanImages
}

// scan finds the mermaid fences and images again, only after the buffer changed.
func (p *Preview) scan(b *buffer.Buffer) {
	if !p.scanned || p.scanVer != b.Version {
		p.scanBlocks, p.scanImages = sources(b.Text())
		p.scanVer, p.scanned = b.Version, true
	}
}

// fresh reports whether the document cached in v is the one rendered at its
// width as the buffer and the images are now.
func (s *State) fresh(v Shown) bool {
	return v.cache != nil && v.w == v.Width && v.ver == v.Buf.Version && v.gen == s.gen
}

// render renders the document of v.
func (s *State) render(v Shown) Doc {
	k := v.Kit
	return Render(v.Buf.Text(), v.Width, Opts{
		Mermaid:     func(code string, w int) *Media { return s.DiagramLines(k, code, w) },
		Image:       s.imageLines(k, v.Buf.Path),
		FrontMatter: true,
		DetailsOpen: func(id int, def bool) bool {
			if open, ok := v.detailsOpen[id]; ok {
				return open
			}
			return def
		},
		DetailsName: dict.Current().PreviewDetailsName(),
		DetailsHint: func(open bool) string {
			if open {
				return dict.Current().PreviewDetailsClose()
			}
			return dict.Current().PreviewDetailsOpen()
		},
		Wrapped: nil,
		Exact:   nil,
		seq:     nil,
		lex:     nil,
	})
}

// doc is the document of v.
func (s *State) doc(v Shown) Doc {
	if s.fresh(v) {
		return *v.cache
	}
	return s.render(v)
}

// Fit makes the cache of the preview the document of v, rendered again when the
// width, the buffer or an image changed. Window only reads it, so that drawing
// changes nothing.
func (s *State) Fit(v Shown) {
	if s.fresh(v) {
		return
	}
	doc := s.render(v)
	v.cache = &doc
	v.w, v.ver, v.gen = v.Width, v.Buf.Version, s.gen
}

// Window is the part of the document of v in view on a preview h rows high, and
// the rows its text has: scrolled so the part around the cursor of the buffer
// is visible after the cursor moved, and where the wheel left it otherwise
// (Scroll). It only keeps that place in the preview (Top): it reads the
// document Fit cached for the width, or renders one for this call alone when
// the cache is not for it. Two bottom rows stay empty, shrinking that margin
// when needed to keep at least one text row.
func (s *State) Window(v Shown, h int) (PreviewInfo, int) {
	doc := s.doc(v)
	all := doc.Lines
	h = max(0, h)
	rows := min(h, max(1, h-2))
	top := 0
	if span := len(all) - rows; span > 0 {
		if v.Buf.Cur != v.cur {
			if len(v.Buf.Lines) == 1 {
				top = v.Buf.Cur.Col * span / max(1, len(v.Buf.Lines[0]))
			} else {
				top = v.Buf.Cur.Row * span / (len(v.Buf.Lines) - 1)
			}
		} else {
			top = v.top
		}
		top = max(0, min(top, span))
	}
	v.top, v.cur = top, v.Buf.Cur
	info := doc.part(top, min(len(all), top+rows))
	info.Top = top
	return info, rows
}

// Part is the rows [from, to) of the document of v, wherever its preview is
// scrolled to.
func (s *State) Part(v Shown, from, to int) PreviewInfo {
	doc := s.doc(v)
	return doc.part(max(0, from), min(len(doc.Lines), to))
}

// part is the rows [top, end) of d, with the images on them.
func (d *Doc) part(top, end int) PreviewInfo {
	var lines []style.Line
	for i, l := range d.Lines[top:max(top, end)] {
		l.No = top + i
		lines = append(lines, l)
	}
	images := []PreviewImage{}
	for _, im := range d.Images {
		if im.Row < end && im.Row+im.Rows > top {
			images = append(images, im)
		}
	}
	return PreviewInfo{Top: top, Rows: len(d.Lines), Lines: lines, Images: images}
}

// detailsAt returns the ID of the <details> whose summary is on row of the
// document of v.
func (s *State) detailsAt(v Shown, row int) (int, bool) {
	for _, d := range s.doc(v).Details {
		if d.Row == row {
			return d.ID, true
		}
	}
	return 0, false
}

// toggleDetails opens the <details> id of v when it is closed, and closes it
// when it is open.
func (s *State) toggleDetails(v Shown, id int) {
	open := false
	if defs := detailsDefaults(v.Buf.Text()); id < len(defs) {
		open = defs[id]
	}
	if o, ok := v.detailsOpen[id]; ok {
		open = o
	}
	if v.detailsOpen == nil {
		v.detailsOpen = map[int]bool{}
	}
	v.detailsOpen[id] = !open
	s.DropSel()
	s.gen++ // the preview is made again
}

// detailsDefaults is how each <details> of the document is written, by its ID:
// open (<details open>) or closed.
func detailsDefaults(src string) []bool {
	var out []bool
	var walk func([]Block)
	walk = func(bs []Block) {
		for _, b := range bs {
			if b.Kind == Details {
				out = append(out, b.Open)
			}
			walk(b.Inner)
		}
	}
	walk(Parse(src, true))
	return out
}

// uncolored is a lexFunc for a document that is not shown: a line of code is
// one run of the plain color.
func uncolored(text string, _ chroma.Lexer) []style.Span { return []style.Span{PlainSpan(text)} }
