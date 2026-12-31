// Package event is what the editor and its UI exchange: what the UI hands to the editor (Event),
// what the editor has the UI do and answer later (Effect), and what it has the UI do at once
// (Port). It holds no state and decides nothing, so that whatever does an operation of the
// editor can use it without the editor itself (package state).
package event
