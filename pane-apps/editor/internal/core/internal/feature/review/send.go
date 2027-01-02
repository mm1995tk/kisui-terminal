package review

import (
	"fmt"
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Verdict is what a review says of the pull request, as the hosts are asked.
type Verdict string

const (
	Approve        Verdict = "APPROVE"
	RequestChanges Verdict = "REQUEST_CHANGES"
	CommentOnly    Verdict = "COMMENT"
)

func (v Verdict) name() msg.Msg {
	switch v {
	case Approve:
		return msg.T(dict.Dict.ReviewEventApprove)
	case RequestChanges:
		return msg.T(dict.Dict.ReviewEventRequest)
	case CommentOnly:
		// handled after the switch
	}
	return msg.T(dict.Dict.ReviewEventComment)
}

// StartSend opens the comment editor for the body of a review of pr that says
// v. Once it is written, the review goes out with the comments that are not
// sent yet by then.
func (s *State) StartSend(v Verdict, pr *prdata.Info) []Outcome {
	if pr.ID == "" {
		return nil
	}
	n := len(s.pending)
	return s.compose(msg.T2[fmt.Stringer](dict.Dict.ReviewSubmitPrompt, v.name(), n), "", nil, true, func(body string) []Outcome {
		if v != Approve && body == "" && n == 0 {
			return refused(msg.T(dict.Dict.ReviewNeedBody))
		}
		return append(said(msg.T(dict.Dict.ReviewSubmitting)), Send{PR: s.pr, Verdict: v, Body: body, Threads: append([]*prdata.Thread(nil), s.pending...)})
	})
}

// Sent is how sending something about pull request Num to its host went.
type Sent struct {
	Num     int
	Done    msg.Msg          // what to say when it went out
	Threads []*prdata.Thread // the comments written here that went with it
	Err     error
}

// Sent is how the review went to pull request num.
func (o Send) Sent(num int, err error) Sent {
	return Sent{Num: num, Done: msg.T1[fmt.Stringer](dict.Dict.ReviewSubmitted, o.Verdict.name()), Threads: o.Threads, Err: err}
}

// SentAs is a review that went out to pull request num, but not as it was asked
// for: done is said in place of the usual words.
func (o Send) SentAs(num int, done msg.Msg) Sent {
	return Sent{Num: num, Done: done, Threads: o.Threads, Err: nil}
}

// Sent is how the reply went to pull request num.
func (o Reply) Sent(num int, err error) Sent {
	return Sent{Num: num, Done: msg.T(dict.Dict.ReviewReplied), Threads: nil, Err: err}
}

// Sent is how resolving the thread, or reopening it, went on pull request num.
func (o Resolve) Sent(num int, err error) Sent {
	done := msg.T(dict.Dict.ReviewResolved)
	if !o.Resolve {
		done = msg.T(dict.Dict.ReviewReopened)
	}
	return Sent{Num: num, Done: done, Threads: nil, Err: err}
}

// TakeSent takes how sending something went. The comments that went out are not
// waiting any more, and the review is read again when shown (the pull request
// diff mode compares with now; nil: none) is the one it went to.
func (s *State) TakeSent(m Sent, shown *prdata.Info) []Outcome {
	if m.Err != nil {
		return refused(msg.Of(m.Err))
	}
	if m.Num == s.num && len(m.Threads) > 0 {
		var keep []*prdata.Thread
		for _, t := range s.pending {
			if !slices.Contains(m.Threads, t) {
				keep = append(keep, t)
			}
		}
		s.pending = keep
	}
	if s.card != nil && s.card.thread.Pending {
		s.card = nil
	}
	out := said(m.Done)
	if shown == nil || shown.Number != m.Num {
		return out
	}
	return append(out, s.Load(shown)...)
}
