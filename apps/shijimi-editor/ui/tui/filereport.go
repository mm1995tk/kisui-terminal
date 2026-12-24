package tui

import (
	"reflect"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// fileReport is the file the primary shj reports to kisui-terminal.
type fileReport struct {
	to   func(core.PrimaryFile) // SetFileReporter
	last core.PrimaryFile       // what to was last called with
	done bool                   // to has been called
}

// SetFileReporter sets what is told the state of this shj: the file of the
// focused tab (the absolute path of a text or an image, also while a diff or a
// preview of it is shown, or "" when there is no tab) and, when the GUI shows
// the CHANGES of the diff mode (SetChangesInGUI), the list of changes. It is
// called once at the start and then each time that changes. The GUI's file
// tree lights the row of the file and its sidebar lists the changes (the shj in
// the primary terminal of a GUI workspace reports it to kisui serve).
func (a *App) SetFileReporter(f func(core.PrimaryFile)) {
	a.report.to = f
	a.report.last, a.report.done = core.PrimaryFile{
		File:       "",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	}, false
}

// reportFile tells the reporter the state when it is not the one it was last
// told. While the changes are loading it waits, so that the GUI does not
// show an empty list for a moment.
func (a *App) reportFile() {
	if a.report.to == nil {
		return
	}
	file := ""
	if t := a.core.Cur(); t != nil {
		file = t.Path()
	}
	d, loading := a.core.ChangesReport()
	if loading {
		return
	}
	var git *core.PrimaryGit
	if a.core.Explorer != nil {
		git = a.core.Explorer.GitReport()
	}
	pf := core.PrimaryFile{
		File:       file,
		Diff:       d,
		Restricted: a.core.Trust.Restricted,
		Git:        git,
	}
	if a.report.done && reflect.DeepEqual(pf, a.report.last) {
		return
	}
	a.report.done, a.report.last = true, pf
	a.report.to(pf)
}
