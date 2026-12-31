package gitdiff

import (
	"slices"
	"testing"
)

// r asks for the list again in the same way with and without a pull request: what is read
// with it is decided where the pull request is known (flow/pullreq).
func TestReloadKeyAsksOnly(t *testing.T) {
	for _, pr := range []bool{false, true} {
		var g State
		if pr {
			g.Show(BasePR, RightWork, pull(7, "b"))
		} else {
			g.Show(BaseHead, RightWork, nil)
		}
		gen := g.gen
		for _, key := range []string{"r", "R"} {
			if outs, _ := Keys.Run(&g, key); !slices.Equal(outs, []Outcome{Again{}}) || g.gen != gen {
				t.Errorf("%s with a pull request %v: %v, read %d times", key, pr, outs, g.gen-gen)
			}
		}
	}
}
