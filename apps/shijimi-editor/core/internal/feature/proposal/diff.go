package proposal

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/diff"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
)

// diffContext is how many unchanged lines surround each change.
const diffContext = 3

// Line is a line of a proposal's diff.
type Line struct {
	Kind byte // ' ', '+', '-' or '@'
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
		out = append(out, Line{Kind: '@', Text: msg.S(fmt.Sprintf("@@ -%d,%d +%d,%d @@", oStart+1, oEnd-oStart, nStart+1, nEnd-nStart))})
		o := oStart
		for _, b := range blocks[i : j+1] {
			for ; o < b.OldStart; o++ {
				out = append(out, Line{Kind: ' ', Text: msg.S(old[o])})
			}
			for ; o < b.OldEnd; o++ {
				out = append(out, Line{Kind: '-', Text: msg.S(old[o])})
			}
			for n := b.NewStart; n < b.NewEnd; n++ {
				out = append(out, Line{Kind: '+', Text: msg.S(cur[n])})
			}
		}
		for ; o < oEnd; o++ {
			out = append(out, Line{Kind: ' ', Text: msg.S(old[o])})
		}
		i = j + 1
	}
	if len(out) == 0 {
		out = append(out, Line{Kind: ' ', Text: msg.T("idep.nochange")})
	}
	return out
}
