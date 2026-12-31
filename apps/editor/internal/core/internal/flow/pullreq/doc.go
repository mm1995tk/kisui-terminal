// Package pullreq is comparing with a pull request and reviewing it, as one piece of work
// with the outside: which branch is checked out, the pull requests looked up at the host,
// the switch to the branch of one, its review and what is sent of it. What diff mode and
// the review themselves are is in the features gitdiff and review; diff mode is part of
// what is open (package desk), and changes only by its own operations.
//
// Nothing here runs off the main loop, opens a file, moves the focus, asks a question or
// writes the status line: the methods give back what is left to do as Outcomes, which
// state does (comparing.pullDid in internal/core/internal/state/pullreq.go).
package pullreq
