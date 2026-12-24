package search

// Geom is where the parts of the search window sit.
type Geom struct {
	X, Y, Pw, ph int // the window on screen
	Inner        int // cells between its borders
	Lw, Rw       int // the matched lines and the preview
	Bl, Br       int // the left and the right input field
	bodyH        int // rows of the matched lines and the preview
}

// GeomOn is where the parts of the search window are on a screen of w by h
// cells.
func GeomOn(w, h int) Geom {
	pw := min(w, max(30, w-2))
	ph := min(max(h-2, 14), h)
	inner := pw - 2
	lw := (inner - 1) / 2
	avail := inner - 2
	bl := (avail - 1) / 2
	const fixedRows = 13 // title, 2x3 field rows, toggles, status, divider, divider, keys, bottom
	return Geom{
		X:     (w - pw) / 2,
		Y:     min(1, max(0, h-ph)),
		Pw:    pw,
		ph:    ph,
		Inner: inner,
		Lw:    lw,
		Rw:    inner - 1 - lw,
		Bl:    bl,
		Br:    avail - 1 - bl,
		bodyH: max(1, ph-fixedRows),
	}
}

// fieldW is the width of input field i: the left column holds the search and
// include fields, the right one the replace and exclude fields.
func (g Geom) fieldW(i int) int {
	if i == FRepl || i == FExclude {
		return g.Br
	}
	return g.Bl
}

// Fit brings the window up to date for the frame about to be drawn: where it
// is, the widths of the inputs and the scroll that follows the cursor. The
// file of the preview is up to the caller (Unread, SetView). Drawing only
// reads them.
func (p *Panel) Fit(g Geom) {
	p.BodyH = g.bodyH
	p.rect = [4]int{g.X, g.Y, g.Pw, g.ph}
	// View() is one cell wider than Width when the cursor sits at the end.
	for i := range p.In {
		p.In[i].SetWidth(max(1, g.fieldW(i)-5))
	}
	if p.Cursor < p.Scroll {
		p.Scroll = p.Cursor
	}
	if p.Cursor >= p.Scroll+g.bodyH {
		p.Scroll = p.Cursor - g.bodyH + 1
	}
	p.Scroll = min(max(p.Scroll, 0), max(0, len(p.Res.Hits)-g.bodyH))
}

// Unread is the file of the selected line while the preview does not have it
// yet; ok is false when there is nothing to read.
func (p *Panel) Unread() (path string, ok bool) {
	h := p.Cur()
	if h == nil || h.Path == p.View.path {
		return "", false
	}
	return h.Path, true
}

// SetView gives the preview the file at path. No lines: it could not be read.
func (p *Panel) SetView(path string, lines [][]rune, colors [][]string) {
	p.View = View{path: path, Lines: lines, Colors: colors}
}

// Caret is the screen cell where text typed into the focused field goes. It
// follows the layout of the window as it is drawn.
func (p *Panel) Caret() (x, y int, ok bool) {
	if p.rect[2] == 0 {
		return 0, 0, false
	}
	// window border, gap, field border, padding
	x, y = p.rect[0]+4, p.rect[1]+2
	if p.Field == FRepl || p.Field == FExclude {
		x += (p.rect[2]-5)/2 + 1
	}
	if p.Field == FInclude || p.Field == FExclude {
		y += 3
	}
	if p.In[p.Field].Value() != "" {
		x += p.In[p.Field].Caret()
	}
	return x, y, true
}

// Click is a press on the screen cell (x, y): outside the window it closes.
func (p *Panel) Click(x, y int) {
	r := p.rect
	if x < r[0] || x >= r[0]+r[2] || y < r[1] || y >= r[1]+r[3] {
		p.Close()
	}
}
