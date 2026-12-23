package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
)

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor

// HoverCopiedFade puts the copy icon of a copy back when it is still the one
// shown.
type HoverCopiedFade struct{ copied lspui.Copied }

func (HoverCopiedFade) isEvent() {}

// CopyHoverSection copies section i of the hover popup (the copy icon of a
// heading copies its section). Its icon shows the copy for a moment.
func (a *Core) CopyHoverSection(i int) []Effect { return a.lspDid(a.LspUI.Hover.Copy(i)) }

// CopyHover copies the current section of the popup (y).
func (a *Core) CopyHover() []Effect { return a.CopyHoverSection(a.LspUI.Hover.Focus()) }

// OpenHoverLink opens a link of the popup that was clicked.
func (a *Core) OpenHoverLink(url string) { a.openURL(url) }
