package state

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// What saves a file says on the status line how it went, and gives the reason when a
// file could not be written to a caller that goes on only when it was.

// shown is the Effects of a save whose caller does not ask how it went.
func shown(effs []Effect, _ error) []Effect { return effs }

// errUnnamed is the reason a text without a file name was not written: the person has to
// give it a name first. It is never shown.
var errUnnamed = errors.New("the text has no file name")

// save writes the current file, asking for a name when it has none. Until the name is
// given its changes are not written, which is errUnnamed.
func (a *State) save() ([]Effect, error) {
	t := a.desk.CurText()
	if t == nil {
		return nil, nil
	}
	if t.Buf.Path == "" {
		effs := a.saveAs()
		if t.Dirty() {
			return effs, errUnnamed
		}
		return effs, nil
	}
	return a.saveTab(t)
}

// saveTab writes t to its file, and does what follows from it.
func (a *State) saveTab(t *desk.Tab) ([]Effect, error) {
	if err := a.writeTab(t); err != nil {
		return nil, err
	}
	return Batch(a.linkDid(a.link.SettleMarks(t)), a.afterSave()), nil
}

// writeTab writes t to its file and tells the language servers.
func (a *State) writeTab(t *desk.Tab) error {
	if err := t.Buf.Save(); err != nil {
		a.status.Fail(err)
		return err
	}
	a.lang.Saved(a.desk.All(), t)
	a.explorer.LoadGitStatus()
	a.status.Info(msg.T1(dict.Dict.Saved, a.Rel(t.Buf.Path)))
	return nil
}

// saveAll writes every changed file that has a name, up to the first that cannot be written. The
// Effects are the writes of the marks file for the marks whose lines moved
// (agentlink.State.SettleMarks).
func (a *State) saveAll() ([]Effect, error) {
	n := 0
	var marks []Effect
	for _, t := range a.desk.All() {
		if t.Dirty() && t.Buf.Path != "" {
			if err := a.writeTab(t); err != nil {
				return marks, err
			}
			marks = Batch(marks, a.linkDid(a.link.SettleMarks(t)))
			n++
		}
	}
	a.status.Info(msg.T1(dict.Dict.SavedMany, n))
	return marks, nil
}

func (a *State) saveAs() []Effect {
	t := a.desk.CurText()
	if t == nil {
		return nil
	}
	if t.Buf.ReadOnly {
		a.status.Fail(msg.Err(dict.Dict.BufferReadOnly))
		return nil
	}
	initial := a.explorer.TargetDir() + string(filepath.Separator)
	if t.Buf.Path != "" {
		initial = t.Buf.Path
	}
	return a.pal.Ask(msg.T(dict.Dict.SaveAs), initial, func(v string) []Effect {
		return a.saveTo(t, v)
	})
}

func (a *State) saveTo(t *desk.Tab, v string) []Effect {
	if t.Buf.ReadOnly {
		// the HEAD view of diff mode: it is no file, and naming it one would end the view
		a.status.Fail(msg.Err(dict.Dict.BufferReadOnly))
		return nil
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(a.root, v)
	}
	isNew := t.SaveAs(v)
	cmd := shown(a.saveTab(t))
	if isNew {
		a.attachLSP(t)
	}
	a.explorer.Refresh()
	a.explorer.Reveal(v)
	return cmd
}

// ScheduleAutoSave starts a timer for every named tab edited since the last
// call. The timer is ignored if the buffer changed again before it fires. While
// the person is asked about discarding the changes none is started, and the first
// call after they are kept makes up for it.
func (a *State) ScheduleAutoSave() []Effect {
	if !a.cfg.Editor.AutoSave || a.ask.MayDiscard() {
		return nil
	}
	var effs []Effect
	for _, d := range a.desk.TimeSaves() {
		effs = append(effs, StartTimer{After: a.cfg.Editor.AutoSaveDelay, Fire: AutoSaveDue{SaveDue: d}})
	}
	return effs
}

func (a *State) handleAutoSave(m AutoSaveDue) []Effect {
	if a.ask.MayDiscard() {
		a.desk.PutOff(m.SaveDue)
		return nil
	}
	t := a.desk.TakeDue(m.SaveDue)
	if t == nil {
		return nil
	}
	return shown(a.saveTab(t))
}
