package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"

// The comparison of two texts, as the state the UIs read has it.
type (
	DiffFile = diff.File
	DiffSpan = diff.Span
)
