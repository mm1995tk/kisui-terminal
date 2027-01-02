// Package review is the review of a pull request inside diff mode: its
// threads and where their marks are, the card a thread is shown in, the editor
// a comment is written in, the comments not sent yet and the sending of them,
// the files marked as viewed, and how HEAD stands against the pull request's
// head commit.
//
// The host numbers comment lines in the head commit and in the base. Instead
// of mapping them onto edited files, a file takes comments only while its right
// side equals the head commit: the numbers then agree. core knows whether it
// does, and which lines the cursor is on, and hands both over.
//
// What a person does and what a host answers change State, which gives back
// what is left to do as Outcomes; package pullreq
// (internal/core/internal/flow/pullreq) and state do them.
package review
