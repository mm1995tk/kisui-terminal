package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/helix"

// EditMode is the mode of the modal editing.
type EditMode = helix.Mode

// The modes.
const (
	ModeNormal = helix.Normal
	ModeInsert = helix.Insert
	ModeSelect = helix.Select
)
