// Package gitdiff is the state of diff mode that needs nothing else of the
// editor: the two sides compared, the list of changed files read from git and
// the CHANGES tree over it, how HEAD stands against its remote, and the diff
// view of one file (its display rows, the change bar, and which lines take
// comments). core holds the glue that needs the rest of the editor (the tabs,
// the status line, the keys, the review of the pull request compared with) and
// names the types the UIs draw (core/api_gitdiff.go).
package gitdiff

// clamp returns v limited to [lo, hi].
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
