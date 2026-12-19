package tui

import (
	"reflect"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
)

// fileReport is the file the primary shj reports to kisui-terminal.
type fileReport struct {
	to   func(ctl.PrimaryFile) // SetFileReporter
	last ctl.PrimaryFile       // what to was last called with
	done bool                  // to has been called
}

// SetFileReporter sets what is told the state of this shj: the file of the
// focused tab (the absolute path of a text or an image, also while a diff or a
// preview of it is shown, or "" when there is no tab) and, when the GUI shows
// the CHANGES of the diff mode (SetChangesInGUI), the list of changes. It is
// called once at the start and then each time that changes. The GUI's file
// tree lights the row of the file and its sidebar lists the changes (the shj in
// the primary terminal of a GUI workspace reports it to kisui serve).
func (a *App) SetFileReporter(f func(ctl.PrimaryFile)) {
	a.report.to = f
	a.report.last, a.report.done = ctl.PrimaryFile{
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
	pf := ctl.PrimaryFile{
		File:       "",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	}
	if t := a.core.Cur(); t != nil {
		pf.File = t.Path()
	}
	d, loading := a.core.ChangesReport()
	if loading {
		return
	}
	pf.Diff = d
	pf.Restricted = a.core.Trust.Restricted
	if a.core.Explorer != nil {
		pf.Git = a.core.Explorer.GitReport()
	}
	if a.report.done && reflect.DeepEqual(pf, a.report.last) {
		return
	}
	a.report.done, a.report.last = true, pf
	a.report.to(pf)
}
