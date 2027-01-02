package core

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

type (
	// Tab is one item in the editor area: a text or an image.
	Tab = desk.Tab
	// DiffView is the comparison of a tab's text with its base.
	DiffView = desk.DiffView
)

const (
	// HscrollWheel is how many columns one horizontal wheel notch scrolls.
	HscrollWheel = desk.HscrollWheel
	TabText      = desk.TabText
	TabImage     = desk.TabImage
	// MinSplitW is the narrowest editor area that is split.
	MinSplitW = desk.MinSplitW
)

// NewTab is a text tab holding b.
func NewTab(b *buffer.Buffer) *Tab { return desk.NewTab(b) }

// NewImageTab is a tab that shows the image v.
func NewImageTab(v *picture.View) *Tab { return desk.NewImageTab(v) }

// MaxScrollRow is the last first row of a view h rows high over n lines.
func MaxScrollRow(n, h int) int { return desk.MaxScrollRow(n, h) }
