package trust

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// State is whether the folder that is open is trusted and where the questions
// about it stand.
type State struct {
	restricted bool // the folder is not trusted: restricted mode
	question   *Ask // the question whether to trust the folder; nil = none
	// prFetchDeclined: the user did not trust the folder when a pull request
	// was to be fetched; while this editor runs, pull requests open without
	// fetching and without asking again
	prFetchDeclined bool
}

// Ask is the question whether to trust the folder: when a folder that is not
// trusted opens, on :trust, and before a pull request is fetched in such a
// folder.
type Ask struct {
	Sel     int // the row picked: one of the choices
	Reason  Reason
	prWaits bool // a pull request waits for the answer (AskForPR)
}

// Reason is why the question was asked: it says what the question explains and
// what Don't trust does.
type Reason int

const (
	// OnOpen: the folder opened (or gained project settings) with something to
	// restrict. Don't trust keeps restricted mode.
	OnOpen Reason = iota
	// OnCommand: :trust. Don't trust puts the folder in restricted mode.
	OnCommand
	// OnPR: a pull request is to be fetched. Don't trust leaves the folder as
	// it is and opens the pull request without fetching it.
	OnPR
)

// The rows of the question, in order.
const (
	ChoiceThis = iota
	ChoiceParent
	ChoiceNot
	NumChoices
)

// Open is the state of the folder root as it opens. From here on, the folder's
// git runs as its trust says, so this comes before the first git that runs in
// it.
func Open(o settings.Options, root string) State {
	untrusted := !IsTrusted(o, root)
	restricted := untrusted && Needed(root)
	extcmd.Restrict(root, extcmd.ModeOf(untrusted, restricted))
	return State{restricted: restricted, question: nil, prFetchDeclined: false}
}

// Restricted reports whether the folder is not trusted: restricted mode.
func (s *State) Restricted() bool { return s.restricted }

// Ask is the question whether to trust the folder, nil when it is not asked.
func (s *State) Ask() *Ask { return s.question }

// ask opens the question for reason. A question already open stays as it is
// (with its reason and what waits for it): one question at a time. The row
// picked at first is Don't trust, so that an Enter pressed before the question
// is read trusts nothing.
func (s *State) ask(reason Reason) {
	if s.question == nil {
		q := Ask{Sel: ChoiceNot, Reason: reason, prWaits: false}
		s.question = &q
	}
}

// AskIfRestricted asks whether to trust a folder that opened in restricted
// mode.
func (s *State) AskIfRestricted() {
	if s.restricted {
		s.ask(OnOpen)
	}
}

// RestrictIfNeeded puts a folder that is not trusted, and opened with nothing
// to restrict, in restricted mode once it has something (project settings made
// after it opened), and asks (single-file mode does not ask). root is the
// folder the editor has open.
func (s *State) RestrictIfNeeded(root string, single bool) {
	if s.restricted {
		return
	}
	if extcmd.ModeAt(root) != extcmd.Guard || !Needed(root) {
		return
	}
	s.restricted = true
	extcmd.Restrict(root, extcmd.Full)
	if !single {
		s.ask(OnOpen)
	}
}

// Command is :trust: it asks whether to trust the folder root, also one that
// opened without asking.
func (s *State) Command(o settings.Options, root string) []Outcome {
	if IsTrusted(o, root) {
		return []Outcome{Notice{Msg: msg.T1(dict.Dict.TrustAlready, root)}}
	}
	s.ask(OnCommand)
	return nil
}

// GitRestricted reports whether the git of the folder root runs restricted (the
// folder is not trusted): then only the git that reads runs.
func GitRestricted(root string) bool { return extcmd.ModeAt(root) != extcmd.Off }

// AsksForPR reports whether a pull request may be opened in the folder root only
// after AskForPR.
func (s *State) AsksForPR(root string) bool { return GitRestricted(root) && !s.prFetchDeclined }

// AskForPR asks whether to trust the folder before a pull request is fetched:
// the answer gives an OpenPR. A question already open keeps its reason, and the
// pull request waits for its answer.
func (s *State) AskForPR() {
	s.ask(OnPR)
	s.question.prWaits = true
}

// Key takes a key while the question is open: every key goes to it, and nothing
// else happens until it is answered. o and root are the folder's.
func (s *State) Key(o settings.Options, root, key string) []Outcome {
	q := s.question
	switch key {
	case "down", "j", "ctrl+j", "tab":
		q.Sel = (q.Sel + 1) % NumChoices
	case "up", "k", "ctrl+k", "shift+tab":
		q.Sel = (q.Sel + NumChoices - 1) % NumChoices
	case "enter":
		if q.Sel == ChoiceNot {
			return s.dontTrust(root)
		}
		return s.trust(o, root, q.Sel)
	case "esc", "ctrl+c":
		return s.dontTrust(root)
	}
	return nil
}

// dontTrust closes the question without trusting the folder.
func (s *State) dontTrust(root string) []Outcome {
	q := s.question
	s.question = nil
	var out []Outcome
	if q.Reason != OnPR && !s.restricted {
		// asked by :trust in a folder that opened without asking: it goes
		// into restricted mode, as the question says
		s.restricted = true
		extcmd.Restrict(root, extcmd.Full)
		out = append(out, Restricted{})
	}
	if q.prWaits {
		// not asked again for a pull request while this editor runs
		s.prFetchDeclined = true
		out = append(out, OpenPR{})
	}
	return out
}

// trust closes the question and trusts the folder root, or with ChoiceParent
// its parent. The folder's git runs as configured from then on.
func (s *State) trust(o settings.Options, root string, choice int) []Outcome {
	q := s.question
	s.question = nil
	dir := root
	if choice == ChoiceParent {
		dir = filepath.Dir(root)
	}
	var failed error
	if err := Add(o, dir); err != nil {
		// still trusted while this editor runs
		failed = msg.Err1(dict.Dict.TrustErrorSave, err)
	}
	s.restricted = false
	s.prFetchDeclined = false
	extcmd.Restrict(root, extcmd.Off)
	if q.prWaits {
		return []Outcome{Trusted{Dir: dir, Err: failed}, OpenPR{}}
	}
	return []Outcome{Trusted{Dir: dir, Err: failed}, FetchPR{}}
}

// StatusMark is the mark of restricted mode on the status line, or nothing.
func (s *State) StatusMark() msg.Msg {
	if s.restricted {
		return msg.T(dict.Dict.TrustStatus)
	}
	return msg.S("")
}
