package ops

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
)

// Completions puts the candidates of the completion list that are accepted into the text.
type Completions struct {
	desk    *desk.State
	keys    *editkeys.State // repeats them
	snippet *snippet.State  // fills in one that is a snippet
}

// NewCompletions is what puts an accepted candidate into the text.
func NewCompletions(desk *desk.State, keys *editkeys.State, snippet *snippet.State) Completions {
	return Completions{desk: desk, keys: keys, snippet: snippet}
}

// Insert puts the accepted candidate into the current tab, as a step that "." repeats.
func (x Completions) Insert(in lspui.Insert) {
	b := x.desk.CurText().Buf
	x.desk.Follow()
	if in.Snippet {
		x.snippet.Start(b, in.Start, in.Text)
		return
	}
	x.keys.InsertCompletion(b, in.Start, in.Text)
}
