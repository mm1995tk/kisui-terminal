// Package coretest hands the tests of the packages above core (ui/tui) what
// they need of core/internal, which Go does not let them import. Only test
// files may import it (a test in core checks it).
package coretest

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/picture"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
)

// SyncWith is how the local HEAD of root stands against commit oid
// (prhost.SyncWith).
func SyncWith(root, oid string) prhost.Sync { return prhost.SyncWith(root, oid) }

// RenderMarkdown lays src out for a pane w columns wide, with code colored as
// the editor colors it (markdown.Render).
func RenderMarkdown(src string, w int, o core.MdOpts) core.MdDoc {
	return markdown.Render(src, w, o, core.LexSpans)
}

// MdRow is one row of the Markdown preview made of spans (markdown.Row).
func MdRow(spans ...style.Span) core.Line { return markdown.Row(spans...) }

// PlainSpan is text in the plain style (markdown.PlainSpan).
func PlainSpan(text string) style.Span { return markdown.PlainSpan(text) }

// MermaidBlocks is the source of every mermaid fence in a document
// (markdown.DiagramsIn).
func MermaidBlocks(text string) []string { return markdown.DiagramsIn(text) }

// MermaidKey is the cache key of the diagram code, drawn by command
// (markdown.DiagramKey).
func MermaidKey(command, code string) string { return markdown.DiagramKey(command, code) }

// ShellQuote is s quoted for sh (markdown.ShellQuote).
func ShellQuote(s string) string { return markdown.ShellQuote(s) }

// CutCols is the characters of plain that cover columns [c0, c1)
// (markdown.CutCols).
func CutCols(plain string, c0, c1 int) string { return markdown.CutCols(plain, c0, c1) }

// BlobFile, with a path after it, is the Blob of an image read from that file
// (picture.BlobFile).
const BlobFile = picture.BlobFile

// LoadImage loads the image at path (picture.Load).
func LoadImage(path string) *core.ImageView { return picture.Load(path) }

// ImageFromData is an image made of already-loaded bytes (picture.FromData).
func ImageFromData(name string, data []byte) *core.ImageView { return picture.FromData(name, data) }

// DarkPlus is the built-in theme called dark-plus.
func DarkPlus() *core.Theme { return &theme.DarkPlus }

// LightPlus is the built-in theme called light-plus.
func LightPlus() *core.Theme { return &theme.LightPlus }

// ChromaStyle is the token colors of the active theme (theme.Chroma).
func ChromaStyle() *chroma.Style { return theme.Chroma() }

// NewInputField is an empty one-line text field of at most limit runes (0 for
// no limit) (widget.NewInputField).
func NewInputField(limit int) core.InputField { return widget.NewInputField(limit) }
