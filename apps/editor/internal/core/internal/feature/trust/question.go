package trust

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

// Question is the question whether to trust a folder, as it is shown.
type Question struct {
	Lines   []Line    // what it explains, below its heading
	Choices []msg.Msg // the answers, in the order of ChoiceThis, ...
	Sel     int       // the answer chosen now
}

// Line is a line that explains the question. Note marks one that is not part of
// the explanation itself: the folder, and what works either way.
type Line struct {
	Text msg.Msg
	Note bool
}

// Question is the open question (Ask) about the folder root.
func (s *State) Question(root string) Question {
	say := func(key string) Line { return Line{Text: msg.T(key), Note: false} }
	lines := []Line{
		{Text: msg.S(root), Note: true},
		{Text: msg.Msg{Key: "", Args: nil}, Note: false},
		say("trust.uses"),
		say("trust.uses.project"),
		say("trust.uses.git"),
		say("trust.uses.commands"),
	}
	if s.Ask.Reason == OnPR {
		lines = append(lines, say("trust.pr.fetch"), say("trust.pr.declined"))
	} else {
		lines = append(lines, say("trust.restricted"))
	}
	return Question{
		Lines: append(lines, Line{Text: msg.T("trust.always"), Note: true}),
		Choices: []msg.Msg{
			msg.T("trust.choice.this"),
			msg.T("trust.choice.parent", filepath.Dir(root)),
			msg.T("trust.choice.not"),
		},
		Sel: s.Ask.Sel,
	}
}
