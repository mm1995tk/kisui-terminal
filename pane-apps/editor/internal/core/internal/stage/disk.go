package stage

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Servers opens the texts of the editor on the language servers of their languages, which
// single-file mode does without.
type Servers struct {
	Lang   *language.State
	Status *statusline.State // says which of them did not start
	Single bool              // single-file mode
}

// Attach opens t on the language servers of its language. In single-file mode t only gets
// the indent of its language.
func (s Servers) Attach(t *desk.Tab) {
	if s.Single {
		s.Lang.Indent(t)
		return
	}
	for _, err := range s.Lang.Attach(t) {
		s.Status.Fail(err)
	}
}

// Restart starts the language servers of the open files ts again.
func (s Servers) Restart(ts []*desk.Tab) {
	s.Lang.Restart()
	for _, t := range ts {
		if t.Kind() == desk.TabText {
			s.Attach(t)
		}
	}
	s.Status.Info(msg.T(dict.Dict.ExLSPRestarted))
}

// Disk writes the texts of the desk to their files, with what must follow it: the language
// servers and the file tree know what was written, and the status line says how it went.
// Whoever can write a file has one.
type Disk struct {
	Desk    *desk.State
	Servers Servers
	Tree    *explorer.Tree
	Status  *statusline.State
	Root    string // the folder that a path is told from
}

// Save writes t to its file and tells who follows it. The status line says how it went.
func (d Disk) Save(t *desk.Tab) error {
	if err := d.Desk.Save(t); err != nil {
		d.Status.Fail(err)
		return err
	}
	d.saved(t)
	d.Status.Info(msg.T1(dict.Dict.Saved, paths.RelTo(d.Root, t.Buf.Path)))
	return nil
}

// SaveAll writes every changed file that has a name, up to the first that cannot be written.
func (d Disk) SaveAll() error {
	ts, err := d.Desk.SaveAll()
	d.saved(ts...)
	if err != nil {
		d.Status.Fail(err)
		return err
	}
	d.Status.Info(msg.T1(dict.Dict.SavedMany, len(ts)))
	return nil
}

// SaveAs writes t to path, which is its name from then on.
func (d Disk) SaveAs(t *desk.Tab, path string) {
	isNew := t.SaveAs(path)
	d.Save(t)
	if isNew {
		d.Servers.Attach(t)
	}
	d.Tree.Refresh()
	d.Tree.Reveal(path)
}

// saved tells who follows the files on disk that ts were written.
func (d Disk) saved(ts ...*desk.Tab) {
	for _, t := range ts {
		d.Servers.Lang.Saved(d.Desk.All(), t)
	}
	if len(ts) > 0 {
		d.Tree.LoadGitStatus()
	}
}
