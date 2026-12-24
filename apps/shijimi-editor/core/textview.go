package core

import (
	"os"
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/guide"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/theme"
)

// TextView is one file shown to read, for a UI that keeps the scroll itself: the
// UI asks for any range of lines, not for the lines in view. It is the
// prototype of the text part of the GUI's screen, and no Core holds it.
type TextView struct {
	buf    *buffer.Buffer
	hl     *syntax.Highlighter
	guides bool
}

// OpenTextView reads the file at path. guides says whether its lines have
// indent guides. The files that OpenFile refuses as text are refused here too.
func OpenTextView(path string, guides bool) (*TextView, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, msg.Err("app.notregular", abs)
	}
	if st.Size() > maxOpenSize {
		return nil, msg.Err("app.toolarge", abs)
	}
	b, err := buffer.Open(abs)
	if err != nil {
		return nil, err
	}
	v := TextView{buf: b, hl: syntax.NewHighlighter(abs), guides: guides}
	return &v, nil
}

// UseTheme makes the theme named name (the default one when there is none) the
// theme the colors are of.
func UseTheme(name string) { ActivateTheme(theme.OrDefault(name)) }

// Total is the number of lines.
func (v *TextView) Total() int { return len(v.buf.Lines) }

// Widest is the cells of the widest line.
func (v *TextView) Widest() int {
	w := 0
	for _, ln := range v.buf.Lines {
		w = max(w, buffer.VisualCol(ln, len(ln)))
	}
	return w
}

// Lex is the lexing of the whole file, to run off the loop that calls Range;
// give what it returns to Colored. It is nil when the file has no colors.
func (v *TextView) Lex() func() HighlightMsg {
	run := v.hl.Lex(v.buf)
	if run == nil {
		return nil
	}
	return func() HighlightMsg { return HighlightMsg(run()) }
}

// Colored takes the colors of a Lex: the lines of Range have them from now on.
func (v *TextView) Colored(m HighlightMsg) { v.hl.Apply(syntax.Lexed(m)) }

// Range is the lines [from, to), as many of them as the file has.
func (v *TextView) Range(from, to int) []PaneLine {
	from = Clamp(from, 0, v.Total())
	to = Clamp(to, from, v.Total())
	unit := 0
	if v.guides {
		unit = guide.UnitWidth(v.buf)
	}
	view := textline.View{Unit: unit, Diags: nil, Point: nil, Under: hang.Rows{Notes: nil, Bubble: hang.Bubble{After: 0, Rows: 0}}}
	colors := v.hl.Colors(v.buf)
	out := make([]PaneLine, 0, to-from)
	for row := from; row < to; row++ {
		out = append(out, view.Line(v.buf, colors, row))
	}
	return out
}
