package state

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// watchInterval is how often open files are compared with the disk.
const watchInterval = time.Second

// WatchTimer schedules the next WatchTick.
func WatchTimer() Effect { return StartTimer{After: watchInterval, Fire: WatchTick{}} }

// handleWatch runs one WatchTick and schedules the next.
func (a *State) handleWatch() []Effect {
	if a.single {
		a.checkDiskChanges()
		return []Effect{WatchTimer()}
	}
	reload := a.checkDiskChanges()
	a.explorer.Tick(reload)
	return Batch([]Effect{WatchTimer()}, a.diffDid(a.gd.Tick(reload)))
}

// checkDiskChanges follows edits other processes (e.g. an AI agent) made to
// open files. A clean buffer is reloaded; a buffer with unsaved edits is left
// alone and the user decides: :reload takes the disk version, saving keeps
// theirs.
func (a *State) checkDiskChanges() (reloaded bool) {
	if !a.cfg.Editor.WatchFiles {
		return false
	}
	var reloadedTabs, conflicts []*Tab
	for _, t := range a.tabs.All() {
		if t.Kind() != TabText {
			continue
		}
		if !t.Buf.DiskChanged() {
			t.conflict = false
			continue
		}
		if t.dirty() {
			if !t.conflict {
				t.conflict = true
				conflicts = append(conflicts, t)
			}
			continue
		}
		if err := t.reload(); err != nil {
			a.status.Fail(err)
			continue
		}
		reloadedTabs = append(reloadedTabs, t)
	}
	switch {
	case len(conflicts) > 0:
		a.status.Msg, a.status.Err = msg.Cat(msg.T(dict.Dict.WatchChanged), a.Rel(conflicts[0].Buf.Path), msg.T(dict.Dict.WatchChangedHow)), true
	case len(reloadedTabs) > 0:
		a.status.Info(msg.T1(dict.Dict.WatchReflected, a.Rel(reloadedTabs[0].Buf.Path)))
	}
	return len(reloadedTabs) > 0
}
