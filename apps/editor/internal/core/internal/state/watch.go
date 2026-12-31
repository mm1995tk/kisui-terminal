package state

import (
	"time"
)

// watchInterval is how often open files are compared with the disk.
const watchInterval = time.Second

// WatchTimer schedules the next WatchTick.
func WatchTimer() Effect { return StartTimer{After: watchInterval, Fire: WatchTick{}} }

// Begin is what the UI starts with once it is there: the look at the files on disk,
// and waiting for the language servers. A field has no files, and one file open by
// itself has no servers.
func (a *State) Begin() []Effect {
	var effs []Effect
	if !a.isField() {
		effs = append(effs, WatchTimer())
	}
	if !a.single {
		effs = append(effs, WaitLSP{From: a.lang.Events()})
	}
	return effs
}

// handleWatch runs one WatchTick and schedules the next.
func (a *State) handleWatch() []Effect {
	if a.single {
		a.checkDiskChanges()
		return []Effect{WatchTimer()}
	}
	reload := a.checkDiskChanges()
	a.explorer.Tick(reload)
	return Batch([]Effect{WatchTimer()}, a.comparing().diffDid(a.desk.Diff().Tick(reload)))
}

// checkDiskChanges follows edits other processes (e.g. an AI agent) made to
// open files, unless the settings leave the files alone.
func (a *State) checkDiskChanges() (reloaded bool) {
	if !a.cfg.Editor.WatchFiles {
		return false
	}
	outs, reloaded := a.desk.FollowDisk()
	a.files().Did(outs)
	return reloaded
}
