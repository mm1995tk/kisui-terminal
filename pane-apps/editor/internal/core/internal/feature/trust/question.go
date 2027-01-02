package trust

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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
	say := func(s dict.Sentence) Line { return Line{Text: msg.T(s), Note: false} }
	lines := []Line{
		{Text: msg.S(root), Note: true},
		{Text: msg.S(""), Note: false},
		say(dict.Dict.TrustUses),
		say(dict.Dict.TrustUsesProject),
		say(dict.Dict.TrustUsesGit),
		say(dict.Dict.TrustUsesCommands),
	}
	if s.question.Reason == OnPR {
		lines = append(lines, say(dict.Dict.TrustPRFetch), say(dict.Dict.TrustPRDeclined))
	} else {
		lines = append(lines, say(dict.Dict.TrustRestricted))
	}
	return Question{
		Lines: append(lines, Line{Text: msg.T(dict.Dict.TrustAlways), Note: true}),
		Choices: []msg.Msg{
			msg.T(dict.Dict.TrustChoiceThis),
			msg.T1(dict.Dict.TrustChoiceParent, filepath.Dir(root)),
			msg.T(dict.Dict.TrustChoiceNot),
		},
		Sel: s.question.Sel,
	}
}
