package state

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
)

// watchInterval is how often open files are compared with the disk.
const watchInterval = time.Second

// WatchTimer schedules the next WatchTick.
func WatchTimer() event.Effect {
	return event.StartTimer{After: watchInterval, Fire: event.WatchTick{}}
}

// Begin is what the UI starts with once it is there: the look at the files on disk,
// and waiting for the language servers. A field has no files, and one file open by
// itself has no servers.
func (a *State) Begin() []event.Effect {
	var effs []event.Effect
	if a.embedded == nil {
		effs = append(effs, WatchTimer())
	}
	if !a.single {
		effs = append(effs, event.WaitLSP{From: a.lang.Events()})
	}
	return effs
}

// handleWatch runs one WatchTick and schedules the next. It follows the edits other
// processes (e.g. an AI agent) made to open files, unless the settings leave the files
// alone.
func (a *State) handleWatch() []event.Effect {
	reloaded := false
	if a.settings.Config.Editor.WatchFiles {
		var outs []desk.Outcome
		outs, reloaded = a.desk.FollowDisk()
		a.files().Did(outs)
	}
	if a.single {
		return []event.Effect{WatchTimer()}
	}
	a.explorer.Tick(reloaded)
	return event.Batch([]event.Effect{WatchTimer()}, a.comparing().DiffDid(a.desk.Diff().Tick(reloaded)))
}
