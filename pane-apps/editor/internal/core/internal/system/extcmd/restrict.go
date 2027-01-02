package extcmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// riskyGitKey matches the keys of a git config that name a command which the
// git the editor runs by itself would run: the filters (status, diff, the
// list of files), the drivers of diffs (diff, show, log), the folder of the
// hooks (status runs post-index-change), the program that checks signatures
// (log, show), a partial clone, which fetches the objects it lacks with the
// remote's commands (restricted, diff and show of an old version fail, so it
// asks), and what talking to a remote runs (the fetch of a pull request the
// editor makes when its review opens): the ssh and proxy commands, the asking
// for a password and the credential helpers, the remote programs and helpers,
// the rewriting of URLs and the transports allowed. The file system monitor is
// off for every git the editor runs (gitSafeConfig).
var riskyGitKey = regexp.MustCompile(`^(filter\.(.+)\.(clean|smudge|process)|diff\.(.+)\.(textconv|command)|diff\.external|core\.hookspath|gpg\.program|gpg\.[^.]+\.program|extensions\.partialclone|remote\.(.+)\.promisor|core\.(?:sshcommand|gitproxy|askpass|alternaterefscommand)|credential\.(?:.+\.)?helper|remote\..+\.(?:uploadpack|receivepack|vcs)|url\..+\.(?:insteadof|pushinsteadof)|protocol\.(?:.+\.)?allow)$`)

// repoGitCommands lists the filters of the repository's own config (the
// local and worktree scopes, with what they include) that name a command, and
// whether it names any other command the git the editor runs would run
// (other). The config is read with `git config`, which runs none of them.
func repoGitCommands(root string) (filters []string, other bool) {
	cmd := GitCommand("config", "--list", "--show-scope", "--includes", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	// scope NUL key NEWLINE value NUL, for each entry
	fields := strings.Split(string(out), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		scope := fields[i]
		if scope != "local" && scope != "worktree" {
			continue
		}
		key, _, _ := strings.Cut(fields[i+1], "\n")
		m := riskyGitKey.FindStringSubmatch(strings.ToLower(key))
		if m == nil {
			continue
		}
		if m[2] != "" {
			// the name keeps its case: the subsection of filter.<name>.* is case-sensitive
			name := key[len("filter.") : len(key)-len(m[3])-1]
			if !slices.Contains(filters, name) {
				filters = append(filters, name)
			}
		} else {
			other = true
		}
	}
	return filters, other
}

// hasRepoHooks reports whether the repository's own folder of hooks has a
// hook: a file that is not one of the samples git puts there. git status can
// run post-index-change, and the fetch of a pull request reference-transaction.
// A folder of hooks that the repository's config names counts as other in
// repoGitCommands.
func hasRepoHooks(root string) bool {
	// the hooks are shared by the worktrees of a repository
	cmd := GitCommand("rev-parse", "--git-common-dir")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	dir := strings.TrimSpace(string(out))
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "hooks"))
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && !strings.HasSuffix(e.Name(), ".sample") {
			return true
		}
	}
	return false
}

// restriction is how the git of a folder that is not trusted runs: the filters
// of the repository, the hooks and the checking of signatures are turned off
// (env), and the drivers of diffs are not used. Git that changes the
// repository or talks to a remote is not run.
type restriction struct {
	root string
	// top is the top folder of the repository root is in (empty when it is
	// in none). The git the editor runs at the top (show of an old version)
	// reads the same config, so it is restricted too.
	top  string
	full bool // restricted mode; false: a folder not trusted that did not ask
}

// Mode is how much of the git of a folder Restrict restricts.
type Mode int

const (
	// Off: git runs as the repository's config says (a trusted folder).
	Off Mode = iota
	// Guard: a folder that is not trusted, in which nothing was found
	// to ask about. Its git runs as in restricted mode, so that what was
	// missed does not run either: the git that reads runs with the
	// restriction, and no other git (the fetch of a pull request, pull, stash,
	// the checkout of a PR) runs until the folder is trusted. Unlike restricted
	// mode, the project's settings are read.
	Guard
	// Full: restricted mode. Only the git that reads runs, and the
	// project's settings are not read.
	Full
)

var (
	restrictMu   sync.Mutex
	restrictions []restriction
)

// Restrict sets how the git the editor runs in the folder root is restricted.
func Restrict(root string, mode Mode) {
	root = paths.Canonical(root)
	top := ""
	if mode != Off {
		top = repoTop(root)
	}
	restrictMu.Lock()
	defer restrictMu.Unlock()
	restrictions = slices.DeleteFunc(restrictions, func(r restriction) bool { return r.root == root })
	if mode == Off {
		return
	}
	restrictions = append(restrictions, restriction{root: root, top: top, full: mode == Full})
}

// repoTop is the top folder of the repository dir is in, or "" when it is in
// none. `git rev-parse` runs none of the repository's commands.
func repoTop(dir string) string {
	cmd := GitCommand("rev-parse", "--show-toplevel")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	// only the line end: a folder's name may end in spaces
	top := strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r")
	if top == "" {
		return ""
	}
	return paths.Canonical(top)
}

// env is the environment of the git the editor reads with in the folder. It is
// made for each git, from the config as it is then: a filter that the config
// gains after the folder opened is turned off too.
func (r restriction) env() []string {
	filters, _ := repoGitCommands(r.root)
	var kv [][2]string
	for _, f := range filters {
		for _, k := range []string{"clean", "smudge", "process"} {
			kv = append(kv, [2]string{"filter." + f + "." + k, ""})
		}
		kv = append(kv, [2]string{"filter." + f + ".required", "false"})
	}
	// no transport to a remote: a repository that lacks objects would fetch
	// them, even for status or show (the protocols are named one by one,
	// because a protocol's own setting wins over protocol.allow)
	kv = append(kv, [2]string{"protocol.allow", "never"})
	for _, p := range []string{"file", "ssh", "git", "http", "https", "ext"} {
		kv = append(kv, [2]string{"protocol." + p + ".allow", "never"})
	}
	kv = append(kv,
		[2]string{"core.hooksPath", os.DevNull},
		[2]string{"log.showSignature", "false"},
		// a submodule has a config of its own: do not look into it
		[2]string{"diff.ignoreSubmodules", "all"}, [2]string{"status.submoduleSummary", "false"})
	env := []string{
		"GIT_NO_LAZY_FETCH=1",
		// status does not write the index (nor run what writing it runs)
		"GIT_OPTIONAL_LOCKS=0",
		fmt.Sprintf("GIT_CONFIG_COUNT=%d", len(kv)),
	}
	for i, p := range kv {
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, p[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, p[1]))
	}
	return env
}

// restrictionOf is the restriction of the folder dir is in, if any. A folder
// in the repository of a restricted folder (its top, when a subfolder of the
// repository was opened) has the restriction too.
func restrictionOf(dir string) (restriction, bool) {
	restrictMu.Lock()
	defer restrictMu.Unlock()
	if len(restrictions) == 0 {
		return restriction{root: "", top: "", full: false}, false
	}
	dir = paths.Canonical(dir)
	for _, r := range restrictions {
		if paths.Within(dir, r.root) || (r.top != "" && paths.Within(dir, r.top)) {
			return r, true
		}
	}
	return restriction{root: "", top: "", full: false}, false
}

// ErrRestricted is the error of a command that a folder that is not trusted
// does not run (RestrictedArgs).
var ErrRestricted = msg.Err(dict.Dict.TrustCommandRestricted)

// ModeOf is how a folder opens: in restricted mode when it is not
// trusted and has something to Restrict, guarded when it is only not trusted.
func ModeOf(untrusted, restricted bool) Mode {
	switch {
	case restricted:
		return Full
	case untrusted:
		return Guard
	}
	return Off
}

// ModeAt is how the git of the folder dir is in is restricted now (Restrict).
func ModeAt(dir string) Mode {
	r, ok := restrictionOf(dir)
	switch {
	case !ok:
		return Off
	case r.full:
		return Full
	}
	return Guard
}
