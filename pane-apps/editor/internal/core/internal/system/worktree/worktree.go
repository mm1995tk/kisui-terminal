// Package worktree finds the git work tree a folder is in, and its branch.
package worktree

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
)

// Repo is what the editor remembers of the git repository its folder is in.
// Outside one, both are "".
type Repo struct {
	Top    string // the top of the work tree (Top)
	Branch string // the branch checked out, when it was last read (ReadBranch)
}

// Read finds the repository that holds dir.
func Read(dir string) Repo {
	top, _ := Top(dir) // "" outside a repository
	r := Repo{Top: top, Branch: ""}
	r.ReadBranch(dir)
	return r
}

// ReadBranch reads the branch checked out in dir again. When git does not
// answer, the last one stays.
func (r *Repo) ReadBranch(dir string) {
	if out, err := extcmd.Run(dir, nil, "git", "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		r.Branch = strings.TrimSpace(string(out))
	}
}

// TopOr is the top of the work tree, or dir outside a repository.
func (r *Repo) TopOr(dir string) string {
	if r.Top != "" {
		return r.Top
	}
	return dir
}

// Top returns the top of the git work tree that holds dir. git prints the
// top with symbolic links resolved (on macOS /var/... becomes /private/var/...),
// but the tree and the buffers keep the paths as the project was opened, so
// the top is written in dir's spelling whenever dir lies under it through
// links. When it does not (a link into the middle of a repository), the
// resolved top is returned.
func Top(dir string) (string, error) {
	out, err := extcmd.Run(dir, nil, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	top := strings.TrimSpace(string(out))
	realTop, err1 := filepath.EvalSymlinks(top)
	realDir, err2 := filepath.EvalSymlinks(dir)
	if err1 != nil || err2 != nil {
		return top, nil
	}
	rel, err := filepath.Rel(realTop, realDir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return top, nil
	}
	cand := filepath.Clean(dir)
	if rel != "." {
		for range strings.SplitSeq(rel, string(filepath.Separator)) {
			cand = filepath.Dir(cand)
		}
	}
	if r, err := filepath.EvalSymlinks(cand); err == nil && r == realTop {
		return cand, nil
	}
	return top, nil
}
