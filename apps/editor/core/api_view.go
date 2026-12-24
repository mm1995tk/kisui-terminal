package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"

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
	TextImage = view.Image
	Scroll    = view.Scroll
	TreeNode  = view.Node
	Fold      = view.Fold
	Give      = view.Give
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
)
