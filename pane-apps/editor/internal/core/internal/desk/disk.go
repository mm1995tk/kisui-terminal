package desk

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Save writes t to its file. What follows from files being written is done for all of them
// together, with TakeWritten.
func (s *State) Save(t *Tab) error {
	if s.unsaving {
		return msg.Err(dict.Dict.SaveWithoutPaste)
	}
	if err := t.Buf.Save(); err != nil {
		return err
	}
	if !slices.Contains(s.written, t) {
		s.written = append(s.written, t)
	}
	return nil
}

// WithoutSaving does fn, in which no text is written to its file: Save fails.
func (s *State) WithoutSaving(fn func()) {
	s.unsaving = true
	defer func() { s.unsaving = false }()
	fn()
}

// SaveAll writes every changed file that has a name, up to the first that cannot be
// written, whose reason is err. saved is those that were.
func (s *State) SaveAll() (saved []*Tab, err error) {
	for _, t := range s.tabs.All() {
		if !t.Dirty() || t.Buf.Path == "" {
			continue
		}
		if err := s.Save(t); err != nil {
			return saved, err
		}
		saved = append(saved, t)
	}
	return saved, nil
}

// Texts is the lines of the open files by path. They may differ from the files on disk.
// A file that is not UTF-8 is left out, as the search leaves out those on disk.
func (s *State) Texts() map[string][]string {
	open := map[string][]string{}
	for _, t := range s.tabs.All() {
		if t.Kind() == TabText && t.Buf.Path != "" && !t.Buf.NotUTF8 {
			lines := make([]string, len(t.Buf.Lines))
			for i, l := range t.Buf.Lines {
				lines[i] = string(l)
			}
			open[t.Buf.Path] = lines
		}
	}
	return open
}

// TextAt is the open text of the file at path, or nil.
func (s *State) TextAt(path string) *Tab {
	for _, t := range s.tabs.All() {
		if t.Kind() == TabText && t.Buf.Path == path {
			return t
		}
	}
	return nil
}

// TakeWritten is the tabs that Save wrote since the last call. They may be closed.
func (s *State) TakeWritten() []*Tab {
	ts := s.written
	s.written = nil
	return ts
}

// noTimer is the timed version of a tab whose auto-save timer fired without saving, so
// that TimeSaves gives it again. No buffer has it as its version.
const noTimer = -1

// SaveDue is a save by itself of a tab, as its text is now, to be done after a while.
type SaveDue struct {
	tab *Tab
	ver int
}

// Due is the save of t as its text is now.
func Due(t *Tab) SaveDue { return SaveDue{tab: t, ver: t.Buf.Version} }

// Timed is the version of the text that a save by itself was last given a timer for.
func (t *Tab) Timed() int { return t.timedVer }

// TimeSaves gives the saves to start a timer for: one for every named tab edited since
// the last call. Each goes to TakeDue when its timer fires.
func (s *State) TimeSaves() []SaveDue {
	var due []SaveDue
	for _, t := range s.tabs.All() {
		if !t.Dirty() || t.Buf.Path == "" || t.timedVer == t.Buf.Version {
			continue
		}
		t.timedVer = t.Buf.Version
		due = append(due, Due(t))
	}
	return due
}

// TakeDue gives the tab to save for d, whose timer fired, or nil: the text changed
// again since, the tab was closed, or another process changed the file, which is never
// overwritten silently.
func (s *State) TakeDue(d SaveDue) *Tab {
	t := d.tab
	if !t.Dirty() || t.Buf.Version != d.ver || t.Buf.Path == "" || !s.tabs.Has(t) || t.Buf.DiskChanged() {
		return nil
	}
	return t
}

// PutOff takes d, whose timer fired while nothing is to be saved: TimeSaves gives it
// again.
func (s *State) PutOff(d SaveDue) {
	if d.tab.timedVer == d.ver {
		d.tab.timedVer = noTimer
	}
}

// FollowDisk follows edits other processes (e.g. an AI agent) made to
// open files. A clean buffer is reloaded; a buffer with unsaved edits is left
// alone and the user decides: :reload takes the disk version, saving keeps
// theirs.
func (s *State) FollowDisk() (outs []Outcome, reloaded bool) {
	var again, conflicts []*Tab
	for _, t := range s.tabs.All() {
		switch {
		case t.Kind() != TabText:
		case !t.Buf.DiskChanged():
			t.conflict = false
		case t.Dirty():
			if !t.conflict {
				t.conflict = true
				conflicts = append(conflicts, t)
			}
		default:
			if err := t.Reload(); err != nil {
				outs = append(outs, Failed{Err: err})
				continue
			}
			again = append(again, t)
		}
	}
	switch {
	case len(conflicts) > 0:
		outs = append(outs, Notice{Msg: msg.Cat(msg.T(dict.Dict.WatchChanged), s.rel(conflicts[0].Buf.Path), msg.T(dict.Dict.WatchChangedHow)), Bad: true})
	case len(again) > 0:
		outs = append(outs, info(msg.T1(dict.Dict.WatchReflected, s.rel(again[0].Buf.Path)))...)
	}
	return outs, len(again) > 0
}

// Reload reads the files without unsaved edits again that are not on disk as they were:
// git has just rewritten them.
func (s *State) Reload() []Outcome {
	var outs []Outcome
	for _, t := range s.tabs.All() {
		if t.Kind() == TabText && !t.Dirty() && t.Buf.DiskChanged() {
			if err := t.Reload(); err != nil {
				outs = append(outs, Failed{Err: err})
			}
		}
	}
	return outs
}
