package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"

// The project search window.
type (
	// SearchGeom is where the parts of the search window sit.
	SearchGeom = search.Geom
)

// Its condition fields, in Tab order.
const (
	FQuery    = search.FQuery
	FRepl     = search.FRepl
	FInclude  = search.FInclude
	FExclude  = search.FExclude
	NumFields = search.NumFields
)
