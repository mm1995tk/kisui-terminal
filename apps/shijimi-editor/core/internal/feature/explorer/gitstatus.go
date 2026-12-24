package explorer

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/worktree"
)

// LoadGitStatus records git status letters for files under the root,
// shown as VS Code-style decorations in the tree, and the paths that
// .gitignore matches.
func (t *Tree) LoadGitStatus() {
	t.Git = map[string]string{}
	t.ignored = map[string]bool{}
	var report *ctl.PrimaryGit
	defer func() { t.setReport(report) }()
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
	primaryGit := ctl.PrimaryGit{Status: map[string]string{}, Ignored: nil}
	report = &primaryGit
	budget := maxGitBytes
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
			abs := filepath.Join(topDir, strings.TrimSuffix(path, "/"))
			t.ignored[abs] = true
			if n := jsonLen(abs); len(report.Ignored) < maxGitMarks && budget >= n {
				budget -= n
				report.Ignored = append(report.Ignored, abs)
			}
			continue
		}
		if abs := filepath.Join(topDir, path); len(report.Status) < maxGitMarks && budget >= jsonLen(abs) {
			budget -= jsonLen(abs)
			report.Status[abs] = xy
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
		t.Git[abs] = letter
		for d := filepath.Dir(abs); len(d) >= len(topDir) && d != filepath.Dir(d); d = filepath.Dir(d) {
			if _, ok := t.Git[d]; !ok {
				t.Git[d] = "•"
			}
		}
	}
}

// maxGitMarks is how many entries each part of ctl.PrimaryGit has at most,
// like maxDiffFiles for the list of changes.
const maxGitMarks = 5000

// maxGitBytes is how many bytes the paths of ctl.PrimaryGit take in JSON at
// most in all, so that the line stays far under its limit however long the
// paths are.
const maxGitBytes = 1 << 20

// jsonLen is at most how many bytes s takes as a JSON string: a byte that JSON
// escapes (a control character, ", \, <, > and &, or one that is not UTF-8)
// takes up to 6.
func jsonLen(s string) int {
	n := 2
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1, r < 0x20, r == '"', r == '\\', r == '<', r == '>', r == '&', r == 0x2028, r == 0x2029:
			n += 6
		default:
			n += size
		}
		i += size
	}
	return n
}

// setReport keeps the status for a GUI, and the value already kept when the
// status is the same.
func (t *Tree) setReport(r *ctl.PrimaryGit) {
	if r != nil {
		slices.Sort(r.Ignored)
	}
	if !reflect.DeepEqual(r, t.report) {
		t.report = r
	}
}

// GitReport is the git status of the folder of the tree for a GUI, or nil when
// the folder is not in a git repository.
func (t *Tree) GitReport() *ctl.PrimaryGit { return t.report }
