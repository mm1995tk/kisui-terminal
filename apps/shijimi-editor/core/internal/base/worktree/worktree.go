// Package worktree finds the git work tree a folder is in.
package worktree

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/extcmd"
)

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
