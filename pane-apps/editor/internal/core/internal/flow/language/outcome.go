package language

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
)

// Outcome is something that follows from what was asked of the language servers or from
// what they said, and that the rest of the editor acts on. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Ask is a request to make off the main loop: what Run gives goes to State.Take. Nil is
// no answer.
type Ask struct {
	Run func(ctx context.Context) Reply
}

// Show is what follows in the editor from an answer of the server From.
type Show struct {
	From Server
	Outs []lspui.Outcome
}

// Formatted says that the text of Tab was formatted; Save, that it was in order to save it.
type Formatted struct {
	Tab  *desk.Tab
	Save bool
}

// ShowDocument is a file or a web page that a server wants shown.
type ShowDocument struct{ URI string }

// Failed is an error to tell the person.
type Failed struct{ Err error }

func (Ask) isOutcome()          {}
func (Show) isOutcome()         {}
func (Formatted) isOutcome()    {}
func (ShowDocument) isOutcome() {}
func (Failed) isOutcome()       {}

// Server is a server that answered, for what has to go back to it.
type Server struct{ c *lsp.Client }

// shown is what follows from an answer of c, nil when nothing does.
func shown(c *lsp.Client, outs []lspui.Outcome) []Outcome {
	if outs == nil {
		return nil
	}
	return []Outcome{Show{From: Server{c: c}, Outs: outs}}
}

func failed(err error) []Outcome { return []Outcome{Failed{Err: err}} }

func ask(run func(ctx context.Context) Reply) []Outcome { return []Outcome{Ask{Run: run}} }
