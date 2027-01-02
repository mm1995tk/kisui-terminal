// Package scene says what is on the screen: it reads the open files, the exchanges with the
// outside and the features, and makes the shapes that the UIs draw with package shape.
//
// Each type here is one part of the screen and has only what that part is drawn from. It
// changes nothing: no operation of the editor is in reach of it, and what has to be brought
// up to date before a frame (the scrolls, the widths) is done by package state.
package scene
