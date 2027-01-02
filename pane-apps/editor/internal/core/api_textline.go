package core

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// The lines of text in a Pane.
type (
	// PaneLine is one row of a Pane.
	PaneLine = textline.Line
	// Cols is the runes [Start, End) of a line.
	Cols = textline.Cols
	// LineDiagnostic is a diagnostic on a line.
	LineDiagnostic = textline.Diagnostic
)

// HeadDiagnostic is the diagnostic that shows at the end of the line and in
// the gutter: the most severe of those starting on the line, the first of
// equals.
func HeadDiagnostic(ds []LineDiagnostic) (LineDiagnostic, bool) { return textline.HeadDiagnostic(ds) }

// GutterWidth is the width of the line number gutter for b.
func GutterWidth(b *buffer.Buffer) int { return textline.GutterWidth(b) }

// GutterWidthFor is the width of the line number gutter for a file of total lines.
func GutterWidthFor(total int) int { return textline.GutterWidthFor(total) }
