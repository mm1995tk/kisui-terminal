package state

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// What saves a file says on the status line how it went, and gives the reason when a
// file could not be written to a caller that goes on only when it was.

// shown is the Effects of a save whose caller does not ask how it went.
func shown(effs []Effect, _ error) []Effect { return effs }

// errUnnamed is the reason a text without a file name was not written: the person has to
// give it a name first. It is never shown.
var errUnnamed = errors.New("the text has no file name")

// Saves writes the texts to their files, when the person asks for it and by itself
// (auto-save), and reads them again.
type Saves struct {
	Files  stage.Files
	Pal    *Palette                    // asks for the name of a text
	Ask    *ask.State[func() []Effect] // auto-save waits while the person may discard the changes
	Editor *settings.Editor
}

// saves is what writes the texts to their files.
func (a *State) saves() Saves {
	return Saves{Files: a.files(), Pal: a.pal, Ask: &a.ask, Editor: &a.settings.cfg.Editor}
}

// Save writes the current file, asking for a name when it has none. Until the name is
// given its changes are not written, which is errUnnamed.
func (s Saves) Save() ([]Effect, error) {
	t := s.Files.Desk.CurText()
	if t == nil {
		return nil, nil
	}
	if t.Buf.Path == "" {
		effs := s.SaveAs()
		if t.Dirty() {
			return effs, errUnnamed
		}
		return effs, nil
	}
	return nil, s.Files.Save(t)
}

// SaveAs asks for the name to write the current text under.
func (s Saves) SaveAs() []Effect {
	t := s.Files.Desk.CurText()
	if t == nil {
		return nil
	}
	if t.Buf.ReadOnly {
		s.Files.Status.Fail(msg.Err(dict.Dict.BufferReadOnly))
		return nil
	}
	initial := s.Files.Tree.TargetDir() + string(filepath.Separator)
	if t.Buf.Path != "" {
		initial = t.Buf.Path
	}
	return s.Pal.Ask(msg.T(dict.Dict.SaveAs), initial, func(v string) []Effect {
		return s.SaveTo(t, v)
	})
}

// SaveTo writes t to the file v, from the folder of the editor on.
func (s Saves) SaveTo(t *desk.Tab, v string) []Effect {
	if t.Buf.ReadOnly {
		// the HEAD view of diff mode: it is no file, and naming it one would end the view
		s.Files.Status.Fail(msg.Err(dict.Dict.BufferReadOnly))
		return nil
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(s.Files.Root, v)
	}
	s.Files.SaveAs(t, v)
	return nil
}

// Schedule starts a timer for every named tab edited since the last
// call. The timer is ignored if the buffer changed again before it fires. While
// the person is asked about discarding the changes none is started, and the first
// call after they are kept makes up for it.
func (s Saves) Schedule() []Effect {
	if !s.Editor.AutoSave || s.Ask.MayDiscard() {
		return nil
	}
	var effs []Effect
	for _, d := range s.Files.Desk.TimeSaves() {
		effs = append(effs, StartTimer{After: s.Editor.AutoSaveDelay, Fire: AutoSaveDue{SaveDue: d}})
	}
	return effs
}

// Due does what the timer m of Schedule is for.
func (s Saves) Due(m AutoSaveDue) []Effect {
	if s.Ask.MayDiscard() {
		s.Files.Desk.PutOff(m.SaveDue)
		return nil
	}
	if t := s.Files.Desk.TakeDue(m.SaveDue); t != nil {
		s.Files.Save(t)
	}
	return nil
}

// Reload reads the current file from the disk again, whatever is not saved.
func (s Saves) Reload() {
	t := s.Files.Desk.CurTab()
	if t == nil || t.Kind() != desk.TabText || t.Buf.Path == "" {
		return
	}
	if err := t.Reload(); err != nil {
		s.Files.Status.Fail(err)
		return
	}
	s.Files.Status.Info(msg.T(dict.Dict.ExReloaded))
}

// settleSaves does what follows from the files written in this round: the marks keep the
// lines they are on now (agentlink.State.SettleMarks), and the list of changes is read
// again.
func (a *State) settleSaves() []Effect {
	written := a.desk.TakeWritten()
	if len(written) == 0 {
		return nil
	}
	var effs []Effect
	for _, t := range written {
		effs = Batch(effs, a.Agents().did(a.link.SettleMarks(t)))
	}
	if a.desk.Diff().On() {
		effs = Batch(effs, a.Diffs().Reload())
	}
	return effs
}
