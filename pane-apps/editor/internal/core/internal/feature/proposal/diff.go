package proposal

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// diffContext is how many unchanged lines surround each change.
const diffContext = 3

// Line is a line of a proposal's diff.
type Line struct {
	Kind byte // ' ', '+', '-' or '@'
	No   int  // the line (0-based) of the new text, or of the old one for '-'; -1 for '@'
	Text msg.Msg
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// UnifiedDiff renders the change from oldText to newText as hunks.
func UnifiedDiff(oldText, newText string) []Line {
	old, cur := splitLines(oldText), splitLines(newText)
	blocks := diff.Lines(old, cur)
	var out []Line
	for i := 0; i < len(blocks); {
		// group blocks whose context windows touch
		j := i
		for j+1 < len(blocks) && blocks[j+1].OldStart-blocks[j].OldEnd <= 2*diffContext {
			j++
		}
		first, last := blocks[i], blocks[j]
		oStart := max(0, first.OldStart-diffContext)
		oEnd := min(len(old), last.OldEnd+diffContext)
		nStart := first.NewStart - (first.OldStart - oStart)
		nEnd := last.NewEnd + (oEnd - last.OldEnd)
		out = append(out, Line{Kind: '@', No: -1, Text: msg.S(fmt.Sprintf("@@ -%d,%d +%d,%d @@", oStart+1, oEnd-oStart, nStart+1, nEnd-nStart))})
		o, n := oStart, nStart
		same := func(end int) {
			for ; o < end; o, n = o+1, n+1 {
				out = append(out, Line{Kind: ' ', No: n, Text: msg.S(old[o])})
			}
		}
		for _, b := range blocks[i : j+1] {
			same(b.OldStart)
			for ; o < b.OldEnd; o++ {
				out = append(out, Line{Kind: '-', No: o, Text: msg.S(old[o])})
			}
			for ; n < b.NewEnd; n++ {
				out = append(out, Line{Kind: '+', No: n, Text: msg.S(cur[n])})
			}
		}
		same(oEnd)
		i = j + 1
	}
	if len(out) == 0 {
		out = append(out, Line{Kind: ' ', No: 0, Text: msg.T(dict.Dict.ProposalNoChange)})
	}
	return out
}
