package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// fitReview keeps the scroll of the open review card inside its rows in the room
// r (the keys scroll it without an upper bound), and gives the text of the
// comment editor its width.
func (a *State) fitReview(r PaneRoom) {
	if cols, maxH, ok := review.Size(r.Width, r.Rows); ok && a.CardOpen() {
		c := a.review.Card()
		c.Fit(len(a.cardDoc(c, cols).Lines), maxH)
	}
	if a.Composing() {
		ta := a.review.Composer().Ta
		cols, _ := a.composerSize(r, ta)
		ta.SetWidth(cols)
	}
}

// cardPopup is the open review card: the thread as Markdown. It hangs from the
// mark that opened it, or from the cursor when that is on the line of the thread,
// on its side of the diff.
func (a *State) cardPopup(r PaneRoom) (p view.Popup, ok bool) {
	if !a.CardOpen() {
		return p, false
	}
	cols, maxH, ok := review.Size(r.Width, r.Rows)
	if !ok {
		return p, false
	}
	c := a.review.Card()
	doc := a.cardDoc(c, cols)
	top, rows := c.InView(len(doc.Lines), maxH)
	lines := doc.Lines[top : top+rows]
	for i := range lines {
		lines[i].No = top + i
	}
	text := shape.ReadText(c.Thread.ID, shape.PlainLines(lines), top, rows, cols, len(doc.Lines))
	text.Images = shape.TextImages(imagesIn(doc.Images, top, top+rows))
	keys := shape.HintsIn(c.Hint())
	return view.Popup{
		Name: view.PopupCard, At: a.cardAt(c), Title: "", More: "", Fields: nil,
		Body: []view.View{text}, Hint: " " + shape.HintLine(keys, shape.KeyThenName, "  ") + " ", Keys: keys, From: shape.NoHint, Sections: nil,
	}, true
}

// cardAt is where the review card c hangs.
func (a *State) cardAt(c *review.Card) view.Anchor {
	if t := a.CurText(); t != nil && t.Path() != "" && a.RepoPath(t.Path()) == c.Path {
		if at, ok := a.markAt(t, c.Thread); ok && c.OnMark() {
			return at
		}
		if a.CursorOnThread(t, c.Thread) {
			return a.CursorAt(t)
		}
	}
	return view.AtPlace{Place: view.PlaceHead}
}

// imagesIn is the images that have a row among the rows [from, to).
func imagesIn(images []markdown.PreviewImage, from, to int) []markdown.PreviewImage {
	var out []markdown.PreviewImage
	for _, im := range images {
		if im.Row < to && im.Row+im.Rows > from {
			out = append(out, im)
		}
	}
	return out
}

// composerSize is review.ComposerSize for the input ta in the room r, without
// what the frame takes in this UI.
func (a *State) composerSize(r PaneRoom, ta *widget.TextArea) (cols, previewRows int) {
	return review.ComposerSize(r.Width-a.regions.Sizes().PopupPadCols, r.Rows-a.regions.Sizes().PopupPad, ta.Rows())
}

// composerPopup is the comment editor, with a preview of the comment while there
// is room for one.
func (a *State) composerPopup(r PaneRoom) (p view.Popup, ok bool) {
	if !a.Composing() {
		return p, false
	}
	c := a.review.Composer()
	cols, rows := a.composerSize(r, c.Ta)
	var body []view.View
	if rows > 0 {
		lines, images := a.composerPreview(c.Ta.Value(), cols, rows-1) // its heading takes a row
		text := shape.ReadText("", shape.PlainLines(lines), 0, len(lines), cols, len(lines))
		text.Head = view.Caption(style.StyleEditorBg, view.Say(shape.Say(msg.T(dict.Dict.ReviewPreview)), style.StyleLineNo))
		text.Images = shape.TextImages(images)
		body = []view.View{text}
	}
	keys := shape.HintsIn(c.Hint())
	return view.Popup{
		Name: view.PopupComposer, At: view.AtPlace{Place: view.PlaceBottom}, Title: shape.Say(c.Title), More: "",
		Fields: []view.Field{{
			Label:       "",
			Text:        c.Ta.Value(),
			Cursor:      c.Ta.Cursor(),
			Placeholder: shape.Say(msg.T(dict.Dict.ReviewMarkdownOK)),
			Focused:     true,
			Rows:        c.Ta.Rows(),
			Cols:        cols,
			Shown:       c.Ta.Shown(),
		}},
		Body: body, Hint: " " + shape.HintLine(keys, shape.KeyThenName, "  ") + " ", Keys: keys, From: shape.NoHint, Sections: nil,
	}, true
}
