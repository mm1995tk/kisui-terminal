package state

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// MermaidStartMsg fires when a mermaid diagram has been in a document for a
// moment: it is time to draw it.
type MermaidStartMsg markdown.Diagram

// MermaidDoneMsg is a drawn mermaid diagram, or Err.
type MermaidDoneMsg markdown.DiagramDone

// MdImageDoneMsg is an image of the Markdown preview, loaded from Path.
type MdImageDoneMsg markdown.ImageDone

// Preview is the Markdown preview (internal/core/internal/feature/markdown) in the editor:
// what it is told of the tabs, and what the editor does about what happened in it.
type Preview struct {
	kept    *markdown.State // what the previews share: the images and the diagrams
	command string          // the command that draws the diagrams, "" for none
	shown   scene.Previews  // how they are drawn
	desk    *desk.State
	pulls   *pullreq.State // the texts of the review have diagrams too
	keys    *editkeys.State
	popups  *lspui.State
	status  *statusline.State
	ui      DisplayPort
	copy    Copies
}

// Preview is the Markdown preview.
func (a *State) Preview() Preview {
	return Preview{
		kept: a.desk.Previews(), command: a.settings.cfg.Editor.MermaidCommand, shown: a.previews(), desk: &a.desk, pulls: &a.pulls, keys: &a.editKeys, popups: a.lang.Popups(),
		status: &a.status, ui: a.out.ui, copy: a.Copies(),
	}
}

// did does what the outcomes of the Markdown preview ask of the editor.
func (p Preview) did(outcomes []markdown.Outcome) []Effect {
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
			p.ui.ImageClosed(o.ID)
		case markdown.Copied:
			p.copy.Text(o.Text)
			p.status.Info(msg.T1(dict.Dict.PreviewSelCopied, utf8.RuneCountInString(o.Text)))
			p.ui.SelectionCopied()
		}
	}
	return effs
}

// Toggle cycles off → beside the buffer → full width → off.
func (p Preview) Toggle() []Effect {
	t := p.desk.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) {
		p.status.Fail(msg.Err(dict.Dict.PreviewNeedMd))
		return nil
	}
	p.desk.NextPreview(t)
	p.popups.CloseCompletion()
	p.popups.Hover().Close() // popups are anchored to the hidden buffer
	if t.Preview().Mode() == markdown.PreviewFull && p.keys.Mode() == editkeys.Insert {
		p.keys.BackToNormal() // keystrokes must not edit a buffer that is not visible
	}
	return nil
}

// Show shows the preview beside the buffer of the current file, as the
// first press of the preview key does. It is for the start with --preview: a
// file that is not Markdown stays as it is, with no message.
func (p Preview) Show() {
	t := p.desk.CurText()
	if t == nil || !markdown.IsMarkdown(t.Buf.Path) || t.Preview().Mode() != markdown.PreviewOff {
		return
	}
	p.Toggle()
}

// Sync starts loading the images of the visible preview and drawing the
// mermaid blocks on screen. The lists are cached per buffer version, so each
// call only does a few map lookups and a stat of each image.
func (p Preview) Sync() []Effect {
	var images []Effect
	if t := p.desk.CurText(); t != nil && t.Preview().Mode() != markdown.PreviewOff {
		images = p.did(p.kept.SyncImages(t.Buf.Path, t.Preview().Images(t.Buf)))
	}
	diagrams := p.did(p.kept.SyncDiagrams(p.command, p.diagrams()))
	return Batch(images, diagrams)
}

// diagrams returns the mermaid blocks on screen: in the current tab's
// preview, and in an open review comment or comment editor.
func (p Preview) diagrams() []string {
	var out []string
	if t := p.desk.CurText(); t != nil && t.Preview().Mode() != markdown.PreviewOff {
		out = t.Preview().Diagrams(t.Buf)
	}
	return append(append([]string(nil), out...), p.pulls.Diagrams()...)
}

// StartDiagram has a diagram drawn, unless it left the file meanwhile.
func (p Preview) StartDiagram(m MermaidStartMsg) []Effect {
	return p.did(p.kept.Due(markdown.Diagram(m), p.command, p.diagrams()))
}

// DiagramDone keeps a drawn diagram for the preview.
func (p Preview) DiagramDone(m MermaidDoneMsg) { p.kept.Drawn(markdown.DiagramDone(m)) }

// ImageDone keeps a loaded image for the preview, unless the file
// changed meanwhile.
func (p Preview) ImageDone(m MdImageDoneMsg) []Effect {
	return p.did(p.kept.Loaded(markdown.ImageDone(m)))
}

// Fit brings t's preview up to date for width w. The front end calls it
// before drawing (fit), so drawing it (scene.Previews.Pane) only reads it.
func (p Preview) Fit(t *desk.Tab, w int) { p.kept.Fit(p.shown.Of(t, w)) }

// BarClick scrolls t's Markdown preview, w text columns by h rows,
// to the rendered rows represented by bar cell i, leaving the editor cursor.
func (p Preview) BarClick(t *desk.Tab, w, h, i int) {
	if i < 0 || i >= h {
		return
	}
	pane := p.shown.Pane(t, w, h)
	rows := pane.Viewport.Rows
	if i >= rows {
		return
	}
	t.Preview().ScrollTo(min(gitdiff.BarTarget(i, rows, pane.Viewport.Total), pane.Viewport.Total-rows))
}

// SelStart starts a selection at the cell at of t's preview, w columns of
// text wide.
func (p Preview) SelStart(t *desk.Tab, w int, at markdown.TextPos) {
	p.kept.SelStart(p.shown.Of(t, w), at)
}

// SelMove moves the end of the selection being dragged to the cell at of
// t's preview, w columns of text wide. The release copies the text it covers.
func (p Preview) SelMove(t *desk.Tab, w int, at markdown.TextPos, release bool) []Effect {
	return p.did(p.kept.SelMove(p.shown.Of(t, w), at, release))
}

// Drag follows a drag that began on the text of t's preview, which has rows
// rows of it in view from row top on, to at. Past the top or the bottom of the
// view it scrolls the preview by a row.
func (p Preview) Drag(t *desk.Tab, w, top, rows int, at markdown.TextPos, release bool) []Effect {
	switch {
	case at.Row < top:
		at.Row = max(0, top-1)
		t.Preview().ScrollTo(at.Row)
	case at.Row >= top+rows:
		at.Row = top + rows
		t.Preview().ScrollTo(top + 1)
	}
	return p.SelMove(t, w, at, release)
}

// OverPreview is where the pointer is in the Markdown preview of the current text,
// which has Cols columns of text and Height rows: Row and Col count from its corner,
// and can be outside it.
type OverPreview struct{ Cols, Height, Row, Col int }

// Point is the pointer doing act while a selection of the Markdown preview is
// dragged (PreviewDragging), wherever the pointer goes. taken is false when the act is
// not part of the drag.
func (p Preview) Point(act PointerAct, at OverPreview) (effs []Effect, taken bool) {
	if act.Press {
		if act.Wheel == 0 { // scrolling keeps the selection
			p.kept.EndDrag() // the release was lost
		}
		return nil, false
	}
	t := p.desk.CurText()
	if t == nil || t.Preview().Mode() == markdown.PreviewOff || p.desk.DiffFileOf(t) != nil {
		p.kept.DropSel()
		return nil, true
	}
	top, rows := t.Preview().Top(), p.shown.Pane(t, at.Cols, at.Height).Viewport.Rows
	return p.Drag(t, at.Cols, top, rows, markdown.TextPos{Row: top + at.Row, Col: at.Col}, act.Release), true
}
