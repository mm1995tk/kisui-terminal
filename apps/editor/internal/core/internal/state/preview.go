package state

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The Markdown preview (internal/core/internal/feature/markdown) in the editor: what it
// is told of the tabs, and what the editor does about what happened in it.

// MermaidStartMsg fires when a mermaid diagram has been in a document for a
// moment: it is time to draw it.
type MermaidStartMsg markdown.Diagram

// MermaidDoneMsg is a drawn mermaid diagram, or Err.
type MermaidDoneMsg markdown.DiagramDone

// MdImageDoneMsg is an image of the Markdown preview, loaded from Path.
type MdImageDoneMsg markdown.ImageDone

// previewed does what the outcomes of the Markdown preview ask of the editor.
func (a *State) previewed(outcomes []markdown.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case markdown.Wait:
			effs = append(effs, StartTimer{After: o.After, Fire: MermaidStartMsg(o.Diagram)})
		case markdown.Draw:
			effs = append(effs, async(func() Event { return MermaidDoneMsg(o.Run()) })...)
		case markdown.Load:
			effs = append(effs, async(func() Event { return MdImageDoneMsg(o.Run()) })...)
		case markdown.Closed:
			a.out.ui.ImageClosed(o.ID)
		case markdown.Copied:
			a.CopyText(o.Text)
			a.status.Info(msg.T1(dict.Dict.PreviewSelCopied, utf8.RuneCountInString(o.Text)))
			a.out.ui.SelectionCopied()
		}
	}
	return effs
}

// mdKit is what the previews are made with.
func (a *State) mdKit() markdown.Kit {
	return markdown.Kit{Command: a.cfg.Editor.MermaidCommand}
}

// mdShown is the preview of t, w columns of text wide.
func (a *State) mdShown(t *desk.Tab, w int) markdown.Shown {
	return markdown.Shown{Preview: t.Preview(), Buf: t.Buf, Width: w, Kit: a.mdKit()}
}

// TogglePreview cycles off → beside the buffer → full width → off.
func (a *State) TogglePreview() []Effect {
	t := a.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) {
		a.status.Fail(msg.Err(dict.Dict.PreviewNeedMd))
		return nil
	}
	t.Preview().Next()
	// the editor width changed: follow the cursor again from the left edge,
	// or a column scrolled to in the narrower view stays scrolled when it widens
	t.Buf.ScrollCol = 0
	a.desk.Follow()
	a.CloseCompletion()
	a.lspUI.Hover.Close() // popups are anchored to the hidden buffer
	if t.Preview().Mode == markdown.PreviewFull && a.editKeys.Mode() == editkeys.Insert {
		a.editKeys.BackToNormal() // keystrokes must not edit a buffer that is not visible
	}
	return nil
}

// ShowPreview shows the preview beside the buffer of the current file, as the
// first press of the preview key does. It is for the start with --preview: a
// file that is not Markdown stays as it is, with no message.
func (a *State) ShowPreview() {
	t := a.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) || t.Preview().Mode != markdown.PreviewOff {
		return
	}
	a.TogglePreview()
}

// SyncPreview starts loading the images of the visible preview and drawing the
// mermaid blocks on screen. The lists are cached per buffer version, so each
// call only does a few map lookups and a stat of each image.
func (a *State) SyncPreview() []Effect {
	var images []Effect
	if t := a.CurText(); t != nil && t.Preview().Mode != markdown.PreviewOff {
		images = a.previewed(a.previews.SyncImages(t.Buf.Path, t.Preview().Images(t.Buf)))
	}
	diagrams := a.previewed(a.previews.SyncDiagrams(a.cfg.Editor.MermaidCommand, a.wantedMermaid()))
	return Batch(images, diagrams)
}

// wantedMermaid returns the mermaid blocks on screen: in the current tab's
// preview, and in an open review comment or comment editor.
func (a *State) wantedMermaid() []string {
	var out []string
	if t := a.CurText(); t != nil && t.Preview().Mode != markdown.PreviewOff {
		out = t.Preview().Diagrams(t.Buf)
	}
	return append(append([]string(nil), out...), a.reviewMermaid()...)
}

// HandleMermaidStart has a diagram drawn, unless it left the file meanwhile.
func (a *State) HandleMermaidStart(m MermaidStartMsg) []Effect {
	return a.previewed(a.previews.Due(markdown.Diagram(m), a.cfg.Editor.MermaidCommand, a.wantedMermaid()))
}

// HandleMermaidDone keeps a drawn diagram for the preview.
func (a *State) HandleMermaidDone(m MermaidDoneMsg) { a.previews.Drawn(markdown.DiagramDone(m)) }

// HandleMDImageDone keeps a loaded image for the preview, unless the file
// changed meanwhile.
func (a *State) HandleMDImageDone(m MdImageDoneMsg) []Effect {
	return a.previewed(a.previews.Loaded(markdown.ImageDone(m)))
}

// MermaidLines makes the rows of one diagram (or its placeholder), w columns
// wide.
func (a *State) MermaidLines(code string, w int) *markdown.Media {
	return a.previews.DiagramLines(a.mdKit(), code, w)
}

// FitPreview brings t's preview up to date for width w. The front end calls it
// before drawing (fit), so BuildPreviewPane only reads it.
func (a *State) FitPreview(t *desk.Tab, w int) { a.previews.Fit(a.mdShown(t, w)) }

// BuildPreviewPane makes the Pane of the Markdown preview of t, w columns
// wide and h rows high: the part of the document in view (State.Window). It
// only keeps the place it is scrolled to in the tab. Viewport.Rows is the text
// height, shared by scrolling and the scroll bar.
func (a *State) BuildPreviewPane(t *desk.Tab, w, h int) Pane {
	info, rows := a.previews.Window(a.mdShown(t, w), h)
	return Pane{
		ID:   t.Path() + "#preview",
		Kind: KindPreview,
		Title: shape.Title{
			Text:     t.Title(),
			Dirty:    t.Dirty(),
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
			Top:   info.Top,
			Rows:  rows,
			Cols:  w,
			Total: info.Rows,
			Left:  0,
		},
		CurLine:    t.Buf.Cur.Row,
		Preview:    &info,
		Lines:      nil,
		Cursors:    nil,
		Selections: nil,
		Image:      nil,
		Caption:    msg.S(""),
		Diff:       nil,
		Dim:        false,
	}
}

// PreviewBarClick scrolls t's Markdown preview, w text columns by h rows,
// to the rendered rows represented by bar cell i, leaving the editor cursor.
func (a *State) PreviewBarClick(t *desk.Tab, w, h, i int) {
	if i < 0 || i >= h {
		return
	}
	p := a.BuildPreviewPane(t, w, h)
	rows := p.Viewport.Rows
	if i >= rows {
		return
	}
	t.Preview().ScrollTo(min(gitdiff.BarTarget(i, rows, p.Viewport.Total), p.Viewport.Total-rows))
}

// FullPreview reports whether t is showing the Markdown preview alone. In
// diff mode the diff takes the whole area instead, so the buffer stays
// visible and editable.
func (a *State) FullPreview(t *desk.Tab) bool {
	return t.IsText() && t.Preview().Mode == markdown.PreviewFull && a.desk.DiffFileOf(t) == nil
}

// PreviewDragging reports whether the pointer is selecting text in the
// preview.
func (a *State) PreviewDragging() bool { return a.previews.Sel.Dragging }

// PreviewSelStart starts a selection at cell p of t's preview, w columns of
// text wide.
func (a *State) PreviewSelStart(t *desk.Tab, w int, p markdown.TextPos) {
	a.previews.SelStart(a.mdShown(t, w), p)
}

// PreviewSelMove moves the end of the selection being dragged to cell p of
// t's preview, w columns of text wide. The release copies the text it covers.
func (a *State) PreviewSelMove(t *desk.Tab, w int, p markdown.TextPos, release bool) []Effect {
	return a.previewed(a.previews.SelMove(a.mdShown(t, w), p, release))
}

// DragPreview follows a drag that began on the text of t's preview, which has rows
// rows of it in view from row top on, to p. Past the top or the bottom of the
// view it scrolls the preview by a row.
func (a *State) DragPreview(t *desk.Tab, w, top, rows int, p markdown.TextPos, release bool) []Effect {
	switch {
	case p.Row < top:
		p.Row = max(0, top-1)
		a.ScrollPreview(t, p.Row)
	case p.Row >= top+rows:
		p.Row = top + rows
		a.ScrollPreview(t, top+1)
	}
	return a.PreviewSelMove(t, w, p, release)
}

// PreviewSelCols returns the columns [s0, s1) of row of t's preview, w
// columns wide, that are drawn selected; s0 == s1 when none are.
func (a *State) PreviewSelCols(t *desk.Tab, w int, row int, l style.Line) (int, int) {
	return a.previews.SelCols(a.mdShown(t, w), row, l)
}

// WheelPreview scrolls the Markdown preview of the current tab by wheel rows
// of the rendered document, and leaves the cursor where it is.
func (a *State) WheelPreview(wheel int) {
	if t := a.Cur(); t != nil && t.Kind() == desk.TabText && t.Preview().Mode != markdown.PreviewOff {
		t.Preview().Scroll(wheel)
	}
}
