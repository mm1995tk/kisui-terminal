// Package gitdiff is diff mode: the two sides compared, the lookups that find
// the pull request to compare with, the list of changed files read from git and
// the CHANGES tree over it, how HEAD stands against its remote, and the diff
// view of one file (its display rows, the change bar, and which lines take
// comments).
//
// What a person does and what git or a host answers change State, which gives
// back what is left to do as Outcomes; package pullreq and state do them. It keeps
// what needs the tabs (the left side and the HEAD view are tabs of their own),
// the questions to the person, and the review of the pull request compared with
// (feature/review). The types the UIs draw are named in internal/core/api_gitdiff.go.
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
