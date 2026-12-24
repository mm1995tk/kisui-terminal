package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/port/clipboard"

// WriteSystemClipboard copies s to the clipboard of the operating system, and
// reports whether there is a helper tool for it.
func WriteSystemClipboard(s string) bool { return clipboard.Write(s) }
