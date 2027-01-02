package core

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

const (
	KindDiff      = shape.KindDiff
	KindImage     = shape.KindImage
	KindPreview   = shape.KindPreview
	GlyphCopy     = shape.GlyphCopy
	GlyphCopied   = shape.GlyphCopied
	PressCopyPath = shape.PressCopyPath
	PressSplit    = shape.PressSplit
	// TreeFiles is the file tree, as one of the lists of the sidebar.
	TreeFiles = shape.TreeFiles
)

// TextImages are the images of a Markdown document as the images on its text.
func TextImages(images []markdown.PreviewImage) []view.Image { return shape.TextImages(images) }

// ImagePane is the pane of the image v, w columns wide and h rows high (shape.ImagePane).
func ImagePane(v *picture.View, w, h int) shape.Pane { return shape.ImagePane(v, w, h) }

// KeyName is how a list shows key: "ctrl+d" is "Ctrl+D".
func KeyName(key string) string { return shape.KeyName(key) }

type (
	// Pane is one pane of the editor: a diff has two, side by side.
	Pane = shape.Pane
	// PaneImage is the image a Pane shows.
	PaneImage = shape.PaneImage
)

// ColsOf is spans as the column ranges of a line.
func ColsOf(spans []diff.Span) []textline.Cols { return shape.ColsOf(spans) }
