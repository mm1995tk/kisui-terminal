package search

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Keys is the keys of the search window, which types every other key into its fields. The
// order is the order of its foot, which drops the last rows that do not fit. Those that
// the find box has too do the same there (feature/find).
var Keys = keys.Table[*Panel, Outcome]{
	{Key: "enter", Also: nil, Label: dict.Dict.KeySearchOpen, OK: onHit, Run: (*Panel).Choose},
	{Key: "tab", Also: nil, Label: dict.Dict.KeySearchNext, OK: nil, Run: does(func(p *Panel) { p.FocusField(p.Field() + 1) })},
	{Key: "esc", Also: []string{"ctrl+c"}, Label: dict.Dict.KeySearchClose, OK: nil, Run: does((*Panel).Close)},
	{Key: "alt+1", Also: nil, Label: dict.Dict.KeySearchReplaceOne, OK: nil, Run: (*Panel).ReplaceOne},
	{Key: "alt+enter", Also: nil, Label: dict.Dict.KeySearchReplaceAll, OK: nil, Run: (*Panel).ReplaceAll},
	{Key: "ctrl+x", Also: []string{"alt+x"}, Label: dict.Dict.KeySearchExclude, OK: onHit, Run: does(func(p *Panel) { p.ToggleSkip() })},
	{Key: "alt+c", Also: nil, Label: dict.Dict.KeySearchCase, OK: nil, Run: (*Panel).ToggleCase},
	{Key: "alt+w", Also: nil, Label: dict.Dict.KeySearchWord, OK: nil, Run: (*Panel).ToggleWord},
	{Key: "alt+r", Also: nil, Label: dict.Dict.KeySearchRegex, OK: nil, Run: (*Panel).ToggleRegex},
	{Key: "alt+p", Also: nil, Label: dict.Dict.KeySearchPreserve, OK: nil, Run: (*Panel).ToggleKeepCase},
	{Key: "shift+tab", Also: nil, Label: dict.Dict.KeySearchPrev, OK: nil, Run: does(func(p *Panel) { p.FocusField(p.Field() - 1) })},
	{Key: "down", Also: []string{"ctrl+j"}, Label: dict.Dict.KeyDown, OK: onHit, Run: does(func(p *Panel) { p.Move(1) })},
	{Key: "up", Also: []string{"ctrl+k"}, Label: dict.Dict.KeyUp, OK: onHit, Run: does(func(p *Panel) { p.Move(-1) })},
	{Key: "pgdown", Also: nil, Label: dict.Dict.KeyPageDown, OK: onHit, Run: does(func(p *Panel) { p.Page(1) })},
	{Key: "pgup", Also: nil, Label: dict.Dict.KeyPageUp, OK: onHit, Run: does(func(p *Panel) { p.Page(-1) })},
}

// onHit reports whether a line is selected.
func onHit(p *Panel) bool { return p.Cur() != nil }

// does is a key that leaves nothing for the editor to do.
func does(do func(p *Panel)) func(*Panel) []Outcome {
	return func(p *Panel) []Outcome { do(p); return nil }
}
