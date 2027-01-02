// Package stage moves the person about in the editor: which region of the screen has the keys
// and is shown (Stage), and which file is shown there with the cursor where (Files). What
// opens a file from somewhere, such as a definition, a match or a thread, goes through it, so
// that all of them do the same. What writes a file goes through Disk.
// Edits edits files that it opens for that, and DiffSides moves the cursor between the two sides
// of a diff.
//
// It ties together the parts that must follow a file being opened and closed. It holds no
// state of its own, asks the person nothing and starts nothing in the background: that is for
// package state, which hands it the parts.
package stage
