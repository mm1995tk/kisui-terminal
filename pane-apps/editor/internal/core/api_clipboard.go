package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/clipboard"

// WriteSystemClipboard copies s to the clipboard of the operating system, and
// reports whether there is a helper tool for it.
func WriteSystemClipboard(s string) bool { return clipboard.Write(s) }

// ReadSystemClipboard is the text on the clipboard of this machine. ok is false when no
// helper tool is installed or it fails.
func ReadSystemClipboard() (text string, ok bool) { return clipboard.Read() }
