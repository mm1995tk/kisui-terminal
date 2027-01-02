package language

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"

// ServersForTest is the connection to the servers of s, for tests: they put servers of
// their own in the place of the real ones.
func ServersForTest(s *State) *lsp.Manager { return s.servers }
