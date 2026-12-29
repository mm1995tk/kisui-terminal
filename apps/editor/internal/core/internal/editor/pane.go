package editor

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/guide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/hang"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
)

// PaneKind は Pane の中身の種類。
type PaneKind string

const (
	KindText    PaneKind = "text"
	KindImage   PaneKind = "image"
	KindDiff    PaneKind = "diff"
	KindPreview PaneKind = "preview"
	KindWelcome PaneKind = "welcome"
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
	Selections []Range               // Cursors と同じ並び。選択が無いカーソルは Start == End の空の範囲
	Image      *PaneImage            // Kind が KindImage のとき。読めなかったときは nil
	Caption    msg.Msg               // Kind が KindImage のとき、画像の説明の行（形式・大きさ・容量。読めなかったときはその理由）
	Diff       *gitdiff.DiffInfo     // Kind が KindDiff のとき
	Preview    *markdown.PreviewInfo // Kind が KindPreview のとき
	Dim        bool                  // Kind が KindDiff のとき、HEAD が remote とずれていて、この Pane が HEAD 側。Pane 全体（見出しと変更の帯も）を灰色に落として描く
}

// Title はペインのタイトル行。
type Title struct {
	Text     string // ファイル名など
	Dirty    bool
	ReadOnly bool
	Peer     string // 差分の相手など
	Copy     bool   // 相対パスをコピーするアイコンをパスの先頭に出す（ファイルのパスがあるとき）
	Copied   bool   // パスをコピーした直後で、アイコンがコピーできたことを示す

	// 差分の Pane（変更後の側）のタイトル。
	Added    int     // 足した行の数
	Deleted  int     // 消した行の数
	Note     msg.Msg // レビューの注記
	NoteWarn bool    // 注記が警告（PR の先頭と作業ツリーが食い違っている）
}

// Range は [Start, End) の範囲。
type Range struct {
	Start buffer.Pos
	End   buffer.Pos
}

// PaneImage は画像の Pane の画像。実体は Blob で引く（State.BlobImage）。
type PaneImage struct {
	Blob   string
	Width  int
	Height int

	Format string // 画像の形式（png など）。Pane.Kind が KindImage のとき
	Size   int64  // ファイルの大きさ（バイト）。同上
}

// PaneOpts is what App decides about the contents of a text pane, apart from
// the buffer itself. How it is drawn (focus, search highlight, line number
// style, diff colors) stays with EditorOpts.
// extraCursor is a cursor of a multi-cursor edit with its selection (an empty pair
// when it selects nothing).
type extraCursor struct {
	cursor buffer.Pos
	sel    [2]buffer.Pos
}

// PaneOpts are the options a text pane is built with.
type PaneOpts struct {
	cursorAt     buffer.Pos    // where the cursor is drawn
	extras       []extraCursor // cursors of a multi-cursor edit
	IndentGuides bool          // fill Line.Guides
	title        *Title        // the title row of the pane, nil = just the file name
	diags        []lspdata.Diagnostic
	point        *[2]int        // the lines the pointing lights (Line.Point), first and last; nil = none
	marks        map[int]string // the lines with a mark of an agent (shj mark) and their notes; nil = none
	bubble       hang.Bubble    // the room for the bubble of the pointing; no rows = none
}

// BuildTextPane makes the Pane of the buffer of t as it is now: the
// lines in view (scrolled by the buffer's ScrollRow, h rows of them at most)
// with their text split into spans by syntax color, the cursors and
// selections, the diagnostics and the indent guides, and the note row of each
// line with a mark (o.marks) under it, and blank rows where the bubble of the
// pointing goes (o.bubble). It changes nothing. w is the width of
// the pane with the line numbers; the line numbers themselves, the widths of
// characters and the tab stops are the drawing side's work (the mapping from
// a screen column back to a rune is buffer.ColFromVisual).
func BuildTextPane(t *Tab, w, h int, o PaneOpts) Pane {
	b := t.Buf
	p := textPaneHead(t, w, h, o)
	colors := t.Hl.Colors(b)
	p.Lines = o.view(b).Lines(b, colors, paneBlock(b, colors, o), h)
	return p
}

// buildTextPane is BuildTextPane with the display rows in hold for its lines.
func buildTextPane(t *Tab, w, h int, o PaneOpts, hold RowRange) Pane {
	b := t.Buf
	p := textPaneHead(t, w, h, o)
	colors := t.Hl.Colors(b)
	p.Lines = o.view(b).Window(b, colors, paneBlock(b, colors, o), hold.From, hold.To)
	return p
}

// view is how the lines of b are made with o.
func (o PaneOpts) view(b *buffer.Buffer) textline.View {
	unit := 0
	if o.IndentGuides {
		unit = guide.UnitWidth(b)
	}
	return textline.View{Unit: unit, Diags: o.diags, Point: o.point, Under: hang.Rows{Notes: o.marks, Bubble: o.bubble}}
}

// paneBlock is the block of the cursor in b, nil when there is none or when o
// asks for no indent guides.
func paneBlock(b *buffer.Buffer, colors [][]string, o PaneOpts) *guide.Block {
	if !o.IndentGuides {
		return nil
	}
	return guide.Around(b, colors, o.cursorAt)
}

// textPaneHead is BuildTextPane without the lines: the title, the viewport and
// the cursors and selections of the buffer of t.
func textPaneHead(t *Tab, w, h int, o PaneOpts) Pane {
	b := t.Buf
	// Cursors[0] is the main one; Selections is parallel to Cursors.
	cursors := []buffer.Pos{o.cursorAt}
	var selections []Range
	if s, e, ok := b.Selection(); ok {
		selections = append(selections, Range{Start: s, End: e})
	} else {
		selections = append(selections, Range{Start: cursors[0], End: cursors[0]})
	}
	for _, x := range o.extras {
		sp := x.cursor
		r := Range{Start: sp, End: sp}
		if s := x.sel; s[0] != s[1] {
			r = Range{Start: s[0], End: s[1]}
		}
		cursors = append(cursors, sp)
		selections = append(selections, r)
	}
	title := Title{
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
	}
	if o.title != nil {
		title = *o.title
	}
	return Pane{
		ID:    t.Path(),
		Kind:  KindText,
		Title: title,
		Viewport: style.Viewport{
			Top: b.ScrollRow, Rows: h, Cols: max(0, w-GutterWidth(b)),
			Left: b.ScrollCol, Total: len(b.Lines),
		},
		CurLine:    b.Cur.Row,
		Lines:      nil,
		Cursors:    cursors,
		Selections: selections,
		Image:      nil,
		Caption:    msg.Msg{Key: "", Args: nil},
		Diff:       nil,
		Preview:    nil,
		Dim:        false,
	}
}

// TitleOf is the title row of the pane showing t: the path of the file being
// edited relative to the root (just the name in single-file mode), and ● when
// it is unsaved. It is nil when no file is open.
func (a *State) TitleOf(t *Tab) *Title {
	if t == nil {
		return nil
	}
	name := t.Title()
	if !a.single && t.Path() != "" {
		name = a.Rel(t.Path())
	}
	title := Title{
		Text:     name,
		Dirty:    t.dirty(),
		Copy:     t.Path() != "",
		Copied:   a.copied.justCopied(t.Path()),
		ReadOnly: false,
		Peer:     "",
		Added:    0,
		Deleted:  0,
		Note:     msg.Msg{Key: "", Args: nil},
		NoteWarn: false,
	}
	return &title
}
