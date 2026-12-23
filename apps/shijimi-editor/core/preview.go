package core

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/picture"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
)

// Markdown preview: a read-only rendering shown to the right of the buffer.
// mermaid code blocks are rendered to PNG by an external command
// (`mermaid-command` in config.toml) and drawn with the Kitty graphics protocol.
// Local images that have a line of their own are drawn the same way.

const mermaidDelay = 300 * time.Millisecond

// MdPreview is the Markdown preview beside the buffer of a tab.
type MdPreview struct {
	Mode  PreviewMode
	cache *markdown.Doc
	W     int
	ver   int
	gen   int
	// where the preview is scrolled to (a row of the rendered document), and
	// the cursor position it was made for: a cursor that moved takes the preview
	// along, the wheel moves it alone.
	Top int
	cur buffer.Pos
	// the <details> of the preview opened or closed with a click, by their ID
	// (MdDetailsRow); the others are as written
	detailsOpen map[int]bool

	// mermaid fences and image sources found at scanVer (scanned reports
	// whether that is valid)
	scanned    bool
	scanVer    int
	scanBlocks []string
	scanImages []string
}

// previewJobs are the mermaid diagrams and images of the Markdown preview,
// loading or loaded.
type previewJobs struct {
	Mermaid map[string]*previewJob
	Images  map[string]*previewJob // by file path
	// Gen counts finished jobs, so the preview is drawn again when one finishes.
	Gen int
}

// previewJob is a mermaid diagram or an image of the preview being loaded,
// or the result.
type previewJob struct {
	done bool
	Err  msg.Msg
	Img  *picture.View

	// stamp is the size and modification time of an image file when it was
	// last read; a change makes it read again.
	Stamp fileStamp
}

// fileStamp tells whether a file changed. The zero value is a missing file.
type fileStamp struct {
	size int64
	mod  time.Time
}

func statStamp(path string) fileStamp {
	st, err := os.Stat(path)
	if err != nil {
		return fileStamp{size: 0, mod: time.Time{}}
	}
	return fileStamp{size: st.Size(), mod: st.ModTime()}
}

// MermaidStartMsg asks to render the Mermaid diagram Code, cached under Key.
type MermaidStartMsg struct{ Key, Code string }

// MermaidDoneMsg is a rendered Mermaid diagram, or Err.
type MermaidDoneMsg struct {
	key string
	png string
	Err error
}

// MermaidBlocks returns the source of every mermaid fence in a document.
// It runs the renderer itself so the blocks found are exactly those the
// preview asks to draw.
func MermaidBlocks(text string) []string {
	blocks, _ := previewSources(text)
	return blocks
}

// previewSources returns the mermaid fences and the sources of the images
// shown on their own line, as the preview finds them.
func previewSources(text string) (blocks, images []string) {
	markdown.Render(text, 80, markdown.Opts{
		Mermaid: func(code string, _ int) *markdown.Media {
			blocks = append(blocks, code)
			return nil
		},
		Image: func(_, src string, _ int) *markdown.Media {
			images = append(images, src)
			return nil
		},
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
	}, LexSpans)
	return blocks, images
}

// mdImagePath resolves an image source against the Markdown file that names
// it. It returns "" for sources that are not local files.
func mdImagePath(mdPath, src string) string {
	if src == "" || strings.Contains(src, "://") || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "#") {
		return ""
	}
	if u, err := url.PathUnescape(src); err == nil {
		src = u
	}
	if filepath.IsAbs(src) {
		return src
	}
	return filepath.Join(filepath.Dir(mdPath), src)
}

// MdImageDoneMsg is an image of the Markdown preview, loaded from Path.
type MdImageDoneMsg struct {
	Path  string
	Stamp fileStamp
	Img   *picture.View
}

// MermaidKey is the cache key of the diagram code.
func (a *Core) MermaidKey(code string) string {
	sum := sha1.Sum([]byte(a.Cfg.Editor.MermaidCommand + "\x00" + code))
	return hex.EncodeToString(sum[:])
}

func mermaidCacheDir() string {
	d, err := os.UserCacheDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "shijimi", "mermaid")
}

// PreviewMode is how a Markdown tab shows its preview.
type PreviewMode int

const (
	PreviewOff   PreviewMode = iota
	PreviewSplit             // beside the buffer
	PreviewFull              // the preview alone, using the whole editor area
)

// TogglePreview cycles off → beside the buffer → full width → off.
func (a *Core) TogglePreview() []Effect {
	t := a.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) {
		a.Status.Fail(msg.Err("preview.needmd"))
		return nil
	}
	t.Md.Mode = (t.Md.Mode + 1) % (PreviewFull + 1)
	if t.Md.Mode == PreviewOff {
		t.Md.detailsOpen, t.Md.cache = nil, nil // a <details> opened in the preview is closed again
	}
	t.Md.scanned = false
	// the editor width changed: follow the cursor again from the left edge,
	// or a column scrolled to in the narrower view stays scrolled when it widens
	t.Buf.ScrollCol, a.Follow = 0, true
	a.Comp, a.Hover.Text = nil, "" // popups are anchored to the hidden buffer
	if t.Md.Mode == PreviewFull && a.Helix.Mode == ModeInsert {
		a.Helix.Mode = ModeNormal // keystrokes must not edit a buffer that is not visible
	}
	return nil
}

// ShowPreview shows the preview beside the buffer of the current file, as the
// first press of the preview key does. It is for the start with --preview: a
// file that is not Markdown stays as it is, with no message.
func (a *Core) ShowPreview() {
	t := a.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) || t.Md.Mode != PreviewOff {
		return
	}
	a.TogglePreview()
}

// SyncPreview starts rendering for mermaid blocks and loading the images of
// the visible preview. The lists are cached per buffer version, so each call
// only does a few map lookups and a stat of each image.
func (a *Core) SyncPreview() []Effect {
	cmds := [][]Effect{a.syncMDImages()}
	blocks := a.wantedMermaid()
	if len(blocks) == 0 {
		return Batch(cmds...)
	}
	if a.Previews.Mermaid == nil {
		a.Previews.Mermaid = map[string]*previewJob{}
	}
	for _, code := range blocks {
		key := a.MermaidKey(code)
		if _, ok := a.Previews.Mermaid[key]; ok {
			continue
		}
		previewJob2 := previewJob{
			done:  false,
			Err:   msg.Msg{Key: "", Args: nil},
			Img:   nil,
			Stamp: fileStamp{size: 0, mod: time.Time{}},
		}
		job := &previewJob2
		a.Previews.Mermaid[key] = job
		png := filepath.Join(mermaidCacheDir(), key+".png")
		if _, err := os.Stat(png); err == nil {
			job.done, job.Img = true, picture.Load(png)
			continue
		}
		if strings.TrimSpace(a.Cfg.Editor.MermaidCommand) == "" {
			job.done, job.Err = true, msg.T("preview.nomermaid")
			continue
		}
		code := code
		cmds = append(cmds, []Effect{StartTimer{After: mermaidDelay, Fire: MermaidStartMsg{Key: key, Code: code}}})
	}
	return Batch(cmds...)
}

// HandleMermaidStart renders a diagram, unless it left the file meanwhile.
func (a *Core) HandleMermaidStart(m MermaidStartMsg) []Effect {
	// drop the job if the user kept typing and the block no longer exists
	wanted := false
	for _, code := range a.wantedMermaid() {
		if a.MermaidKey(code) == m.Key {
			wanted = true
		}
	}
	if !wanted {
		delete(a.Previews.Mermaid, m.Key)
		return nil
	}
	command := a.Cfg.Editor.MermaidCommand
	return async(func() Event {
		dir := mermaidCacheDir()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return MermaidDoneMsg{key: m.Key, Err: err, png: ""}
		}
		in := filepath.Join(dir, m.Key+".mmd")
		out := filepath.Join(dir, m.Key+".png")
		if err := os.WriteFile(in, []byte(m.Code), 0o644); err != nil {
			return MermaidDoneMsg{key: m.Key, Err: err, png: ""}
		}
		defer os.Remove(in)
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		line := strings.NewReplacer("{in}", ShellQuote(in), "{out}", ShellQuote(out)).Replace(command)
		if b, err := exec.CommandContext(ctx, "sh", "-c", line).CombinedOutput(); err != nil {
			msg := strings.TrimSpace(string(b))
			if msg == "" {
				msg = err.Error()
			}
			os.Remove(out)
			return MermaidDoneMsg{key: m.Key, Err: fmt.Errorf("%s", strings.SplitN(msg, "\n", 2)[0]), png: ""}
		}
		return MermaidDoneMsg{key: m.Key, png: out, Err: nil}
	})
}

// MermaidDone keeps a rendered diagram for the preview.
func (pj *previewJobs) MermaidDone(m MermaidDoneMsg) {
	job := pj.Mermaid[m.key]
	if job == nil {
		return
	}
	job.done = true
	pj.Gen++
	if m.Err != nil {
		job.Err = msg.Of(m.Err)
		return
	}
	job.Img = picture.Load(m.png)
	if job.Img.Err != nil {
		job.Err = msg.Of(job.Img.Err)
		job.Img = nil
	}
}

// syncMDImages starts loading the images of the visible preview, and loads
// an image again when its file changed. Decoding runs off the UI loop, so a
// large image does not stall typing. Images no longer in the preview are
// freed.
func (a *Core) syncMDImages() []Effect {
	t := a.CurText()
	if t == nil || t.Md.Mode == PreviewOff {
		return nil
	}
	wanted := map[string]bool{}
	var cmds [][]Effect
	for _, src := range t.images() {
		path := mdImagePath(t.Buf.Path, src)
		if path == "" || wanted[path] {
			continue
		}
		wanted[path] = true
		stamp := statStamp(path)
		job, ok := a.Previews.Images[path]
		if ok && job.Stamp == stamp {
			continue
		}
		if !ok {
			if a.Previews.Images == nil {
				a.Previews.Images = map[string]*previewJob{}
			}
			previewJob2 := previewJob{
				done:  false,
				Err:   msg.Msg{Key: "", Args: nil},
				Img:   nil,
				Stamp: fileStamp{size: 0, mod: time.Time{}},
			}
			job = &previewJob2
			a.Previews.Images[path] = job
		}
		// a job being read again keeps showing the old result until the new one arrives
		job.Stamp = stamp
		cmds = append(cmds, async(func() Event { return MdImageDoneMsg{Path: path, Stamp: stamp, Img: picture.Load(path)} }))
	}
	for path, job := range a.Previews.Images {
		if !wanted[path] {
			if job.Img != nil {
				a.port.ImageClosed(job.Img.Id)
			}
			delete(a.Previews.Images, path)
			// a preview drawn before (another tab's) still refers to the
			// freed image; draw it again so it says the image is loading
			a.Previews.Gen++
		}
	}
	return Batch(cmds...)
}

// HandleMDImageDone keeps a loaded image for the preview, unless the file
// changed meanwhile.
func (a *Core) HandleMDImageDone(m MdImageDoneMsg) {
	job := a.Previews.Images[m.Path]
	if job == nil || job.Stamp != m.Stamp {
		return // dropped, or the file changed again while it was read
	}
	if job.Img != nil {
		a.port.ImageClosed(job.Img.Id)
	}
	job.done, job.Img, job.Err = true, nil, msg.Msg{Key: "", Args: nil}
	a.Previews.Gen++
	if err := m.Img.Err; err != nil {
		// the path is shown already; keep only the reason
		if pe, ok := errors.AsType[*fs.PathError](err); ok {
			err = pe.Err
		}
		job.Err = msg.Of(err)
		return
	}
	job.Img = m.Img
}

// mdImageLines makes the rows of an image that has a line of its own in the
// preview of the Markdown file mdPath, the same way as a mermaid diagram.
// Images that are not local files are left to be shown as text.
func (a *Core) mdImageLines(mdPath string) func(alt, src string, w int) *markdown.Media {
	return func(alt, src string, w int) *markdown.Media {
		path := mdImagePath(mdPath, src)
		if path == "" {
			return nil
		}
		label := func() ([]style.Line, []markdown.Copy) {
			return []style.Line{markdown.Row(markdown.FitSpans(markdown.InlineFlat("🖼 "+alt, style.Span{
				Style:     style.StyleMdImage,
				Text:      "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}), w)...)}, nil
		}
		return jobLines(a.text, a.Previews.Images[path], picture.BlobFile+path, w, msg.T("preview.loadingimage"), src+": ", label)
	}
}

// blobMermaid, with the key of its source, is the Blob of a mermaid diagram of
// the preview. That of a local image is a picture.BlobFile.
const blobMermaid = "mermaid:"

// Image is the image that a Blob of the preview names, nil when it is
// gone.
func (pj *previewJobs) Image(blob string) *picture.View {
	if path, ok := strings.CutPrefix(blob, picture.BlobFile); ok {
		if job := pj.Images[path]; job != nil {
			return job.Img
		}
	}
	if key, ok := strings.CutPrefix(blob, blobMermaid); ok {
		if job := pj.Mermaid[key]; job != nil {
			return job.Img
		}
	}
	return nil
}

// jobLines makes the rows of a mermaid diagram or an image. When it is ready
// they are empty rows the image fills, named by blob. Until then, or when it
// failed, they are above (the source, or the image's alt text) with a line
// that says it is loading or what went wrong.
func jobLines(tr func(msg.Msg) string, job *previewJob, blob string, w int, loading msg.Msg, errPrefix string, above func() ([]style.Line, []markdown.Copy)) *markdown.Media {
	note := func(text msg.Msg, err bool) *markdown.Media {
		st := style.StyleLineNo
		if err {
			st = style.StyleError
		}
		lines, cp := above()
		if cp != nil {
			cp = append(cp, markdown.Copy{
				Skip:      false,
				From:      0,
				Exact:     false,
				To:        0,
				Cont:      false,
				Space:     false,
				Cells:     nil,
				CellSpace: nil,
			})
		}
		media := markdown.Media{
			Lines: append(lines, markdown.Row(style.Span{
				Text:      cells.Fit(" "+tr(text), w),
				Style:     st,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			})),
			Copy:  cp,
			Image: nil,
			Tight: false,
		}
		return &media
	}
	switch {
	case job == nil || !job.done:
		return note(loading, false)
	case !job.Err.IsZero() || job.Img == nil:
		return note(msg.Cat(errPrefix, job.Err), true)
	}
	b := job.Img.Img.Bounds()
	rows := make([]style.Line, Clamp(job.Img.RowsFor(w), 3, 28))
	for i := range rows {
		rows[i] = markdown.Row()
	}
	imageRef := markdown.ImageRef{Blob: blob, Width: b.Dx(), Height: b.Dy()}
	media := markdown.Media{
		Lines: rows,
		Tight: job.Img.RowsFor(w) < 3,
		Image: &imageRef,
		Copy:  nil,
	}
	return &media
}

// ShellQuote is s quoted for sh.
func ShellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// MermaidLines makes the rows of one diagram (or its placeholder) for the preview.
func (a *Core) MermaidLines(code string, w int) *markdown.Media {
	source := func() ([]style.Line, []markdown.Copy) {
		return markdown.CodeBlockCopy(strings.Split(code, "\n"), "mermaid", w, LexSpans)
	}
	key := a.MermaidKey(code)
	return jobLines(a.text, a.Previews.Mermaid[key], blobMermaid+key, w, msg.T("preview.rendering"), "mermaid: ", source)
}

// fresh reports whether t's cached preview (prevCache) is the document
// rendered at width w as the buffer and the images are now.
func (pj *previewJobs) fresh(t *Tab, w int) bool {
	return t.Md.cache != nil && t.Md.W == w && t.Md.ver == t.Buf.Version && t.Md.gen == pj.Gen
}

// renderPreview renders the Markdown of t at width w.
func (a *Core) renderPreview(t *Tab, w int) markdown.Doc {
	return markdown.Render(t.Buf.Text(), w, markdown.Opts{
		Mermaid: a.MermaidLines, Image: a.mdImageLines(t.Buf.Path), FrontMatter: true,
		DetailsOpen: func(id int, def bool) bool {
			if open, ok := t.Md.detailsOpen[id]; ok {
				return open
			}
			return def
		},
		DetailsName: a.text(msg.T("preview.details.name")),
		DetailsHint: func(open bool) string {
			if open {
				return a.text(msg.T("preview.details.close"))
			}
			return a.text(msg.T("preview.details.open"))
		},
		Wrapped: nil,
		Exact:   nil,
	}, LexSpans)
}

// FitPreview makes the cache of t's preview (prevCache) the document rendered
// at width w, made again when the width, the buffer or an image changed. The
// front end calls it before drawing (fit), so BuildPreviewPane only reads it.
func (a *Core) FitPreview(t *Tab, w int) {
	if a.Previews.fresh(t, w) {
		return
	}
	doc := a.renderPreview(t, w)
	t.Md.cache = &doc
	t.Md.W, t.Md.ver, t.Md.gen = w, t.Buf.Version, a.Previews.Gen
}

// BuildPreviewPane makes the Pane of the Markdown preview of t, w columns
// wide and h rows high: the part of the document in view, scrolled so the part
// around the editor cursor is visible after the cursor moved, and where the
// wheel left it otherwise (WheelPreview). It only keeps that place in the tab
// (PrevTop): it reads the document FitPreview cached for width w, or renders
// one for this call alone when the cache is not for it. Two bottom rows stay
// empty, shrinking that margin when needed to keep at least one text row.
// Viewport.Rows is the text height, shared by scrolling and the scroll bar.
func (a *Core) BuildPreviewPane(t *Tab, w, h int) Pane {
	var doc markdown.Doc
	if a.Previews.fresh(t, w) {
		doc = *t.Md.cache
	} else {
		doc = a.renderPreview(t, w)
	}
	all := doc.Lines
	h = max(0, h)
	rows := min(h, max(1, h-2))
	top := 0
	if span := len(all) - rows; span > 0 {
		if t.Buf.Cur != t.Md.cur {
			if len(t.Buf.Lines) == 1 {
				top = t.Buf.Cur.Col * span / max(1, len(t.Buf.Lines[0]))
			} else {
				top = t.Buf.Cur.Row * span / (len(t.Buf.Lines) - 1)
			}
		} else {
			top = t.Md.Top
		}
		top = Clamp(top, 0, span)
	}
	t.Md.Top, t.Md.cur = top, t.Buf.Cur
	end := min(len(all), top+rows)
	var lines []style.Line
	for i, l := range all[top:end] {
		l.No = top + i
		lines = append(lines, l)
	}
	images := []markdown.PreviewImage{}
	for _, im := range doc.Images {
		if im.Row < end && im.Row+im.Rows > top {
			images = append(images, im)
		}
	}
	previewInfo := markdown.PreviewInfo{Top: top, Rows: len(all), Lines: lines, Images: images}
	return Pane{
		ID:   t.Path() + "#preview",
		Kind: KindPreview,
		Title: Title{
			Text:     t.Title(),
			Dirty:    t.dirty(),
			ReadOnly: false,
			Peer:     "",
			Copy:     false,
			Copied:   false,
			Added:    0,
			Deleted:  0,
			Note:     msg.Msg{Key: "", Args: nil},
			NoteWarn: false,
		},
		Viewport: style.Viewport{
			Top:   top,
			Rows:  rows,
			Cols:  w,
			Total: len(all),
			Left:  0,
		},
		CurLine:    t.Buf.Cur.Row,
		Preview:    &previewInfo,
		Lines:      nil,
		Cursors:    nil,
		Selections: nil,
		Image:      nil,
		Caption:    msg.Msg{Key: "", Args: nil},
		Diff:       nil,
		Dim:        false,
	}
}

// PreviewDetailsAt returns the ID of the <details> whose summary is on row of
// t's preview, w columns wide.
func (a *Core) PreviewDetailsAt(t *Tab, w, row int) (int, bool) {
	for _, d := range a.previewDoc(t, w).Details {
		if d.Row == row {
			return d.ID, true
		}
	}
	return 0, false
}

// ToggleDetails opens the <details> id of t's preview when it is closed, and
// closes it when it is open.
func (a *Core) ToggleDetails(t *Tab, id int) {
	open := false
	if defs := previewDetailsDefaults(t.Buf.Text()); id < len(defs) {
		open = defs[id]
	}
	if v, ok := t.Md.detailsOpen[id]; ok {
		open = v
	}
	if t.Md.detailsOpen == nil {
		t.Md.detailsOpen = map[int]bool{}
	}
	t.Md.detailsOpen[id] = !open
	a.PrevSel = PreviewSel{
		On:       false,
		Dragging: false,
		A:        TextPos{Row: 0, Col: 0},
		B:        TextPos{Row: 0, Col: 0},
		tab:      nil,
		w:        0,
		ver:      0,
		gen:      0,
		details:  0,
	}
	a.Previews.Gen++ // the preview is made again
}

// previewDetailsDefaults is how each <details> of the document is written,
// by its ID: open (<details open>) or closed.
func previewDetailsDefaults(src string) []bool {
	var out []bool
	var walk func([]markdown.Block)
	walk = func(bs []markdown.Block) {
		for _, b := range bs {
			if b.Kind == markdown.Details {
				out = append(out, b.Open)
			}
			walk(b.Inner)
		}
	}
	walk(markdown.Parse(src, true))
	return out
}

// PreviewBarClick scrolls t's Markdown preview, w text columns by h rows,
// to the rendered rows represented by bar cell i, leaving the editor cursor.
func (a *Core) PreviewBarClick(t *Tab, w, h, i int) {
	if i < 0 || i >= h {
		return
	}
	p := a.BuildPreviewPane(t, w, h)
	rows := p.Viewport.Rows
	if i >= rows {
		return
	}
	t.Md.Top = min(BarTarget(i, rows, p.Viewport.Total), max(0, p.Viewport.Total-rows))
}

// wantedMermaid returns the mermaid blocks on screen: in the current tab's
// preview, and in an open review comment or comment editor.
func (a *Core) wantedMermaid() []string {
	var out []string
	if t := a.CurText(); t != nil && t.Md.Mode != PreviewOff {
		out = t.mermaidBlocks()
	}
	return append(append([]string(nil), out...), a.reviewMermaid()...)
}

// mermaidBlocks returns the tab's mermaid fences.
func (t *Tab) mermaidBlocks() []string {
	t.scan()
	return t.Md.scanBlocks
}

// images returns the sources of the tab's images that have a line of their own.
func (t *Tab) images() []string {
	t.scan()
	return t.Md.scanImages
}

// scan finds the mermaid fences and images again, only after the buffer changed.
func (t *Tab) scan() {
	if !t.Md.scanned || t.Md.scanVer != t.Buf.Version {
		t.Md.scanBlocks, t.Md.scanImages = previewSources(t.Buf.Text())
		t.Md.scanVer, t.Md.scanned = t.Buf.Version, true
	}
}

// FullPreview reports whether t is showing the Markdown preview alone. In
// diff mode the diff takes the whole area instead, so the buffer stays
// visible and editable.
func (a *Core) FullPreview(t *Tab) bool {
	return t.IsText() && t.Md.Mode == PreviewFull && a.Gd.FileOf(t) == nil
}
