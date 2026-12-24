package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"

// What is shown over the panes.
type (
	Overlay     = popup.Overlay
	OverlayKind = popup.OverlayKind
	// Item is a row of a list in an Overlay.
	Item = popup.Item
	// Field is the input of an Overlay (the palette).
	Field = popup.Field
	// ScreenPt is a screen cell.
	ScreenPt = popup.ScreenPt
)

// The kinds of Overlay.
const (
	OverlayCompletion = popup.OverlayCompletion
	OverlaySignature  = popup.OverlaySignature
	OverlayConfirm    = popup.OverlayConfirm
	OverlayPalette    = popup.OverlayPalette
	OverlayMenu       = popup.OverlayMenu
	OverlayReviewCard = popup.OverlayReviewCard
	OverlayTrust      = popup.OverlayTrust
	OverlayPoint      = popup.OverlayPoint
)
