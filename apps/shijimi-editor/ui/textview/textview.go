// Package textview is the third UI of shj, beside the terminal's (ui/tui) and
// the commands (ui/cli): it draws nothing, and hands the lines of one file as
// data to a program that draws them and keeps the scroll itself. It is the
// prototype of how kisui-terminal will show the editor
// (docs/design/kisui-shj-protocol.md, "行を渡す口（試作）"): the file is only read.
//
// The two talk JSON, one message a line, on stdin and stdout:
//
//	<- {"event":"opened","total":…,"cols":…,"colors":{…}}   once, or {"event":"failed","error":…}
//	-> {"id":1,"from":0,"to":400}
//	<- {"id":1,"rev":0,"from":0,"lines":[{"t":[["syntax.keyword","func"],["", " main"]],"g":[4]}]}
//	<- {"event":"changed","rev":1}                          the lines sent before have other colors now
package textview

import (
	"bufio"
	"encoding/json"
	"io"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// maxLines is the most lines one answer holds; the asker asks again for the rest.
const maxLines = 2000

// maxRunes is where a line is cut: a file of one line of megabytes (a minified
// script) would stop the program that draws it.
const maxRunes = 4000

// Request asks for the lines [From, To).
type Request struct {
	ID   int `json:"id"`
	From int `json:"from"`
	To   int `json:"to"`
}

// Lines answers a Request. Rev is the Changed.Rev the colors are of.
type Lines struct {
	ID    int    `json:"id"`
	Rev   int    `json:"rev"`
	From  int    `json:"from"`
	Lines []Line `json:"lines"`
}

// Line is one line: its text in runs of [name of a color, text], and the
// columns with an indent guide. Cut says that the end of the line is left out.
type Line struct {
	Text   [][2]string `json:"t"`
	Guides []int       `json:"g,omitempty"`
	Cut    bool        `json:"cut,omitempty"`
}

// Opened is the first message.
type Opened struct {
	Event  string                `json:"event"`
	Total  int                   `json:"total"`
	Cols   int                   `json:"cols"`   // the cells of the widest line
	Colors map[core.Style]string `json:"colors"` // the colors of the theme, by the names the lines use
}

// Failed is the first message when the file cannot be shown.
type Failed struct {
	Event string `json:"event"`
	Error string `json:"error"`
}

// Changed says that the lines sent before Rev are old.
type Changed struct {
	Event string `json:"event"`
	Rev   int    `json:"rev"`
}

// Serve shows the file at path on in and out until in ends. errText is the text
// of an error for the person.
func Serve(path string, guides bool, in io.Reader, out io.Writer, errText func(error) string) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	v, err := core.OpenTextView(path, guides)
	if err != nil {
		return enc.Encode(Failed{Event: "failed", Error: errText(err)})
	}
	if err := enc.Encode(Opened{Event: "opened", Total: v.Total(), Cols: min(v.Widest(), 2*maxRunes), Colors: core.CurTheme().Palette()}); err != nil {
		return err
	}

	// One loop has v and out; the reading and the lexing run beside it.
	asks := make(chan Request)
	readErr := make(chan error, 1)
	go func() {
		defer close(asks)
		readErr <- read(in, asks)
	}()
	var colored chan core.HighlightMsg
	if lex := v.Lex(); lex != nil {
		colored = make(chan core.HighlightMsg, 1)
		go func() { colored <- lex() }()
	}
	rev := 0
	for {
		select {
		case rq, ok := <-asks:
			if !ok {
				return <-readErr
			}
			if err := enc.Encode(answer(v, rq, rev)); err != nil {
				return err
			}
		case m := <-colored:
			colored = nil
			v.Colored(m)
			rev++
			if err := enc.Encode(Changed{Event: "changed", Rev: rev}); err != nil {
				return err
			}
		}
	}
}

// read gives the requests of in to asks until in ends.
func read(in io.Reader, asks chan<- Request) error {
	dec := json.NewDecoder(bufio.NewReader(in))
	for {
		var rq Request
		if err := dec.Decode(&rq); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		asks <- rq
	}
}

// answer is the lines rq asks for, maxLines of them at most.
func answer(v *core.TextView, rq Request, rev int) Lines {
	from := max(0, rq.From)
	rows := v.Range(from, min(rq.To, from+maxLines))
	lines := make([]Line, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, lineOf(r))
	}
	return Lines{ID: rq.ID, Rev: rev, From: from, Lines: lines}
}

// lineOf is r as it is sent.
func lineOf(r core.PaneLine) Line {
	text := make([][2]string, 0, len(r.Spans))
	left := maxRunes
	cut := false
	for _, sp := range r.Spans {
		s := []rune(sp.Text)
		if len(s) > left {
			s, cut = s[:left], true
		}
		left -= len(s)
		if len(s) > 0 {
			text = append(text, [2]string{string(sp.Style), string(s)})
		}
		if cut {
			break
		}
	}
	return Line{Text: text, Guides: r.Guides, Cut: cut}
}
