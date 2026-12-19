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
func (a *Core) OtherTab() *Tab { return a.Gd.shownTab(a.Panes.Other) }

// FocusedFirst reports whether the focused pane is the first (left) one.
func (ps *PaneSplit) FocusedFirst() bool { return ps.Pane == 0 }

// Completing reports whether the completion popup is open and still applies:
// it belongs to the tab shown and the cursor is on its word (completionApplies).
func (a *Core) Completing() bool { return a.completionApplies() }

// Open reports whether a hover popup is open.
func (hp *HoverPopup) Open() bool { return hp.Text != "" }

// SignatureTab is the tab whose signature help is to be shown, or nil when
// none is (a completion or a hover takes its place).
func (a *Core) SignatureTab() *Tab {
	if a.Sig.popup != nil && a.Comp == nil && a.Hover.Text == "" && a.sigVisible() {
		return a.Sig.popup.tab
	}
	return nil
}

// Overlay is the signature help as an Overlay.
func (sh *SigHelp) Overlay() screen.Overlay { return sh.popup.Overlay() }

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
func (il *IDELink) ProposalsOpen() bool { return il.props.Len() > 0 }

// CompletionOverlay is the completion popup as an Overlay, showing at most
// rows of its items.
func (a *Core) CompletionOverlay(rows int) screen.Overlay { return a.Comp.Overlay(rows) }
