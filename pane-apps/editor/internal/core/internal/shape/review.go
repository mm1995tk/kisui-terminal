package shape

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Mermaid is how a diagram of a Markdown text is drawn (markdown.Opts.Mermaid).
type Mermaid = func(code string, w int) *markdown.Media

// Card is the review card c: doc, its thread as Markdown cols cells wide, in at most
// maxH rows.
func Card(c *review.Card, doc markdown.Doc, at view.Anchor, cols, maxH int) view.Popup {
	top, rows := c.InView(len(doc.Lines), maxH)
	lines := doc.Lines[top : top+rows]
	for i := range lines {
		lines[i].No = top + i
	}
	text := ReadText(c.Thread().ID, PlainLines(lines), top, rows, cols, len(doc.Lines))
	text.Images = TextImages(imagesIn(doc.Images, top, top+rows))
	keys := HintsIn(c.Hint())
	return view.Popup{
		Name: view.PopupCard, At: at, Title: "", More: "", Fields: nil,
		Body: []view.View{text}, Hint: " " + HintLine(keys, KeyThenName, "  ") + " ", Keys: keys, From: NoHint, Sections: nil,
	}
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

// CardDoc lays the thread out as markdown at width w (content only): for
// each comment a header line, then its body, with a rule between comments.
func CardDoc(c *review.Card, w int, mermaid Mermaid) markdown.Doc {
	t := c.Thread()
	var lines []style.Line
	var images []markdown.PreviewImage
	for i, cm := range t.Comments {
		if i > 0 {
			lines = append(lines, markdown.Row(review.Rule(w)))
		}
		lines = append(lines, markdown.Row(markdown.Graphemes(review.Heading(t, i)).Prefix(w).Spans()...))
		body := markdown.Render(cm.Body, w, markdown.Opts{
			Mermaid:     mermaid,
			DetailsName: dict.Current().PreviewDetailsName(),
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
		})
		for _, im := range body.Images {
			im.Row += len(lines)
			images = append(images, im)
		}
		lines = append(lines, body.Lines...)
	}
	return markdown.Doc{Lines: lines, Images: images, Copy: nil, Details: nil}
}

// Composer is the comment editor c, cols cells wide, with a preview of the comment in
// rows while there are any.
func Composer(c *review.Composer, cols, rows int, mermaid Mermaid) view.Popup {
	var body []view.View
	if rows > 0 {
		lines, images := composerPreview(c.Input().Value(), cols, rows-1, mermaid) // its heading takes a row
		text := ReadText("", PlainLines(lines), 0, len(lines), cols, len(lines))
		text.Head = view.Caption(style.StyleEditorBg, view.Say(Say(msg.T(dict.Dict.ReviewPreview)), style.StyleLineNo))
		text.Images = TextImages(images)
		body = []view.View{text}
	}
	keys := HintsIn(c.Hint())
	return view.Popup{
		Name: view.PopupComposer, At: view.AtPlace{Place: view.PlaceBottom}, Title: Say(c.Title()), More: "",
		Fields: []view.Field{{
			Label:       "",
			Text:        c.Input().Value(),
			Cursor:      c.Input().Cursor(),
			Placeholder: Say(msg.T(dict.Dict.ReviewMarkdownOK)),
			Focused:     true,
			Rows:        c.Input().Rows(),
			Cols:        cols,
			Shown:       c.Input().Shown(),
		}},
		Body: body, Hint: " " + HintLine(keys, KeyThenName, "  ") + " ", Keys: keys, From: NoHint, Sections: nil,
	}
}

// composerPreview is the first rows lines of text rendered as markdown at
// width w, and the images on them; nothing when text is blank.
func composerPreview(text string, w, rows int, mermaid Mermaid) ([]style.Line, []markdown.PreviewImage) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	doc := markdown.Render(text, w, markdown.Opts{
		Mermaid:     mermaid,
		DetailsName: dict.Current().PreviewDetailsName(),
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
	})
	n := min(len(doc.Lines), rows)
	var lines []style.Line
	for i, l := range doc.Lines[:n] {
		l.No = i
		lines = append(lines, l)
	}
	var images []markdown.PreviewImage
	for _, im := range doc.Images {
		if im.Row < n {
			images = append(images, im)
		}
	}
	return lines, images
}
