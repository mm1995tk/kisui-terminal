package review

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Keys is the keys of the card of a thread, while it is open. A key with two meanings has a
// row for each, and OK picks the one for the thread.
var Keys = keys.Table[*State, Outcome]{
	{Key: "j", Also: []string{"down"}, Label: dict.Dict.KeyScrollDown, OK: nil, Run: scrollCard(1)},
	{Key: "k", Also: []string{"up"}, Label: dict.Dict.KeyScrollUp, OK: nil, Run: scrollCard(-1)},
	{Key: "ctrl+d", Also: []string{"pgdown"}, Label: dict.Dict.KeyScrollDown5, OK: nil, Run: scrollCard(5)},
	{Key: "ctrl+u", Also: []string{"pgup"}, Label: dict.Dict.KeyScrollUp5, OK: nil, Run: scrollCard(-5)},
	{Key: "enter", Also: nil, Label: dict.Dict.KeyCardGoTo, OK: nil, Run: (*State).GotoThread},
	{Key: "r", Also: nil, Label: dict.Dict.KeyCardEdit, OK: pending, Run: func(*State) []Outcome { return []Outcome{EditAsked{}} }},
	{Key: "r", Also: nil, Label: dict.Dict.KeyCardReply, OK: sent, Run: (*State).ReplyCard},
	{Key: "x", Also: nil, Label: dict.Dict.KeyCardDelete, OK: pending, Run: (*State).DeleteCard},
	{Key: "x", Also: nil, Label: dict.Dict.KeyCardResolve, OK: func(s *State) bool { return sent(s) && !s.card.Thread().Resolved }, Run: (*State).ResolveCard},
	{Key: "x", Also: nil, Label: dict.Dict.KeyCardReopen, OK: func(s *State) bool { return sent(s) && s.card.Thread().Resolved }, Run: (*State).ResolveCard},
	{Key: "s", Also: nil, Label: dict.Dict.KeyCardApply, OK: func(s *State) bool { return sent(s) && Suggestion(s.card.Thread()) != nil }, Run: func(*State) []Outcome { return []Outcome{ApplyAsked{}} }},
	{Key: "esc", Also: []string{"q"}, Label: dict.Dict.KeyCardClose, OK: nil, Run: func(s *State) []Outcome { s.CloseCard(); return nil }},
}

func scrollCard(rows int) func(*State) []Outcome {
	return func(s *State) []Outcome { s.card.ScrollBy(rows); return nil }
}

// pending reports whether the card is of a comment that is not sent yet, and sent whether
// it is of a thread that the host has.
func pending(s *State) bool { return s.card.Thread().Pending }
func sent(s *State) bool    { return !pending(s) }
