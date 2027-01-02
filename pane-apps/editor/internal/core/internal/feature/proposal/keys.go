package proposal

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Keys is the keys of a proposal that waits for an answer.
var Keys = keys.Table[*State, Outcome]{
	{Key: "y", Also: nil, Label: dict.Dict.KeyProposalAccept, OK: nil, Run: (*State).Accept},
	{Key: "n", Also: []string{"esc", "ctrl+c", "q"}, Label: dict.Dict.KeyProposalReject, OK: nil, Run: (*State).Reject},
	{Key: "j", Also: []string{"down", "ctrl+d", "pgdown"}, Label: dict.Dict.KeyScrollDown, OK: nil, Run: scroll(1)},
	{Key: "k", Also: []string{"up", "ctrl+u", "pgup"}, Label: dict.Dict.KeyScrollUp, OK: nil, Run: scroll(-1)},
}

func scroll(rows int) func(*State) []Outcome {
	return func(s *State) []Outcome { s.Scroll(rows); return nil }
}
