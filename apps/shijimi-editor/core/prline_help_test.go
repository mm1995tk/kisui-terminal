package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prline"
)

// inHunk is dv.InHunk for line row (0-based) of the head commit.
func inHunk(dv *DiffView, row int) bool { return dv.InHunk(prline.Line(prline.Head, row+1)) }
