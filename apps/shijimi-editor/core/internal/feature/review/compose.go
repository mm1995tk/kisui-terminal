package review

import (
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/widget"
)

// Composer is the input for a comment, a reply or a review body, with a
// rendered preview under it.
type Composer struct {
	Title  msg.Msg
	Ta     *widget.TextArea
	orig   []string // lines a suggestion starts from (Ctrl+S); nil = none
	empty  bool     // an empty text may be sent
	submit func(body string) []Outcome
}

// Compose opens the comment editor on the text initial. orig is what Ctrl+S
// puts in a suggestion block (nil: none), and submit takes the text when the
// person is done.
func (s *State) Compose(title msg.Msg, initial string, orig []string, submit func(body string) []Outcome) []Outcome {
	return s.compose(title, initial, orig, false, submit)
}

func (s *State) compose(title msg.Msg, initial string, orig []string, empty bool, submit func(body string) []Outcome) []Outcome {
	composer := Composer{
		Title:  title,
		Ta:     widget.NewTextArea(initial),
		orig:   orig,
		empty:  empty,
		submit: submit,
	}
	s.Composer = &composer
	return []Outcome{Composing{}}
}

// Key handles a key press in the comment editor.
func (s *State) Key(in keys.Key) []Outcome {
	c := s.Composer
	switch in.String() {
	case "esc":
		s.Composer = nil
		return said(msg.T("rv.inputcancelled"))
	case "ctrl+enter", "alt+enter":
		// Alt+Enter is for the terminals that send Ctrl+Enter as a plain Enter.
		body := strings.TrimSpace(c.Ta.Value())
		if body == "" && !c.empty {
			return nil
		}
		s.Composer = nil
		return c.submit(body)
	case "enter", "shift+enter", "ctrl+j":
		c.Ta.InsertString("\n")
		return nil
	case "ctrl+s":
		if c.orig == nil {
			return said(msg.T("rv.suggestonline"))
		}
		block := "```suggestion\n" + strings.Join(c.orig, "\n") + "\n```\n"
		if c.Ta.Column() > 0 {
			block = "\n" + block // a fence must start a line
		}
		c.Ta.InsertString(block)
		return nil
	}
	c.Ta.Update(in)
	return nil
}

// Hint is the keys of the comment editor.
func (c *Composer) Hint() msg.Msg {
	if c.orig != nil {
		return msg.T("rv.hint.inputsugg")
	}
	return msg.T("rv.hint.input")
}

// Compose はコメントの編集（返信・コメント・レビューの本文）の入力欄。core.ComposerOverlay の Lines は、その本文を
// Markdown として描いたもの（プレビュー）になる。
type Compose struct {
	Text         string
	Cursor       buffer.Pos // 入力欄の中の行と桁（rune）
	PreviewLabel msg.Msg    // プレビューの見出し。置き場所が無いときは空
}

// Input is the text and the cursor of the comment editor as it is drawn, with
// the label of the preview when there is room for one.
func (c *Composer) Input(preview bool) Compose {
	label := msg.Msg{Key: "", Args: nil}
	if preview {
		label = msg.T("rv.preview")
	}
	return Compose{Text: c.Ta.Value(), Cursor: buffer.Pos{Row: c.Ta.Line(), Col: c.Ta.Column()}, PreviewLabel: label}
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
		return refused(msg.T("rv.outofdiff.near"))
	case !at.InDiff:
		return refused(msg.T("rv.outofdiff"))
	case pr.Host == prdata.Forgejo && !at.Lines.Single():
		return refused(msg.T("fj.norange"))
	}
	return s.Compose(msg.T("rv.commentlabel").Add(linesOf(at.Path, at.Lines)), "", at.Text, func(body string) []Outcome {
		s.add(at.Path, at.Lines, false, you(), body)
		return said(msg.T("rv.commentadded"))
	})
}

// CommentOnFile opens the comment editor for a comment on the whole of file p
// in the diff of pr.
func (s *State) CommentOnFile(p string, pr *prdata.Info, you func() string) []Outcome {
	if pr != nil && pr.Host == prdata.Forgejo {
		return refused(msg.T("fj.nofile"))
	}
	return s.Compose(msg.T("rv.filecommentlabel").Add(p), "", nil, func(body string) []Outcome {
		s.add(p, prline.None(prline.Head), true, you(), body)
		return said(msg.T("rv.filecommentadded"))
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
	s.Pending = append(s.Pending, &thread)
}

// linesOf names lines at of file p for the label of a comment: "a.go, line
// 3", and "a.go (Left), line 3" for lines of the base.
func linesOf(p string, at prline.Range) msg.Msg {
	side := at.Side()
	file := msg.S(p)
	if side == prline.Base {
		file = msg.Cat(p, " (", msg.T("rv.left"), ")")
	}
	first, last, _ := at.On(side)
	if at.Single() {
		return msg.T("rv.lineof", file, last)
	}
	return msg.T("rv.rangeof", file, first, last)
}
