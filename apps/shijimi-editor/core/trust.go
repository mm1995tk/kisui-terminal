package core

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/extcmd"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/trust"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// configOptions are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (a *Core) configOptions() config.Options {
	o := a.build().Config
	o.NoProject = a.Trust.Restricted
	return o
}

// trustState is whether the folder is trusted and where the questions about
// it stand.
type trustState struct {
	Restricted bool      // the folder is not trusted: restricted mode
	Ask        *TrustAsk // the question whether to trust the folder; nil = none
	// prFetchDeclined: the user did not trust the folder when a pull request
	// was to be fetched; while this editor runs, pull requests open without
	// fetching and without asking again
	prFetchDeclined bool
}

// TrustAsk is the question whether to trust the folder: when a folder that is
// not trusted opens, on :trust, and before a pull request is fetched in such a
// folder. Sel is the row picked: one of the trustChoices.
type TrustAsk struct {
	Sel    int
	reason trustReason
	// then and declined go on with what waited for the answer (opening a pull
	// request), when the folder is trusted and when it is not. They run only
	// while prSeq is still the lookup of pull requests the answer is for.
	then, declined func() []Effect
	prSeq          int
}

// trustReason is why the question was asked: it says what the question
// explains and what Don't trust does.
type trustReason int

const (
	// trustOnOpen: the folder opened (or gained project settings) with
	// something to restrict. Don't trust keeps restricted mode.
	trustOnOpen trustReason = iota
	// trustOnCommand: :trust. Don't trust puts the folder in restricted mode.
	trustOnCommand
	// trustOnPR: a pull request is to be fetched. Don't trust leaves the
	// folder as it is and opens the pull request without fetching it.
	trustOnPR
)

// ask opens the question for reason. A question already open stays as it
// is (with its reason and what waits for it): one question at a time.
func (ts *trustState) ask(reason trustReason) {
	if ts.Ask == nil {
		trustAsk := TrustAsk{
			reason:   reason,
			Sel:      0,
			then:     nil,
			declined: nil,
			prSeq:    0,
		}
		ts.Ask = &trustAsk
	}
}

// askForPR asks whether to trust the folder before a pull request is
// fetched: then goes on when it is trusted, declined when it is not. A
// question already open keeps its reason and takes these as what waits for it,
// in place of an older pull request's. prSeq is the pull request's count
// (gitDiff.PrSeq) now.
func (ts *trustState) askForPR(then, declined func() []Effect, prSeq int) {
	ts.ask(trustOnPR)
	q := ts.Ask
	q.then, q.declined, q.prSeq = then, declined, prSeq
}

// The rows of the question, in order.
const (
	trustThis = iota
	trustParent
	trustNot
	trustChoices
)

// handleTrustKey takes the keys while the question is open: every key goes to
// it, and nothing else happens until it is answered.
func (a *Core) handleTrustKey(key string) []Effect {
	q := a.Trust.Ask
	switch key {
	case "down", "j", "ctrl+j", "tab":
		q.Sel = (q.Sel + 1) % trustChoices
	case "up", "k", "ctrl+k", "shift+tab":
		q.Sel = (q.Sel + trustChoices - 1) % trustChoices
	case "enter":
		return a.answerTrust(q.Sel)
	case "esc", "ctrl+c":
		return a.answerTrust(trustNot)
	}
	return nil
}

// answerTrust closes the question with choice. Trusting reads the folder's
// settings and lets its git run as configured from then on. What waited for
// the answer goes on after it.
func (a *Core) answerTrust(choice int) []Effect {
	q := a.Trust.Ask
	a.Trust.Ask = nil
	// what waited is for the lookup of pull requests that asked: a later one
	// (or closing diff mode) leaves it behind
	waiting := func(f func() []Effect) []Effect {
		if f == nil || q.prSeq != a.Gd.PrSeq {
			return nil
		}
		return f()
	}
	if choice == trustNot {
		var effects []Effect
		if q.reason != trustOnPR && !a.Trust.Restricted {
			// asked by :trust in a folder that opened without asking: it goes
			// into restricted mode, as the question says
			a.Trust.Restricted = true
			extcmd.Restrict(a.Root, extcmd.Full)
			effects = a.ExecCommand("config-reload")
		}
		if q.declined != nil {
			// not asked again for a pull request while this editor runs
			a.Trust.prFetchDeclined = true
		}
		return Batch(effects, waiting(q.declined))
	}
	dir := a.Root
	if choice == trustParent {
		dir = filepath.Dir(a.Root)
	}
	var failed error
	if err := trust.Add(a.build().Config, dir); err != nil {
		// still trusted while this editor runs
		failed = msg.Err("trust.err.save", err)
	}
	a.Trust.Restricted = false
	a.Trust.prFetchDeclined = false
	extcmd.Restrict(a.Root, extcmd.Off)
	a.Status.Msg, a.Status.Err = msg.Msg{Key: "", Args: nil}, false
	effects := a.ExecCommand("config-reload")
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := a.Status.Msg, a.Status.Err
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	a.Search.In[FInclude].SetValue(strings.Join(a.Cfg.Search.Include, ","))
	a.Search.In[FExclude].SetValue(strings.Join(a.Cfg.Search.Exclude, ","))
	effects = append(effects, a.ExecCommand("lsp-restart")...)
	a.Explorer.loadGitStatus()
	switch {
	case failed != nil:
		a.Status.Fail(failed)
	case reloadErr:
		a.Status.Msg, a.Status.Err = reloadMsg, true
	default:
		a.Status.Info("trust.trusted", dir)
	}
	if q.then != nil {
		return Batch(effects, waiting(q.then))
	}
	if a.Gd.PrShown() && a.Gd.Rv.Sync.NotFetched {
		// the pull request shown was opened without fetching it: fetch it now
		effects = append(effects, a.loadReview()...)
	}
	return effects
}

// TrustOverlay is the question as a screen.Overlay: the title, the lines that
// explain it (a dim line is a note), and the rows to pick, with Active the
// picked one. It has no place in a pane (the TUI centres it). It changes
// nothing.
func (a *Core) TrustOverlay() screen.Overlay {
	line := func(m msg.Msg, dim bool) screen.Line {
		if m.IsZero() {
			return screen.Line{
				No:     0,
				Spans:  nil,
				Marks:  nil,
				Diag:   nil,
				Guides: nil,
				Bright: nil,
				Blank:  false,
				Words:  nil,
				Indent: 0,
				Band:   "",
				Dim:    false,
				Rule:   false,
				Point:  false,
				Note:   "",
				Head:   nil,
			}
		}
		return screen.Line{
			Spans: []screen.Span{{
				Text:      a.text(m),
				Style:     "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}},
			Dim:    dim,
			No:     0,
			Marks:  nil,
			Diag:   nil,
			Guides: nil,
			Bright: nil,
			Blank:  false,
			Words:  nil,
			Indent: 0,
			Band:   "",
			Rule:   false,
			Point:  false,
			Note:   "",
			Head:   nil,
		}
	}
	lines := []screen.Line{
		// the path is drawn as it is, its control characters as signs
		line(msg.S(cells.Visible(a.Root)), true),
		line(msg.Msg{Key: "", Args: nil}, false),
		line(msg.T("trust.uses"), false),
		line(msg.T("trust.uses.project"), false),
		line(msg.T("trust.uses.git"), false),
		line(msg.T("trust.uses.commands"), false),
	}
	if q := a.Trust.Ask; q != nil && q.reason == trustOnPR {
		lines = append(lines, line(msg.T("trust.pr.fetch"), false), line(msg.T("trust.pr.declined"), false))
	} else {
		lines = append(lines, line(msg.T("trust.restricted"), false))
	}
	lines = append(lines, line(msg.T("trust.always"), true))
	active := 0
	if a.Trust.Ask != nil {
		active = a.Trust.Ask.Sel
	}
	return screen.Overlay{
		Kind:  screen.OverlayTrust,
		Title: msg.T("trust.title"),
		Lines: lines,
		Items: []screen.Item{
			{
				Label:   msg.T("trust.choice.this"),
				Detail:  msg.Msg{Key: "", Args: nil},
				Kind:    msg.Msg{Key: "", Args: nil},
				Matched: nil,
				Group:   false,
			},
			{
				Label:   msg.T("trust.choice.parent", cells.Visible(filepath.Dir(a.Root))),
				Detail:  msg.Msg{Key: "", Args: nil},
				Kind:    msg.Msg{Key: "", Args: nil},
				Matched: nil,
				Group:   false,
			},
			{
				Label:   msg.T("trust.choice.not"),
				Detail:  msg.Msg{Key: "", Args: nil},
				Kind:    msg.Msg{Key: "", Args: nil},
				Matched: nil,
				Group:   false,
			},
		},
		Hint:      msg.T("trust.hint"),
		Pane:      "",
		At:        nil,
		Active:    active,
		Field:     nil,
		View:      nil,
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}

// restrictIfNeeded puts a folder that is not trusted, and opened with nothing
// to restrict, in restricted mode once it has something (project settings
// made after it opened), and asks (single-file mode does not ask). root is
// the folder the editor has open.
func (ts *trustState) restrictIfNeeded(root string, single bool) {
	if ts.Restricted {
		return
	}
	if extcmd.ModeAt(root) != extcmd.Guard || !trust.Needed(root) {
		return
	}
	ts.Restricted = true
	extcmd.Restrict(root, extcmd.Full)
	if !single {
		ts.ask(trustOnOpen)
	}
}

// trustCommand is :trust: it asks whether to trust the folder, also one that
// opened without asking.
func (a *Core) trustCommand() {
	if a.single {
		return
	}
	if trust.IsTrusted(a.build().Config, a.Root) {
		a.Status.Info("trust.already", a.Root)
		return
	}
	a.Trust.ask(trustOnCommand)
}

// gitRestricted reports whether the git of the folder runs restricted (the
// folder is not trusted): then only the git that reads runs.
func (a *Core) gitRestricted() bool {
	return extcmd.ModeAt(a.Root) != extcmd.Off
}
