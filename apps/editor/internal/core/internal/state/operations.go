package state

import (
	"maps"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
)

// The operations of the editor that have a name: the menu of Space (feature/spacemenu), the
// palette (feature/palette) and [keys.*] of config.toml say what they do by it, and know
// nothing of how it is done. Each part of the editor lists its own beside what they call; the
// others are ":" commands (feature/excmd).

// operations is what operations do, by name.
type operations map[string]func(a *State) []event.Effect

// named is every operation. It is built in init, because an operation can open the menu or
// the palette, which run others through it.
var named operations

func init() {
	named = operations{}
	for _, part := range []operations{deskOperations, editOperations, layoutOperations, treeOperations, languageOperations, agentOperations, diffOperations, reviewOperations} {
		for name := range part {
			if named[name] != nil {
				panic("two operations are called " + name)
			}
		}
		maps.Copy(named, part)
	}
}

// operate does what a row of the menu or of the palette does: the operation called name, or
// without one the ":" command line.
func (a *State) operate(name, line string) []event.Effect {
	if name != "" {
		return named[name](a)
	}
	return a.ExecCommand(line)
}

// quiet is an operation that leaves nothing for the UI to run.
func quiet(do func(a *State)) func(*State) []event.Effect {
	return func(a *State) []event.Effect { do(a); return nil }
}
