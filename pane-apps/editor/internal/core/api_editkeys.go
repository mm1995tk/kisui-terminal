package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"

// EditMode is the mode of the modal editing.
type EditMode = editkeys.Mode

// The modes.
const (
	ModeNormal = editkeys.Normal
	ModeInsert = editkeys.Insert
	ModeSelect = editkeys.Select
)
