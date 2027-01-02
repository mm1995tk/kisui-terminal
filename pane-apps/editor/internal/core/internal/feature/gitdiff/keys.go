package gitdiff

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// move moves the cursor of the list by d rows.
func move(d func(g *State) int) func(*State) []Outcome {
	return func(g *State) []Outcome { g.Move(d(g)); return nil }
}

// Keys is the keys of the list of changes.
var Keys = keys.Table[*State, Outcome]{
	{Key: "j", Also: []string{"down"}, Label: dict.Dict.KeyDown, OK: nil, Run: move(func(*State) int { return 1 })},
	{Key: "k", Also: []string{"up"}, Label: dict.Dict.KeyUp, OK: nil, Run: move(func(*State) int { return -1 })},
	{Key: "g", Also: []string{"home"}, Label: dict.Dict.KeyTop, OK: nil, Run: move(func(g *State) int { return -len(g.Rows()) })},
	{Key: "G", Also: []string{"end"}, Label: dict.Dict.KeyBottom, OK: nil, Run: move(func(g *State) int { return len(g.Rows()) })},
	{Key: "enter", Also: []string{"o"}, Label: dict.Dict.KeyChangesOpen, OK: nil, Run: (*State).Enter},
	{Key: "l", Also: []string{"right"}, Label: dict.Dict.KeyChangesPeek, OK: nil, Run: (*State).Peek},
	{Key: "h", Also: []string{"left"}, Label: dict.Dict.KeyTreeParent, OK: nil, Run: func(g *State) []Outcome { g.Parent(); return nil }},
	{Key: "s", Also: nil, Label: dict.Dict.KeyChangesSplit, OK: nil, Run: (*State).ToggleSplit},
	{Key: "x", Also: nil, Label: dict.Dict.SpaceDiffCycle, OK: nil, Run: (*State).Cycle},
	{Key: "r", Also: []string{"R"}, Label: dict.Dict.KeyChangesReload, OK: nil, Run: func(*State) []Outcome { return []Outcome{Again{}} }},
	{Key: "tab", Also: nil, Label: dict.Dict.KeyChangesTree, OK: nil, Run: func(*State) []Outcome { return []Outcome{ToTree{}} }},
	{Key: "esc", Also: []string{"q"}, Label: dict.Dict.KeyToEditor, OK: nil, Run: func(*State) []Outcome { return []Outcome{Leave{}} }},
}
