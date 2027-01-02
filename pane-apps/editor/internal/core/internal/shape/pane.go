package shape

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/guide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
)

// pane.go is the panes of the editor: a text, a Markdown preview and an image. The two
// sides of a diff are in diffpane.go.

// PaneKind は Pane の中身の種類。
type PaneKind string

const (
	KindText    PaneKind = "text"
	KindImage   PaneKind = "image"
	KindDiff    PaneKind = "diff"
	KindPreview PaneKind = "preview"
)

// Pane はエディタの 1 つの区画。差分は左右の Pane を 2 つ返す。
type Pane struct {
	ID         string
	Title      Title
	Kind       PaneKind
	Viewport   style.Viewport
	Lines      []textline.Line       // 見えている行だけ。Kind が KindPreview のときは空で、行は Preview.Lines
	CurLine    int                   // カーソルのある行（バッファの行番号）。行の強調と相対行番号の基準。Cursors の描く位置とは別（選択が前向きのとき、描く位置は 1 つ前の文字になる）
	Cursors    []buffer.Pos          // 描くカーソルの位置。先頭が主のカーソルで、残りが複数カーソルの追加分
	Selections []view.Range          // Cursors と同じ並び。選択が無いカーソルは Start == End の空の範囲
	Image      *PaneImage            // Kind が KindImage のとき。読めなかったときは nil
	Caption    msg.Msg               // Kind が KindImage のとき、画像の説明の行（形式・大きさ・容量。読めなかったときはその理由）
	Diff       *gitdiff.DiffInfo     // Kind が KindDiff のとき
	Preview    *markdown.PreviewInfo // Kind が KindPreview のとき
	Dim        bool                  // Kind が KindDiff のとき、HEAD が remote とずれていて、この Pane が HEAD 側。Pane 全体（見出しと変更の帯も）を灰色に落として描く
}

// PaneImage は画像の Pane の画像。実体は Blob で引く（scene.Images.Named）。
type PaneImage struct {
	Blob   string
	Width  int
	Height int

	Format string // 画像の形式（png など）。Pane.Kind が KindImage のとき
	Size   int64  // ファイルの大きさ（バイト）。同上
}

// emptyPane is a pane of kind called id with nothing in it.
func emptyPane(id string, kind PaneKind, title Title, vw style.Viewport) Pane {
	return Pane{
		ID: id, Kind: kind, Title: title, Viewport: vw,
		Lines: nil, CurLine: 0, Cursors: nil, Selections: nil,
		Image: nil, Caption: msg.S(""), Diff: nil, Preview: nil, Dim: false,
	}
}

// PlainTitle is the title that says only what text it is, and whether it is unsaved.
func PlainTitle(text string, dirty bool) Title {
	return Title{
		Text: text, Dirty: dirty, ReadOnly: false, Peer: "", Copy: false, Copied: false,
		Added: 0, Deleted: 0, Note: msg.S(""), NoteWarn: false,
	}
}

// ---- a text ----

// Source is a text that a pane shows, and what the rest of the editor has on it.
type Source struct {
	ID           string
	Title        Title
	Buf          *buffer.Buffer
	Colors       [][]string    // the syntax colors of its lines, may be nil
	CursorAt     buffer.Pos    // where the cursor is drawn
	Extras       []ExtraCursor // cursors of a multi-cursor edit
	IndentGuides bool          // fill Line.Guides
	Diags        []lspdata.Diagnostic
	Point        *[2]int   // the lines the pointing lights (Line.Point), first and last; nil = none
	Under        hang.Rows // what hangs under its lines
	// Found is the matches of a search on lines of the text, the ones that are lit.
	Found func(lines []textline.Line) []view.Found
}

// ExtraCursor is a cursor of a multi-cursor edit with its selection (Start == End when
// it selects nothing).
type ExtraCursor struct {
	At  buffer.Pos
	Sel view.Range
}

// Look is how the cursors and the line numbers of a text are drawn.
type Look struct {
	Focused  bool
	Cursor   style.Style // the color of the cursors, which is the mode's
	Relative bool        // the line numbers count from the cursor
}

// Pane makes the Pane of the text, w columns wide with the line numbers and h rows
// high: the display rows in hold with their text split into spans by syntax color, the
// cursors and selections, the diagnostics and the indent guides, and what hangs under
// the lines. It changes nothing. The line numbers themselves, the widths of
// characters and the tab stops are the drawing side's work (the mapping from
// a screen column back to a rune is buffer.ColFromVisual).
func (s Source) Pane(w, h int, hold frame.RowRange) Pane {
	p := s.head(w, h)
	p.Lines = s.lines().Window(s.Buf, s.Colors, s.block(), hold.From, hold.To)
	return p
}

// rows is the display row at the top of the view, and the number of them all.
func (s Source) rows() (top, total int) {
	n := len(s.Buf.Lines)
	return s.Buf.ScrollRow + s.Under.In(0, s.Buf.ScrollRow), n + s.Under.In(0, n)
}

// InView is the display rows that a view h rows high shows.
func (s Source) InView(h int) frame.RowRange {
	top, _ := s.rows()
	return frame.RowRange{From: top, To: top + h}
}

// lines is how the lines are made.
func (s Source) lines() textline.View {
	unit := 0
	if s.IndentGuides {
		unit = s.Buf.IndentWidth()
	}
	return textline.View{Unit: unit, Diags: s.Diags, Point: s.Point, Under: s.Under}
}

// block is the block of the cursor, nil when there is none or without indent guides.
func (s Source) block() *guide.Block {
	if !s.IndentGuides {
		return nil
	}
	return guide.Around(s.Buf, s.Colors, s.CursorAt)
}

// head is Pane without the lines: the title, the viewport and the cursors and
// selections.
func (s Source) head(w, h int) Pane {
	b := s.Buf
	p := emptyPane(s.ID, KindText, s.Title, style.Viewport{
		Top: b.ScrollRow, Rows: h, Cols: max(0, w-textline.GutterWidth(b)),
		Left: b.ScrollCol, Total: len(b.Lines),
	})
	p.CurLine = b.Cur.Row
	// Cursors[0] is the main one; Selections is parallel to Cursors.
	p.Cursors = []buffer.Pos{s.CursorAt}
	p.Selections = []view.Range{{Start: s.CursorAt, End: s.CursorAt}}
	if from, to, ok := b.Selection(); ok {
		p.Selections[0] = view.Range{Start: from, End: to}
	}
	for _, x := range s.Extras {
		p.Cursors = append(p.Cursors, x.At)
		p.Selections = append(p.Selections, x.Sel)
	}
	return p
}

// editOf is what p, a pane of a text, and l say of the cursors, the selections and the
// line numbers. tab is the width of a tab, and found is the matches that are lit in it.
func editOf(p Pane, l Look, lit bool, tab int, found []view.Found) *view.Edit {
	edit := view.Edit{
		CurLine:    p.CurLine,
		Lit:        lit,
		Cursors:    p.Cursors,
		Selections: withoutFound(p.Selections, found),
		Cursor:     l.Cursor,
		Focused:    l.Focused,
		Relative:   l.Relative,
		Numbers:    p.Viewport.Total,
		TabWidth:   tab,
		Found:      found,
	}
	return &edit
}

// withoutFound is sel, the selections of a text, without the first one when it is the
// match in found that the text is at: that has a color of its own.
func withoutFound(sel []view.Range, found []view.Found) []view.Range {
	for _, f := range found {
		h := match.Hit{Row: f.Row, Start: f.Cols.Start, End: f.Cols.End}
		if f.Now && len(sel) > 0 && sel[0].Start == h.From() && sel[0].End == h.To() {
			sel[0] = view.Range{Start: h.To(), End: h.To()}
		}
	}
	return sel
}

// Text is the text in the room r, with nothing beside it.
func Text(s Source, l Look, r frame.PaneRoom, head view.Bar) view.Text {
	top, total := s.rows()
	hold := r.Hold.OrView(top, r.Rows, total)
	p := s.Pane(r.Cols, r.Rows, hold)
	vw := p.Viewport
	vw.Top, vw.Total = top, total
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   vw,
		From:   hold.From,
		Lines:  p.Lines,
		Edit:   editOf(p, l, true, s.Buf.TabWidth(), s.Found(p.Lines)),
		Side:   view.SideNone,
		Dim:    false,
		Images: nil,
		Bar:    ScrollOf(vw, nil, false),
		Start:  nil,
	}
}

// ---- a Markdown preview ----

// PreviewPane is the pane of the Markdown preview of the text at path, w columns wide,
// that shows info in rows rows. cur is the line of the cursor in the text.
func PreviewPane(path string, title Title, cur, w, rows int, info *markdown.PreviewInfo) Pane {
	p := emptyPane(path+"#preview", KindPreview, title, style.Viewport{Top: info.Top, Rows: rows, Cols: w, Total: info.Rows, Left: 0})
	p.CurLine, p.Preview = cur, info
	return p
}

// Preview is the preview that p shows, with the rows of shown, which begin at row from.
func Preview(p Pane, from int, shown markdown.PreviewInfo, head view.Bar) view.Text {
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   p.Viewport,
		From:   from,
		Lines:  PlainLines(shown.Lines),
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: TextImages(shown.Images),
		Bar:    ScrollOf(p.Viewport, nil, false),
		Start:  nil,
	}
}

// ---- an image ----

// ImagePane is the pane of the image v, w columns wide and h rows
// high: what the image is (Caption, and Image when it could be read; the pixels
// are what Image.Blob names).
func ImagePane(v *picture.View, w, h int) Pane {
	p := emptyPane(v.Path, KindImage, PlainTitle(v.Name(), false), style.Viewport{Rows: h, Cols: w, Top: 0, Left: 0, Total: 0})
	p.Caption = v.Info()
	if v.Err == nil {
		b := v.Img.Bounds()
		image := PaneImage{Blob: picture.BlobFile + v.Path, Width: b.Dx(), Height: b.Dy(), Format: v.Format, Size: v.Size}
		p.Image = &image
	}
	return p
}

// Image is the image v in the room r: a line that says what it is, and the image under
// it.
func Image(v *picture.View, r frame.PaneRoom, head view.Bar) view.Text {
	p := ImagePane(v, r.Cols, r.Rows)
	lines := []textline.Line{textline.Plain(0, []style.Span{view.Say(ansi.Truncate("  "+Say(p.Caption), r.Cols, "…"), style.StyleLineNo)})}
	var images []view.Image
	if im := p.Image; im != nil && r.Rows > 1 {
		images = []view.Image{{Row: 1, Rows: r.Rows - 1, Col: 0, Blob: im.Blob, W: im.Width, H: im.Height}}
	}
	for i := 1; i < r.Rows; i++ {
		lines = append(lines, textline.Plain(i, nil))
	}
	return view.Text{
		ID:     p.ID,
		Head:   head,
		View:   p.Viewport,
		From:   0,
		Lines:  lines,
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: images,
		Bar:    nil,
		Start:  nil,
	}
}
