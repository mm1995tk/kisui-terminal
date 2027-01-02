package review

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"

// Parts is what PartsForTest gives.
type Parts struct {
	Num     *int
	Threads *[]*prdata.Thread
	Pending *[]*prdata.Thread
	Viewed  *map[string]bool
	Sync    *prdata.Sync
	Seq     *int
}

// PartsForTest is the parts of s that only its operations change, for the tests of other
// packages.
func PartsForTest(s *State) Parts {
	return Parts{Num: &s.num, Threads: &s.threads, Pending: &s.pending, Viewed: &s.viewed, Sync: &s.sync, Seq: &s.seq}
}
