package state

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// save writes the current file, asking for a name when it has none.
func (a *State) save() []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	if t.Buf.Path == "" {
		return a.saveAs()
	}
	return a.saveTab(t)
}

func (a *State) saveTab(t *Tab) []Effect {
	if !a.writeTab(t) {
		return nil
	}
	return Batch(a.settleMarks(t), a.afterSave())
}

// writeTab writes t to its file and tells the language servers. The answer
// is false when it could not be written (the reason is on the status line).
func (a *State) writeTab(t *Tab) bool {
	if err := t.Buf.Save(); err != nil {
		a.status.Fail(err)
		return false
	}
	cs, _ := a.clientsFor(t)
	a.SyncLSP()
	for _, c := range cs {
		c.DidSave(t.Buf.Path)
	}
	a.explorer.LoadGitStatus()
	a.status.Info(msg.T1(dict.Dict.Saved, a.Rel(t.Buf.Path)))
	return true
}

// saveAll writes every changed file. The answer is the writes of the marks
// file for the marks whose lines moved (settleMarks).
func (a *State) saveAll() []Effect {
	n := 0
	var marks []Effect
	for _, t := range a.tabs.All() {
		if t.dirty() && t.Buf.Path != "" {
			if !a.writeTab(t) {
				return marks
			}
			marks = Batch(marks, a.settleMarks(t))
			n++
		}
	}
	a.status.Info(msg.T1(dict.Dict.SavedMany, n))
	return marks
}

func (a *State) saveAs() []Effect {
	t := a.CurText()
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

func (a *State) saveTo(t *Tab, v string) []Effect {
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
	isNew := t.Buf.Path != v
	t.Buf.SetPath(v)
	t.Hl = syntax.NewHighlighter(v)
	cmd := a.saveTab(t)
	if isNew {
		a.attachLSP(t)
	}
	a.explorer.Refresh()
	a.explorer.Reveal(v)
	return cmd
}

// noTimer is the Tab.AutoVer of a tab whose timer fired without saving, so that
// ScheduleAutoSave starts another. No buffer has it as its version.
const noTimer = -1

// ScheduleAutoSave starts a timer for every named tab edited since the last
// call. The timer is ignored if the buffer changed again before it fires. While
// the person is asked about discarding the changes none is started, and the first
// call after they are kept makes up for it.
func (a *State) ScheduleAutoSave() []Effect {
	if !a.cfg.Editor.AutoSave || a.mayDiscard() {
		return nil
	}
	var effs []Effect
	for _, t := range a.tabs.All() {
		if !t.dirty() || t.Buf.Path == "" || t.AutoVer == t.Buf.Version {
			continue
		}
		t.AutoVer = t.Buf.Version
		effs = append(effs, StartTimer{After: a.cfg.Editor.AutoSaveDelay, Fire: AutoSaveDue{tab: t, ver: t.Buf.Version}})
	}
	return effs
}

func (a *State) handleAutoSave(m AutoSaveDue) []Effect {
	t := m.tab
	if a.mayDiscard() {
		if t.AutoVer == m.ver {
			t.AutoVer = noTimer
		}
		return nil
	}
	if !t.dirty() || t.Buf.Version != m.ver || t.Buf.Path == "" || !slices.Contains(a.tabs.All(), t) {
		return nil
	}
	if t.Buf.DiskChanged() {
		return nil // never overwrite another process's change silently
	}
	return a.saveTab(t)
}
