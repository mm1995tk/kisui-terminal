package core

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/ctl"
)

// maxDiffFiles is the most files ChangesReport tells (kisui-terminal's
// docs/design/gui-protocol.md): a longer list is cut so that the line stays far under
// the limit of one line that "kisui serve" reads, which drops a longer line
// whole.
const maxDiffFiles = 5000

// ChangesReport is the CHANGES list for the GUI that shows it in its sidebar
// (GUIFront.SetChanges): non-nil while the diff mode is on and the GUI lists its base (HEAD, or the PR with GUIFront.SetChangesPR), nil
// otherwise (nothing to tell, or the shj shows the list itself). loading is
// true while the list is being read after the diff mode was opened; there is
// nothing to tell yet. At most maxDiffFiles files are told; the rest is cut.
func (a *Core) ChangesReport() (d *ctl.PrimaryDiff, loading bool) {
	g := &a.Gd
	if !g.On || !a.GUI.changesFor(g.Base) {
		return nil, false
	}
	if g.Loading {
		return nil, true
	}
	top := a.GitTopDir()
	primaryDiff := ctl.PrimaryDiff{
		Files:    make([]ctl.DiffFile, 0, min(len(g.Files), maxDiffFiles)),
		Selected: "",
		Base:     "",
		Right:    "",
	}
	d = &primaryDiff
	pr := g.Base == BasePR
	for _, f := range g.Files[:min(len(g.Files), maxDiffFiles)] {
		d.Files = append(d.Files, ctl.DiffFile{
			Path:    filepath.Join(top, f.Path()),
			Status:  f.Status,
			Added:   f.Added,
			Deleted: f.Deleted,
			Viewed:  pr && a.Review.Viewed[f.Path()],
			Marks:   a.MarkCount(filepath.Join(top, f.Path())),
		})
	}
	if pr {
		d.Base = ctl.BasePR
		if g.RightSide() == RightHead {
			d.Right = ctl.RightHead
		}
	}
	if t := a.CurText(); t != nil && a.DiffFileOf(t) != nil {
		d.Selected = t.Buf.Path
	}
	return d, false
}
