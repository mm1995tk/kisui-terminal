package gitdiff_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
)

// r asks for the list again in the same way with and without a pull request: what is read
// with it is decided where the pull request is known (flow/pullreq).
func TestReloadKeyAsksOnly(t *testing.T) {
	for _, pr := range []bool{false, true} {
		var g gitdiff.State
		if pr {
			g.Show(gitdiff.BasePR, gitdiff.RightWork, pull(7, "b"))
		} else {
			g.Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
		}
		gen := g.Gen()
		for _, key := range []string{"r", "R"} {
			if outs, _ := gitdiff.Keys.Run(&g, key); !slices.Equal(outs, []gitdiff.Outcome{gitdiff.Again{}}) || g.Gen() != gen {
				t.Errorf("%s with a pull request %v: %v, read %d times", key, pr, outs, g.Gen()-gen)
			}
		}
	}
}
