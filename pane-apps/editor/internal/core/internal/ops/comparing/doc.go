// Package comparing is comparing the files with HEAD or a pull request, and reviewing the pull
// request (internal/core/internal/feature/gitdiff, internal/core/internal/flow/pullreq): the
// operations on diff mode (Diffs) and on the review (Reviews), and what follows from both in
// the files, the focus, the palette and the status line (Followup).
//
// Diff mode has the whole editor show the changes between two sides. The left (before) is HEAD
// or the base of a pull request, the right (after) is the working tree or HEAD; the pairs are
// in gitdiff.SideCycle, and Space g x (x in CHANGES) goes round them. Space g h opens HEAD <-
// working tree, Space g p the pull request's base <- working tree. A header line names the two
// sides, the sidebar gains a CHANGES tree below the file tree, a changed file opens as a
// full-file diff whose right side is the live (editable) buffer, or the file as HEAD has it
// (read-only) when the right side is HEAD, and a help line lists the keys. The keys of a review
// sit under Space v, since the right side of the diff is an editor.
package comparing
