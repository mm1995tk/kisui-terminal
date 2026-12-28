package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"

// The Markdown types the screen draws and the UI passes. They live in
// markdown, which ui/ cannot import, so core names them for it.
type (
	MdDoc   = markdown.Doc
	MdMedia = markdown.Media
	MdOpts  = markdown.Opts
	// PreviewInfo is the rows and images of a preview's Pane (Pane.Preview).
	PreviewInfo = markdown.PreviewInfo
	// PreviewImage is an image among those rows.
	PreviewImage = markdown.PreviewImage
	// PreviewMode is how a Markdown tab shows its preview.
	PreviewMode = markdown.PreviewMode
	// TextPos is a cell of the text of a preview.
	TextPos = markdown.TextPos
)

// How a Markdown tab shows its preview.
const (
	PreviewOff   = markdown.PreviewOff
	PreviewSplit = markdown.PreviewSplit // beside the buffer
	PreviewFull  = markdown.PreviewFull  // the preview alone, using the whole editor area
)
