// Package prline names lines of a pull request's diff. A diff shows two
// versions of a file, the base and the head commit, and each numbers its
// lines on its own: line 7 of one is not line 7 of the other. So a line
// number is never kept or handed on alone here. A Range holds the side
// together with the lines, and gives the numbers back only to a caller that
// says which side it is asking about (On), or compares as a whole (==).
package prline

// Side is one of the two versions of a file that a pull request compares.
type Side int

const (
	// Head is the file in the pull request's head commit: the right side of
	// the diff (GitHub's RIGHT, the new side).
	Head Side = iota + 1
	// Base is the file in the base of the pull request: the left side of
	// the diff (GitHub's LEFT, the old side).
	Base
)

// Range is a line of one side of a diff, or a run of them (line numbers are
// 1-based). The zero Range is no line of no side; None is a side with no
// line (a comment on a whole file, or on a line that is gone since).
// Ranges compare with ==.
type Range struct {
	side        Side
	first, last int
}

// Line is line number line of side.
func Line(side Side, line int) Range { return Lines(side, line, line) }

// Lines is lines first to last of side. Without a first line before last it
// is the one line last, and without a last line it is None.
func Lines(side Side, first, last int) Range {
	if side != Head && side != Base {
		return Range{side: 0, first: 0, last: 0}
	}
	if last <= 0 {
		return Range{side: side, first: 0, last: 0}
	}
	if first <= 0 || first > last {
		first = last
	}
	return Range{side: side, first: first, last: last}
}

// None is side with no line of it.
func None(side Side) Range { return Lines(side, 0, 0) }

// HasLine reports whether r is on a line.
func (r Range) HasLine() bool { return r.last > 0 }

// Side is the side r is on (0 for the zero Range).
func (r Range) Side() Side { return r.side }

// Single reports whether r is one line (not a run of lines, and not None).
func (r Range) Single() bool { return r.last > 0 && r.first == r.last }

// On gives the first and last line numbers of r when r is on lines of side.
// It is the only way to the numbers: the caller says which side's numbers it
// is about to use, and gets none (ok is false) for a Range of the other side.
func (r Range) On(side Side) (first, last int, ok bool) {
	if r.last <= 0 || r.side != side {
		return 0, 0, false
	}
	return r.first, r.last, true
}

// End is the last line of r as a Range of one line: where the mark of a
// review thread on r is shown.
func (r Range) End() Range { return Range{side: r.side, first: r.last, last: r.last} }
