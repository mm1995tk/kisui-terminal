package pullreq

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
)

// Parts is what PartsForTest gives.
type Parts struct {
	Root *string
	Repo *worktree.Repo
}

// PartsForTest is the parts of s that are set when the folder opens, for tests that put it
// in another folder or on another branch.
func PartsForTest(s *State) Parts { return Parts{Root: &s.root, Repo: &s.repo} }
