package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/widget"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// frameq.go is what the drawing of a frame (ui/tui's renderFrame) asks
// of Core: which region has the keys, what is open, the screens Core builds.

// FocusIn reports whether region f has the keys: it is the focused one and no
// floating window (palette, project search) is over it.
func (a *Core) FocusIn(f Focus) bool { return a.Focus == f && !a.overlayOpen() }

// OtherTab is the file of the pane that is not focused while the editor is
// split (nil = empty or not split).
func (a *Core) OtherTab() *Tab { return a.shownTab(a.Panes.Other) }

// FocusedFirst reports whether the focused pane is the first (left) one.
func (a *Core) FocusedFirst() bool { return a.Panes.Pane == 0 }

// DiffMode reports whether the diff mode is on.
func (a *Core) DiffMode() bool { return a.Gd.On }

// Completing reports whether the completion popup is open and still applies:
// it belongs to the tab shown and the cursor is on its word (completionApplies).
func (a *Core) Completing() bool { return a.completionApplies() }

// Hovering reports whether a hover popup is open.
func (a *Core) Hovering() bool { return a.Hover.Text != "" }

// SignatureTab is the tab whose signature help is to be shown, or nil when
// none is (a completion or a hover takes its place).
func (a *Core) SignatureTab() *Tab {
	if a.sig.popup != nil && a.Comp == nil && a.Hover.Text == "" && a.sigVisible() {
		return a.sig.popup.tab
	}
	return nil
}

// SignatureOverlay is the signature help as an Overlay.
func (a *Core) SignatureOverlay() screen.Overlay { return a.sig.popup.Overlay() }

// CardOpen reports whether a review thread is shown (it gives way to the
// comment editor).
func (a *Core) CardOpen() bool { return a.Card != nil && a.Composer == nil }

// Composing reports whether the review comment editor is open.
func (a *Core) Composing() bool { return a.Composer != nil }

// PaletteOpen reports whether the command palette is open.
func (a *Core) PaletteOpen() bool { return a.Pal.Open }

// PaletteOverlay is the command palette as an Overlay.
func (a *Core) PaletteOverlay() screen.Overlay { return a.Pal.Overlay() }

// PaletteField is the palette's input line, which the drawing places the
// cursor in.
func (a *Core) PaletteField() *widget.InputField { return &a.Pal.Input }

// SearchOpen reports whether the project search is open.
func (a *Core) SearchOpen() bool { return a.Search.Open }

// ContextOpen reports whether the context preview is open.
func (a *Core) ContextOpen() bool { return a.Ctx != nil }

// ProposalsOpen reports whether an agent's changes are waiting for a decision.
func (a *Core) ProposalsOpen() bool { return a.ide.props.Len() > 0 }

// CommandLineOpen reports whether the ":" / "/" line replaces the status line.
func (a *Core) CommandLineOpen() bool { return a.Cmd.Open }

// CompletionOverlay is the completion popup as an Overlay, showing at most
// rows of its items.
func (a *Core) CompletionOverlay(rows int) screen.Overlay { return a.Comp.Overlay(rows) }
