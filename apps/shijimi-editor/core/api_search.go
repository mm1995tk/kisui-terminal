package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/search"
)

// The project search window.
type (
	// SearchPanel is its state.
	SearchPanel = search.Panel
	// SearchHit is one line that the project search found.
	SearchHit = search.Hit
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

// SearchLabels are the labels of the search window's fields.
func SearchLabels() [NumFields]msg.Msg { return search.Labels() }

// SearchPlaceholders are the placeholders of the search window's fields.
func SearchPlaceholders() [NumFields]msg.Msg { return search.Placeholders() }
