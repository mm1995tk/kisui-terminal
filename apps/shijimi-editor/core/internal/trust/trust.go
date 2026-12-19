package trust

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// The trust of a folder (as Workspace Trust of VS Code). Some of what a folder
// holds is used just by opening it: the project's settings (.shijimi-editor/)
// and, in the git the editor runs by itself, the commands the repository's
// config (.git/config) names. Whoever made the folder wrote them, not
// necessarily the user. A folder that has any of them is opened in restricted
// mode, without them, until the user trusts it; the user is asked when it
// opens. Trusting a folder trusts the folders under it too.

// trustFile is the file that lists the trusted folders, one absolute path a
// line, under the user's state directory (StateDir). It is not in the
// configuration directory, which the home-manager module may
// make read-only.
func trustFile(o config.Options) (string, bool) {
	dir, ok := StateDir(o)
	return filepath.Join(dir, "trusted-folders"), ok
}

// StateDir is the user's state directory of shijimi-editor:
// $XDG_STATE_HOME/shijimi-editor (or ~/.local/state/shijimi-editor;
// shijimi-editor-nightly for a nightly build). ok is false when there is no
// home directory to put it in.
func StateDir(o config.Options) (string, bool) {
	base := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "shijimi-editor"+o.DirSuffix), true
}

// Canonical is dir made absolute and with its symbolic links resolved, so
// that one folder is one path in the list.
func Canonical(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return filepath.Clean(dir)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

// within reports whether dir is root or a folder under it.
func within(dir, root string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// trustedFolders reads the list of trusted folders. A missing file is an
// empty list.
func trustedFolders(o config.Options) []string {
	path, ok := trustFile(o)
	if !ok {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		// the line is the path as it is: a path may begin or end with spaces
		if l := sc.Text(); filepath.IsAbs(l) {
			out = append(out, filepath.Clean(l))
		}
	}
	return out
}

// IsTrusted reports whether dir is a trusted folder or is under one.
func IsTrusted(o config.Options, dir string) bool {
	dir = Canonical(dir)
	for _, t := range trustedFolders(o) {
		if within(dir, t) {
			return true
		}
	}
	return false
}

// Add adds dir to the list of trusted folders.
func Add(o config.Options, dir string) error {
	path, ok := trustFile(o)
	if !ok {
		return errors.New("no home directory")
	}
	dir = Canonical(dir)
	if strings.ContainsAny(dir, "\r\n") {
		// one line is one folder: such a path cannot be written as one
		return errors.New("the folder's path has a line break")
	}
	list := trustedFolders(o)
	if slices.Contains(list, dir) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(f, dir)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// projectConfigFiles are the files of the project's settings, in
// .shijimi-editor/ (config.Load reads them).
var projectConfigFiles = []string{"config.toml", "config.local.toml", "languages.toml", "languages.local.toml"}

// hasProjectConfig reports whether root has project settings that restricted
// mode would leave out.
func hasProjectConfig(root string) bool {
	for _, f := range projectConfigFiles {
		if st, err := os.Stat(filepath.Join(root, ".shijimi-editor", f)); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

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

// Needed reports whether root has anything restricted mode leaves out, so
// that opening it asks whether to trust it: the project's settings, and the
// settings in the folder of the commands the editor runs (extCommands).
func Needed(root string) bool {
	return hasProjectConfig(root) || commandsNeedTrust(root)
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
	root = Canonical(root)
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
	return Canonical(top)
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
	dir = Canonical(dir)
	for _, r := range restrictions {
		if within(dir, r.root) || (r.top != "" && within(dir, r.top)) {
			return r, true
		}
	}
	return restriction{root: "", top: "", full: false}, false
}

// ErrRestricted is the error of a command that a folder that is not trusted
// does not run (RestrictedArgs).
var ErrRestricted = msg.Err("trust.cmd.restricted")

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
