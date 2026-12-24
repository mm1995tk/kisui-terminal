package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/review"

type (
	// PrCard is a review thread shown like a hover popup.
	PrCard = review.Card
	// Compose is the input of the comment editor, as it is drawn.
	Compose = review.Compose
)

// CardSize is the open card's content width and most rows in an area areaW x
// areaH (the TUI's editor area, the GUI's overlay region); ok is false when
// the area is too narrow to show it.
func CardSize(areaW, areaH int) (cols, maxH int, ok bool) { return review.Size(areaW, areaH) }
