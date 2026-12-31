package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"

// Question is a question answered with y or n on the status line.
type Question = ask.Question[func() []Effect]

// nothing is the n of a question that leaves everything as it is.
func nothing() []Effect { return nil }

// answerKey answers the open question of q with key. Any other key leaves it open.
func answerKey(q *ask.State[func() []Effect], key string) []Effect {
	if do, ok := q.Answer(key); ok {
		return do()
	}
	return nil
}
