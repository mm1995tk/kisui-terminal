package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Edits makes edits in files that it opens for them, because a language server or the
// project search asks for them.
type Edits struct {
	files  stage.Files
	agent  *agent.State // knows whether there is a tour
	status *statusline.State
	root   string // the folder that a path is told from
}

// edits is what edits files that need not be open.
func (a *State) edits() Edits {
	return Edits{files: a.files(), agent: a.link.Agent(), status: &a.status, root: a.root}
}

// refusedByTour reports whether there is a tour, which allows no edits, and
// tells the person so. What opens a file and edits it at once asks this first:
// the lock of round has not come to that file yet.
func (x Edits) refusedByTour() bool {
	if x.agent.Tour() == nil {
		return false
	}
	x.status.Fail(msg.Err(dict.Dict.ReadOnlyInTour))
	return true
}

// apply makes the edits we, each in its file, which is opened for it.
func (x Edits) apply(we lspdata.WorkspaceEdit) {
	files, n := 0, 0
	for uri, edits := range we {
		path := lspdata.Path(uri)
		t, _ := x.files.OpenText(path)
		if t == nil {
			continue
		}
		t.Buf.ApplyEdits(lspdata.EditsIn(t.Buf, edits))
		files++
		n += len(edits)
	}
	x.status.Info(msg.T2(dict.Dict.LSPApplied, files, n))
}

// replace replaces the lines found in files. Each file is opened as a buffer
// and edited in memory as one undo step; nothing is written to disk until the
// user saves, so Ctrl+Z / u reverts it.
func (x Edits) replace(files []search.FileHits) search.Edited {
	var done search.Edited
	for _, f := range files {
		t, ok := x.files.OpenText(f.Path)
		if !ok {
			done.NotOpened(paths.RelTo(x.root, f.Path))
			continue
		}
		if t == nil {
			continue
		}
		if edits := done.Plan(f, t.Buf.Lines); len(edits) > 0 {
			t.Buf.ApplyEdits(edits)
		}
	}
	return done
}
