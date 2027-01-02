// Package proposal is the changes an agent asks to make, which wait for the
// user's decision: what each would change, drawn as a diff, and the queue they
// wait in. It does not answer the agent: what was decided it gives back as
// Outcomes, and the flow agentlink answers.
package proposal

import "slices"

// ID tells the proposals apart, for the one who has to answer them.
type ID int

// Proposal is a change the agent asked to apply.
type Proposal struct {
	id      ID
	name    string // what the agent calls it
	Path    string // the file it changes
	newText string
	Lines   []Line
	Scroll  int // the first of Lines in view
}

// State is the changes waiting for the user's decision, oldest first. The
// first is the one the user is asked about.
type State struct {
	waiting []*Proposal
	last    ID // the ID given last
}

// Add queues the change of the file at path from oldText to newText, which the
// agent calls name, after the ones already waiting.
func (s *State) Add(name, path, oldText, newText string) ID {
	s.last++
	p := Proposal{
		id: s.last, name: name, Path: path, newText: newText,
		Lines: UnifiedDiff(oldText, newText), Scroll: 0,
	}
	s.waiting = append(s.waiting, &p)
	return p.id
}

// Len is how many proposals are waiting.
func (s *State) Len() int { return len(s.waiting) }

// First is the proposal being asked about, or nil.
func (s *State) First() *Proposal {
	if len(s.waiting) == 0 {
		return nil
	}
	return s.waiting[0]
}

// Accept and Reject are the user's decision on the first proposal.
func (s *State) Accept() []Outcome {
	p := s.First()
	if p == nil {
		return nil
	}
	s.Withdraw(p.id)
	return []Outcome{Accepted{ID: p.id, Path: p.Path, Text: p.newText}}
}

func (s *State) Reject() []Outcome {
	p := s.First()
	if p == nil {
		return nil
	}
	s.Withdraw(p.id)
	return []Outcome{Rejected{ID: p.id, Path: p.Path, Name: p.name}}
}

// Withdraw takes the proposal id out of the queue without a decision: the one
// who asked is gone.
func (s *State) Withdraw(id ID) {
	s.waiting = slices.DeleteFunc(s.waiting, func(p *Proposal) bool { return p.id == id })
}

// CloseNamed closes the oldest proposal called name, if one is waiting.
func (s *State) CloseNamed(name string) []Outcome {
	i := slices.IndexFunc(s.waiting, func(p *Proposal) bool { return p.name == name })
	if i < 0 {
		return nil
	}
	return s.close(s.waiting[i])
}

// CloseAll closes every proposal that is waiting.
func (s *State) CloseAll() []Outcome {
	var out []Outcome
	for _, p := range slices.Clone(s.waiting) {
		out = append(out, s.close(p)...)
	}
	return out
}

func (s *State) close(p *Proposal) []Outcome {
	s.Withdraw(p.id)
	return []Outcome{Closed{ID: p.id, Path: p.Path, Name: p.name}}
}

// Scroll moves the first proposal by d lines.
func (s *State) Scroll(d int) {
	if p := s.First(); p != nil {
		p.Scroll = max(0, p.Scroll+d)
	}
}

// Fit keeps the scroll of the first proposal inside its lines, in a box h rows
// high. It is the part of drawing it that changes state, so it runs before
// drawing.
func (s *State) Fit(h int) {
	if p := s.First(); p != nil {
		p.Scroll = min(p.Scroll, max(0, len(p.Lines)-BodyRows(h)))
	}
}

// Height is the height of the box a proposal is shown in, on a screen of h rows.
func Height(h int) int { return max(4, h-4) }

// BodyRows is how many of its lines a box h rows high shows at most: a title
// and what tells the place in them take rows too.
func BodyRows(h int) int { return max(1, h-3) }
