package core

import "github.com/mm1995tk/shijimi-editor/core/internal/base/diff"

// The comparison of two texts, as the state the UIs read has it.
type (
	DiffFile = diff.File
	DiffSpan = diff.Span
)
