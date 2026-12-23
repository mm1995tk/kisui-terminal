package core

import "github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"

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
)
