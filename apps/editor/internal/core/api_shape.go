package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

const (
	GlyphCopy     = shape.GlyphCopy
	GlyphCopied   = shape.GlyphCopied
	PressCopyPath = shape.PressCopyPath
	PressSplit    = shape.PressSplit
	// TreeFiles is the file tree, as one of the lists of the sidebar.
	TreeFiles = shape.TreeFiles
)

// TextImages are the images of a Markdown document as the images on its text.
func TextImages(images []markdown.PreviewImage) []view.Image { return shape.TextImages(images) }

// KeyName is how a list shows key: "ctrl+d" is "Ctrl+D".
func KeyName(key string) string { return shape.KeyName(key) }
