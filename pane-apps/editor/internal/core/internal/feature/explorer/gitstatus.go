package explorer

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
)

// LoadGitStatus records git status letters for files under the root,
// shown as VS Code-style decorations in the tree, and the paths that
// .gitignore matches.
func (t *Tree) LoadGitStatus() {
	t.git = map[string]string{}
	t.ignored = map[string]bool{}
	topDir, err := worktree.Top(t.root.Path)
	if err != nil {
		return
	}
	// --ignored=matching lists an ignored directory as one entry instead of
	// every file under it. Git before 2.18 lacks it; fall back to no ignores.
	out, err := extcmd.Run(t.root.Path, nil, "git", "status", "--porcelain", "--untracked-files=all", "--ignored=matching", "-z")
	if err != nil {
		out, err = extcmd.Run(t.root.Path, nil, "git", "status", "--porcelain", "--untracked-files=all", "-z")
		if err != nil {
			return
		}
	}
	parts := strings.Split(string(out), "\x00")
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if len(p) < 4 {
			continue
		}
		xy, path := p[:2], p[3:]
		if xy[0] == 'R' || xy[0] == 'C' {
			i++ // the original path follows
		}
		if xy == "!!" {
			t.ignored[filepath.Join(topDir, strings.TrimSuffix(path, "/"))] = true
			continue
		}
		letter := "M"
		switch {
		case xy == "??":
			letter = "U"
		case xy[0] == 'A':
			letter = "A"
		case xy[0] == 'D' || xy[1] == 'D':
			letter = "D"
		case xy[0] == 'R':
			letter = "R"
		}
		abs := filepath.Join(topDir, path)
		t.git[abs] = letter
		for d := filepath.Dir(abs); len(d) >= len(topDir) && d != filepath.Dir(d); d = filepath.Dir(d) {
			if _, ok := t.git[d]; !ok {
				t.git[d] = "•"
			}
		}
	}
}
