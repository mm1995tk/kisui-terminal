package core

import "github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"

// The pull request types the screen draws. They live in prhost, which ui/
// cannot import, so core names them for it.
type (
	PrInfo    = prhost.Info
	PrComment = prhost.Comment
	PrThread  = prhost.Thread
	PrSync    = prhost.Sync
)
