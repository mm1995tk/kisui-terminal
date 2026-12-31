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
	return nil, a.files().Save(t)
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
		effs = Batch(effs, a.linkDid(a.link.SettleMarks(t)))
	}
	if a.desk.Diff().On() {
		effs = Batch(effs, a.Diffs().Reload())
	}
	return effs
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
	a.files().SaveAs(t, v)
	return nil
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
	if t := a.desk.TakeDue(m.SaveDue); t != nil {
		a.files().Save(t)
	}
	return nil
}
