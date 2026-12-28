package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"

// The shapes of what is on the screen (Core.Screen). A UI draws them and knows
// no feature.
type (
	Screen = view.Screen
	View   = view.View
	Text   = view.Text
	Tree   = view.Tree
	Split  = view.Split
	Bar    = view.Bar
	// The parts of the shapes.
	TextEdit  = view.Edit
	TextFound = view.Found
	TextImage = view.Image
	Scroll    = view.Scroll
	TreeNode  = view.Node
	Fold      = view.Fold
	Give      = view.Give
	Border    = view.Border
	Stripe    = view.Stripe
)

// ActionPrefix begins the Span.Link of a button; what follows is one of the
// Press constants.
const ActionPrefix = view.ActionPrefix

// SideNone is the DiffSide of a text that is not a diff.
const SideNone = view.SideNone

// NoBar is a Bar with nothing in it.
func NoBar() Bar { return view.NoBar() }

// How the right end of a Bar gives way.
const (
	GiveNone = view.GiveNone
	GiveCut  = view.GiveCut
	GiveHide = view.GiveHide
)

// Whether the children of a TreeNode show.
const (
	FoldNone   = view.FoldNone
	FoldOpen   = view.FoldOpen
	FoldClosed = view.FoldClosed
)

// The borders between the parts of a Split.
const (
	BorderSide    = view.BorderSide
	BorderTree    = view.BorderTree
	BorderPanes   = view.BorderPanes
	BorderPreview = view.BorderPreview
	BorderDiff    = view.BorderDiff
	BorderSearch  = view.BorderSearch
)

// What is shown over the screen (Core.Popups).
type (
	Popup     = view.Popup
	PopupName = view.PopupName
	Field     = view.Field
	List      = view.List
	ListItem  = view.Item
	Flow      = view.Flow
	Toggle    = view.Toggle
	Anchor    = view.Anchor
	// Where a Popup is: at a place in a text, or at a place on the screen.
	AtText  = view.AtText
	AtPlace = view.AtPlace
	Place   = view.Place
	// The parts of a Popup and what an item is about.
	KeyHint = view.Hint
	Section = view.Section
	About   = view.About
	Start   = view.Start
	Choice  = view.Choice
	Grave   = view.Grave
)

// The names of the popups.
const (
	PopupFind       = view.PopupFind
	PopupPoint      = view.PopupPoint
	PopupCompletion = view.PopupCompletion
	PopupHover      = view.PopupHover
	PopupSignature  = view.PopupSignature
	PopupCard       = view.PopupCard
	PopupComposer   = view.PopupComposer
	PopupMenu       = view.PopupMenu
	PopupPalette    = view.PopupPalette
	PopupSearch     = view.PopupSearch
	PopupContext    = view.PopupContext
	PopupProposal   = view.PopupProposal
	PopupKeys       = view.PopupKeys
	PopupTrust      = view.PopupTrust
	PopupCmdline    = view.PopupCmdline
	PopupConfirm    = view.PopupConfirm
)

// The places on the screen.
const (
	PlaceTop    = view.PlaceTop
	PlaceFull   = view.PlaceFull
	PlaceHead   = view.PlaceHead
	PlaceMiddle = view.PlaceMiddle
	PlaceBottom = view.PlaceBottom
	PlaceCorner = view.PlaceCorner
	PlaceFoot   = view.PlaceFoot
)

// Whether a ListItem that can be switched is on.
const (
	ToggleNone = view.ToggleNone
	ToggleOn   = view.ToggleOn
	ToggleOff  = view.ToggleOff
)
