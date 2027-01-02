package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// stage is which region has the keys and which are shown.
func (a *State) stage() stage.Stage {
	return stage.Stage{Regions: &a.regions, UI: a.out.ui, Single: a.single}
}

// servers is what opens the texts on their language servers.
func (a *State) servers() stage.Servers {
	return stage.Servers{Lang: &a.lang, Status: &a.status, Single: a.single}
}

// disk is what writes the texts of the desk to their files.
func (a *State) disk() stage.Disk {
	return stage.Disk{Desk: &a.desk, Servers: a.servers(), Tree: a.explorer, Status: &a.status, Root: a.root}
}

// files is what shows and closes the files of the desk.
func (a *State) files() stage.Files {
	return stage.NewFiles(a.stage(), a.disk(), &a.editKeys, a.out.ui.ImageClosed)
}

// edits is what edits files that need not be open.
func (a *State) edits() stage.Edits { return stage.NewEdits(a.files(), a.link.Agent(), a.root) }

// DiffSides is the diff of a text with the cursor on one of its sides.
func (a *State) DiffSides() stage.DiffSides { return stage.NewDiffSides(a.files(), a.texts().Hang) }

// SetFocus moves the keys to f (always the editor in single-file mode).
func (a *State) SetFocus(f regions.Focus) []event.Effect {
	a.stage().Focus(f)
	return nil
}

// focusIn reports whether region f has the keys: it is the focused one and no
// floating window (palette, project search) is over it.
func (a *State) focusIn(f regions.Focus) bool { return a.regions.Focus() == f && !a.overlayOpen() }

// overlayOpen reports whether a floating window (palette or project search)
// has the keyboard.
func (a *State) overlayOpen() bool { return a.pal.Open() || a.search.Open() }
