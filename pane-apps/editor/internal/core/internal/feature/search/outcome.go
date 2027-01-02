package search

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
)

// Outcome is something that happened in the search window and that the rest of
// the editor acts on. The window itself opens no file, edits no text, starts no
// timer and writes no status line: its methods change its own state and give
// back what is left to do, in order. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Typed says that a condition was typed into: when After has passed, give it
// to Panel.Settled, which starts the search unless more was typed since.
type Typed struct {
	After time.Duration
	seq   int64
}

// Wanted is a search to run off the main loop: call Run there and give what it
// returns to Panel.Take.
type Wanted struct {
	seq       int64
	opts      Opts
	cancelled func() bool // a newer search was started
}

// Chosen is the match to show in the editor, and what was searched for.
type Chosen struct {
	Path string
	Hit  match.Hit
	Cond match.Cond
}

// Replace is the replacement the person asked for: open each file, make its
// edits (Edited.Plan), and give what came of it to Panel.Replaced, which says
// what follows.
type Replace struct {
	Files []FileHits
	then  *next // nil: nothing is searched again
}

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Typed) isOutcome()   {}
func (Wanted) isOutcome()  {}
func (Chosen) isOutcome()  {}
func (Replace) isOutcome() {}
func (Notice) isOutcome()  {}

// refused is the Notice of something that was not done.
func refused(why msg.Msg) []Outcome { return []Outcome{Notice{Msg: why, Bad: true}} }

// Found is what a search (Wanted) found.
type Found struct {
	seq int64
	res Result
}

// Run searches the folder root. open has the lines of the open files
// (Project). It touches nothing of the window, so it may run on any goroutine.
func (w Wanted) Run(root string, open map[string][]string) Found {
	return Found{seq: w.seq, res: Project(root, w.opts, open, w.cancelled)}
}

// FileHits is the lines to replace in one file.
type FileHits struct {
	Path string
	hits []*Hit
}

// byFile groups hits by their file, in the order the files first come.
func byFile(hits []*Hit) []FileHits {
	var files []FileHits
	at := map[string]int{}
	for _, h := range hits {
		i, ok := at[h.Path]
		if !ok {
			i = len(files)
			at[h.Path] = i
			files = append(files, FileHits{Path: h.Path, hits: nil})
		}
		files[i].hits = append(files[i].hits, h)
	}
	return files
}

// Edited is what came of a Replace. The zero value is the start; each file goes
// through Plan, or NotOpened.
type Edited struct {
	lines, files, stale int
	notOpened           []string // as they are shown
}

// NotOpened counts a file that could not be opened. name is how it is shown.
func (e *Edited) NotOpened(name string) { e.notOpened = append(e.notOpened, name) }

// Plan gives the edits of f against cur, the lines the file has now, and
// counts them. Lines that changed since the search are left as they are.
func (e *Edited) Plan(f FileHits, cur [][]rune) []buffer.Edit {
	edits, replaced, stale := HitEdits(f.hits, cur)
	e.stale += stale
	if len(edits) > 0 {
		e.lines += replaced
		e.files++
	}
	return edits
}

// next is where the cursor goes after one line was replaced and the project
// searched again.
type next struct {
	at  int    // the cursor before the replacement
	key string // the replaced line; if it still matches, move past it
}
