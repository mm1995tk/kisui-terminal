package review

import (
	"fmt"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Composer is the input for a comment, a reply or a review body, with a
// rendered preview under it.
type Composer struct {
	title  msg.Msg
	input  *widget.TextArea
	orig   []string // lines a suggestion starts from (Ctrl+S); nil = none
	empty  bool     // an empty text may be sent
	submit func(body string) []Outcome
}

// Title says what is being written.
func (c *Composer) Title() msg.Msg { return c.title }

// Input is what is written so far.
func (c *Composer) Input() *widget.TextArea { return c.input }

// Compose opens the comment editor on the text initial. orig is what Ctrl+S
// puts in a suggestion block (nil: none), and submit takes the text when the
// person is done.
func (s *State) Compose(title msg.Msg, initial string, orig []string, submit func(body string) []Outcome) []Outcome {
	return s.compose(title, initial, orig, false, submit)
}

func (s *State) compose(title msg.Msg, initial string, orig []string, empty bool, submit func(body string) []Outcome) []Outcome {
	composer := Composer{
		title:  title,
		input:  widget.NewTextArea(initial),
		orig:   orig,
		empty:  empty,
		submit: submit,
	}
	s.composer = &composer
	return []Outcome{Composing{}}
}

// Composer is the open comment editor, nil when there is none.
func (s *State) Composer() *Composer { return s.composer }

// Composing reports whether the comment editor is open.
func (s *State) Composing() bool { return s.composer != nil }

// Paste puts pasted text in the comment editor.
func (s *State) Paste(text string) { s.composer.input.InsertString(text) }

// Key handles a key press in the comment editor.
func (s *State) Key(in keys.Key) []Outcome {
	c := s.composer
	switch in.String() {
	case "esc":
		s.composer = nil
		return said(msg.T(dict.Dict.ReviewInputCancelled))
	case "ctrl+enter", "alt+enter":
		// Alt+Enter is for the terminals that send Ctrl+Enter as a plain Enter.
		body := strings.TrimSpace(c.input.Value())
		if body == "" && !c.empty {
			return nil
		}
		s.composer = nil
		return c.submit(body)
	case "enter", "shift+enter", "ctrl+j":
		c.input.InsertString("\n")
		return nil
	case "ctrl+s":
		if c.orig == nil {
			return said(msg.T(dict.Dict.ReviewSuggestOnLine))
		}
		block := "```suggestion\n" + strings.Join(c.orig, "\n") + "\n```\n"
		if c.input.Column() > 0 {
			block = "\n" + block // a fence must start a line
		}
		c.input.InsertString(block)
		return nil
	}
	c.input.Update(in)
	return nil
}

// Hint is the keys of the comment editor.
func (c *Composer) Hint() msg.Msg {
	if c.orig != nil {
		return msg.T(dict.Dict.ReviewHintInputSuggestion)
	}
	return msg.T(dict.Dict.ReviewHintInput)
}

// ComposerSize is the content width of the comment editor in an area areaW x
// areaH, whose input is input rows high, and the rows its preview has with its
// heading; 0 when there is no room for one.
func ComposerSize(areaW, areaH, input int) (cols, previewRows int) {
	w := min(96, areaW-2)
	if w < 24 {
		w = max(10, areaW)
	}
	return w - 4, min(max(0, areaH-(input+2)-1), 12) // the borders of the input, and the bottom one
}

// ---- writing a comment ----

// Spot is the lines the cursor is on, or the lines selected, for a comment.
type Spot struct {
	Path   string
	Lines  prline.Range
	InDiff bool     // they lie in the diff as the host shows it (gitdiff.View.InHunk)
	Text   []string // the lines a suggestion starts from; nil = none
}

// CommentOnLines opens the comment editor for a comment on at in the diff of
// pr, unless the host takes none there. you names the person who writes it.
func (s *State) CommentOnLines(at Spot, pr *prdata.Info, you func() string) []Outcome {
	switch {
	case !at.InDiff && pr.Host != "":
		// not GitHub: the limit is the editor's own
		return refused(msg.T(dict.Dict.ReviewOutOfDiffNear))
	case !at.InDiff:
		return refused(msg.T(dict.Dict.ReviewOutOfDiff))
	case pr.Host == prdata.Forgejo && !at.Lines.Single():
		return refused(msg.T(dict.Dict.ForgejoNoRange))
	}
	return s.Compose(msg.T(dict.Dict.ReviewCommentLabel).Add(linesOf(at.Path, at.Lines)), "", at.Text, func(body string) []Outcome {
		s.add(at.Path, at.Lines, false, you(), body)
		return said(msg.T(dict.Dict.ReviewCommentAdded))
	})
}

// CommentOnFile opens the comment editor for a comment on the whole of file p
// in the diff of pr.
func (s *State) CommentOnFile(p string, pr *prdata.Info, you func() string) []Outcome {
	if pr != nil && pr.Host == prdata.Forgejo {
		return refused(msg.T(dict.Dict.ForgejoNoFile))
	}
	return s.Compose(msg.T(dict.Dict.ReviewFileCommentLabel).Add(p), "", nil, func(body string) []Outcome {
		s.add(p, prline.None(prline.Head), true, you(), body)
		return said(msg.T(dict.Dict.ReviewFileCommentAdded))
	})
}

// add puts a comment written here with those to send with the review.
func (s *State) add(p string, at prline.Range, file bool, author, body string) {
	thread := prdata.Thread{
		Path:     p,
		Lines:    at,
		File:     file,
		Pending:  true,
		Comments: []prdata.Comment{{Author: author, Body: body, Created: time.Now()}},
		ID:       "",
		Resolved: false,
		Outdated: false,
	}
	s.pending = append(s.pending, &thread)
}

// linesOf names lines at of file p for the label of a comment: "a.go, line
// 3", and "a.go (Left), line 3" for lines of the base.
func linesOf(p string, at prline.Range) msg.Msg {
	side := at.Side()
	file := msg.S(p)
	if side == prline.Base {
		file = msg.Cat(p, " (", msg.T(dict.Dict.ReviewLeftSide), ")")
	}
	first, last, _ := at.On(side)
	if at.Single() {
		return msg.T2[fmt.Stringer](dict.Dict.ReviewLineOf, file, last)
	}
	return msg.T3[fmt.Stringer](dict.Dict.ReviewRangeOf, file, first, last)
}
