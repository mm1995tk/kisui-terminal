package find

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Keys is the keys of the find box, which types every other key. Those that the project
// search has too do the same there (feature/search).
var Keys = keys.Table[*Box, Outcome]{
	{Key: "down", Also: []string{"ctrl+j"}, Label: dict.Dict.KeyDown, OK: nil, Run: func(x *Box) []Outcome { return x.Move(1) }},
	{Key: "up", Also: []string{"ctrl+k"}, Label: dict.Dict.KeyUp, OK: nil, Run: func(x *Box) []Outcome { return x.Move(-1) }},
	{Key: "alt+c", Also: nil, Label: dict.Dict.KeySearchCase, OK: nil, Run: (*Box).ToggleCase},
	{Key: "alt+w", Also: nil, Label: dict.Dict.KeySearchWord, OK: nil, Run: (*Box).ToggleWord},
	{Key: "alt+r", Also: nil, Label: dict.Dict.KeySearchRegex, OK: nil, Run: (*Box).ToggleRegex},
	{Key: "enter", Also: nil, Label: dict.Dict.KeyFindGo, OK: nil, Run: (*Box).Decide},
	{Key: "esc", Also: []string{"ctrl+c"}, Label: dict.Dict.KeySearchClose, OK: nil, Run: func(x *Box) []Outcome { x.Cancel(); return nil }},
}
