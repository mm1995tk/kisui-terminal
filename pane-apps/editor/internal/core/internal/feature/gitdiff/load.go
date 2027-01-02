package gitdiff

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Loaded is the list of changed files Load found, for the diff mode of
// generation Gen and the sides Base <- Right.
type Loaded struct {
	Gen      int
	Base     string
	Right    string
	Head     string
	Rev      string
	Pr       *prdata.Info
	Files    []*diff.File
	Stale    map[string]bool
	StaleAll bool
	Drift    HeadDrift
	Err      error
}

// Load lists the files changed from base (or the base of the pull request
// pr) to right (the working tree, or HEAD) in the repository at root, for the
// diff mode of generation gen. Files git does not track are changes of the
// working tree only.
func Load(gen int, root, base, right string, pr *prdata.Info) Loaded {
	rev := EmptyTree
	if out, err := extcmd.Run(root, nil, "git", "rev-parse", "--verify", "-q", "HEAD"); err == nil {
		rev = strings.TrimSpace(string(out))
	}
	headRev := rev
	var shownPR *prdata.Info
	var stale map[string]bool
	staleAll := false
	drift := noDrift()
	// msgOf is what was found so far, with err when the listing stopped
	msgOf := func(files []*diff.File, err error) Loaded {
		return Loaded{
			Gen:      gen,
			Base:     base,
			Right:    right,
			Head:     headRev,
			Rev:      rev,
			Pr:       shownPR,
			Files:    files,
			Stale:    stale,
			StaleAll: staleAll,
			Drift:    drift,
			Err:      err,
		}
	}
	head := right == RightHead
	if head && base != BasePR {
		return msgOf(nil, msg.Err(dict.Dict.DiffNoPR)) // HEAD <- HEAD is no pair
	}
	if base == BasePR {
		if pr == nil {
			return msgOf(nil, msg.Err(dict.Dict.DiffNoPR))
		}
		ref := "origin/" + pr.BaseRefName
		if _, err := extcmd.Run(root, nil, "git", "rev-parse", "--verify", "-q", ref); err != nil {
			ref = pr.BaseRefName
		}
		mb, err := extcmd.Run(root, nil, "git", "merge-base", ref, "HEAD")
		if err != nil {
			return msgOf(nil, err)
		}
		shownPR, rev = pr, strings.TrimSpace(string(mb))
	}
	args := []string{"diff", rev}
	if head {
		args = append(args, headRev)
	}
	out, err := extcmd.Run(root, nil, "git", append(args, "--no-color", "--no-ext-diff", "-M")...)
	if err != nil {
		return msgOf(nil, err)
	}
	files := diff.Parse(string(out))
	topDir, _ := worktree.Top(root)
	if base == BasePR {
		// the files whose right side differs from the pull request's head commit
		stale = map[string]bool{}
		args := []string{"diff", "--name-only", "--no-renames", "-z", pr.HeadRefOid}
		if head {
			args = append(args, headRev)
		}
		if names, err := extcmd.Run(root, nil, "git", args...); err == nil {
			for p := range strings.SplitSeq(string(names), "\x00") {
				if p != "" {
					stale[p] = true
				}
			}
		} else {
			staleAll = true // the head commit is not here (yet)
		}
	}
	if !head {
		if untracked, err := extcmd.Run(root, nil, "git", "ls-files", "--others", "--exclude-standard", "--full-name", "-z", ":/"); err == nil {
			for p := range strings.SplitSeq(string(untracked), "\x00") {
				if p == "" {
					continue
				}
				if f := UntrackedFile(filepath.Join(topDir, p), p); f != nil {
					files = append(files, f)
					if stale != nil {
						stale[p] = true
					}
				}
			}
		}
	}
	if base == BaseHead || head {
		drift = DriftOf(root, shownPR)
	}
	return msgOf(files, nil)
}

// UntrackedFile returns the diff of an untracked file: every line added.
func UntrackedFile(abs, rel string) *diff.File {
	file := diff.File{
		NewPath: rel,
		Status:  "added",
		OldPath: "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}
	f := &file
	// a symlink is not followed: git keeps the path it points to as its content
	st, err := os.Lstat(abs)
	if err != nil || st.IsDir() {
		return nil
	}
	var data []byte
	switch {
	case st.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(abs)
		if err != nil {
			return nil
		}
		data = []byte(target)
	case !st.Mode().IsRegular():
		return nil
	default:
		const limit = 1 << 20
		if st.Size() > limit {
			f.Status = "binary"
			return f
		}
		b, ok := regular.Read(abs, limit)
		if !ok {
			// it grew past the limit, or is no longer a regular file
			f.Status = "binary"
			return f
		}
		data = b
	}
	if bytes.IndexByte(data, 0) >= 0 {
		f.Status = "binary"
		return f
	}
	text := strings.TrimSuffix(string(data), "\n")
	lines := strings.Split(text, "\n")
	var added []diff.Line
	for i, l := range lines {
		added = append(added, diff.Line{
			Kind:  diff.Add,
			Text:  l,
			NewNo: i + 1,
			OldNo: 0,
		})
	}
	f.Hunks = []diff.Hunk{{Header: fmt.Sprintf("@@ -0,0 +1,%d @@", len(lines)), Lines: added}}
	f.Added = len(lines)
	return f
}
