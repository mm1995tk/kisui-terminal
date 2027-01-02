// Package hunks reads the unified diff of one file by the headers of its
// hunks: where a line of one side is on the other. It takes the text of a
// diff, and runs nothing.
package hunks

import (
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
)

// Found is what became of lines of a file from one commit to another.
type Found int

const (
	Unknown Found = iota // git cannot tell
	Same                 // the lines are there, not changed
	Gone                 // a line was changed or removed, or lines came between them
)

// Follow finds the lines line to line+extra (1-based) of the old side of text
// on its new side: where the first of them is there, when none of them
// changed. text is the diff of one file, without lines of context and without
// lines between its hunks: every line of a hunk is taken as changed.
func Follow(text string, line, extra int) (int, Found) {
	first, last := line, line+extra
	moved := 0  // how far the hunks above the lines move them
	in := false // past the first hunk header: before it are the headers of the file
	for l := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(l, "@@") {
			switch {
			case in:
			case strings.HasPrefix(l, "new file mode"):
				// the file was not there: the lines are not of this file
				return 0, Unknown
			case strings.HasPrefix(l, "deleted file mode"):
				return 0, Gone
			case strings.HasPrefix(l, "Binary files "):
				// git does not compare the file as text (the attribute
				// -diff, or a NUL in it): no hunks tell what changed
				return 0, Unknown
			}
			continue
		}
		oldNo, oldCount, newCount, ok := hunkRange(l)
		if !ok {
			return 0, Unknown
		}
		in = true
		switch {
		case oldCount == 0 && oldNo < first, oldCount > 0 && oldNo+oldCount-1 < first:
			// above the lines (a hunk that only adds, adds after oldNo)
			moved += newCount - oldCount
		case oldCount == 0 && oldNo >= last, oldNo > last:
			// below the lines, and so is every hunk after it
			return first + moved, Same
		default:
			return 0, Gone
		}
	}
	return first + moved, Same
}

// hunkRange reads a hunk header, "@@ -old[,count] +new[,count] @@": the
// first line and the number of lines of the old side, and the number of
// lines of the new side. A count left out is 1.
func hunkRange(header string) (oldNo, oldCount, newCount int, ok bool) {
	fields := strings.Fields(header)
	if len(fields) < 3 || !strings.HasPrefix(fields[1], "-") || !strings.HasPrefix(fields[2], "+") {
		return 0, 0, 0, false
	}
	side := func(f string) (no, count int, ok bool) {
		n, c, counted := strings.Cut(f[1:], ",")
		no, err := strconv.Atoi(n)
		count = 1
		if counted && err == nil {
			count, err = strconv.Atoi(c)
		}
		return no, count, err == nil
	}
	oldNo, oldCount, ok1 := side(fields[1])
	_, newCount, ok2 := side(fields[2])
	return oldNo, oldCount, newCount, ok1 && ok2
}

// Line is a line of a diff, named by its number on both sides, as GitLab
// names it.
type Line struct {
	// New and Old are the numbers of the line on the new and the old side.
	// An added line has no old number and a removed line no new one: there
	// it is where that side stands at the line, which the line code of
	// GitLab has.
	New, Old       int
	Added, Removed bool
}

// LineOf finds line (1-based) of side in the unified diff of one file. A
// line outside the hunks is unchanged: its number on the other side follows
// from the hunks before it. The numbers of a hunk start as its header says, as
// GitLab counts them (a new file starts at old line 0).
func LineOf(text string, side prline.Side, line int) Line {
	base := side == prline.Base
	oldNo, newNo := 1, 1 // the next line of each side
	in := false          // past the first hunk header: before it are the headers of the file
	for l := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(l, "@@") {
			o, n, ok := hunkStart(l)
			if !ok {
				continue
			}
			if (base && line < o) || (!base && line < n) {
				break // between the hunks
			}
			oldNo, newNo, in = o, n, true
			continue
		}
		if !in || l == "" {
			continue
		}
		switch l[0] {
		case '+':
			if !base && newNo == line {
				return Line{
					New:     line,
					Old:     oldNo,
					Added:   true,
					Removed: false,
				}
			}
			newNo++
		case '-':
			if base && oldNo == line {
				return Line{
					New:     newNo,
					Old:     line,
					Removed: true,
					Added:   false,
				}
			}
			oldNo++
		case '\\': // "\ No newline at end of file"
		default:
			if (base && oldNo == line) || (!base && newNo == line) {
				return Line{
					New:     newNo,
					Old:     oldNo,
					Added:   false,
					Removed: false,
				}
			}
			oldNo++
			newNo++
		}
	}
	if base {
		return Line{
			New:     newNo + line - oldNo,
			Old:     line,
			Added:   false,
			Removed: false,
		}
	}
	return Line{
		New:     line,
		Old:     oldNo + line - newNo,
		Added:   false,
		Removed: false,
	}
}

// hunkStart reads the first line of each side from a hunk header,
// "@@ -old[,count] +new[,count] @@".
func hunkStart(header string) (oldNo, newNo int, ok bool) {
	fields := strings.Fields(header)
	if len(fields) < 3 || !strings.HasPrefix(fields[1], "-") || !strings.HasPrefix(fields[2], "+") {
		return 0, 0, false
	}
	o, _, _ := strings.Cut(fields[1][1:], ",")
	n, _, _ := strings.Cut(fields[2][1:], ",")
	oldNo, err1 := strconv.Atoi(o)
	newNo, err2 := strconv.Atoi(n)
	return oldNo, newNo, err1 == nil && err2 == nil
}
