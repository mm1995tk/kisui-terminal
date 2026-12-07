package core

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
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// The trust of a folder (as Workspace Trust of VS Code). Some of what a folder
// holds is used just by opening it: the project's settings (.shijimi-editor/)
// and, in the git the editor runs by itself, the commands the repository's
// config (.git/config) names. Whoever made the folder wrote them, not
// necessarily the user. A folder that has any of them is opened in restricted
// mode, without them, until the user trusts it; the user is asked when it
// opens. Trusting a folder trusts the folders under it too.

// trustFile is the file that lists the trusted folders, one absolute path a
// line, under the user's state directory (stateDir). It is not in the
// configuration directory, which the home-manager module may
// make read-only.
func trustFile(o config.Options) (string, bool) {
	dir, ok := stateDir(o)
	return filepath.Join(dir, "trusted-folders"), ok
}

// stateDir is the user's state directory of shijimi-editor:
// $XDG_STATE_HOME/shijimi-editor (or ~/.local/state/shijimi-editor;
// shijimi-editor-nightly for a nightly build). ok is false when there is no
// home directory to put it in.
func stateDir(o config.Options) (string, bool) {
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

// canonical is dir made absolute and with its symbolic links resolved, so
// that one folder is one path in the list.
func canonical(dir string) string {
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

// isTrusted reports whether dir is a trusted folder or is under one.
func isTrusted(o config.Options, dir string) bool {
	dir = canonical(dir)
	for _, t := range trustedFolders(o) {
		if within(dir, t) {
			return true
		}
	}
	return false
}

// trustFolder adds dir to the list of trusted folders.
func trustFolder(o config.Options, dir string) error {
	path, ok := trustFile(o)
	if !ok {
		return errors.New("no home directory")
	}
	dir = canonical(dir)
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
	cmd := gitCommand("config", "--list", "--show-scope", "--includes", "-z")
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
	cmd := gitCommand("rev-parse", "--git-common-dir")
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

// needsTrust reports whether root has anything restricted mode leaves out, so
// that opening it asks whether to trust it.
func needsTrust(root string) bool {
	if hasProjectConfig(root) {
		return true
	}
	filters, other := repoGitCommands(root)
	return len(filters) > 0 || other || hasRepoHooks(root)
}

// restriction is how the git of a folder in restricted mode runs: the filters
// of the repository, the hooks and the checking of signatures are turned off
// (env), and the drivers of diffs are not used. Git that changes the repository or talks to a remote is not run.
type restriction struct {
	root string
	// top is the top folder of the repository root is in (empty when it is
	// in none). The git the editor runs at the top (show of an old version)
	// reads the same config, so it is restricted too.
	top  string
	full bool // restricted mode; false: a folder not trusted that did not ask
}

// restrictMode is how much of the git of a folder restrict restricts.
type restrictMode int

const (
	// restrictOff: git runs as the repository's config says (a trusted folder).
	restrictOff restrictMode = iota
	// restrictGuard: a folder that is not trusted, in which nothing was found
	// to ask about. The git the editor reads with runs as in restricted mode,
	// so that what was missed does not run either; the git the user asks for
	// (pull, stash, the checkout of a PR) runs as usual.
	restrictGuard
	// restrictFull: restricted mode. Only the git that reads runs.
	restrictFull
)

var (
	restrictMu   sync.Mutex
	restrictions []restriction
)

// restrict sets how the git the editor runs in the folder root is restricted.
func restrict(root string, mode restrictMode) {
	root = canonical(root)
	top := ""
	if mode != restrictOff {
		top = repoTop(root)
	}
	restrictMu.Lock()
	defer restrictMu.Unlock()
	restrictions = slices.DeleteFunc(restrictions, func(r restriction) bool { return r.root == root })
	if mode == restrictOff {
		return
	}
	restrictions = append(restrictions, restriction{root: root, top: top, full: mode == restrictFull})
}

// repoTop is the top folder of the repository dir is in, or "" when it is in
// none. `git rev-parse` runs none of the repository's commands.
func repoTop(dir string) string {
	cmd := gitCommand("rev-parse", "--show-toplevel")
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
	return canonical(top)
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
		return restriction{}, false
	}
	dir = canonical(dir)
	for _, r := range restrictions {
		if within(dir, r.root) || (r.top != "" && within(dir, r.top)) {
			return r, true
		}
	}
	return restriction{}, false
}

// errRestricted is the error of git that restricted mode does not run.
var errRestricted = msg.Err("trust.git.restricted")

// restrictedArgs is how a command (git or gh) with args runs in a folder that
// is restricted (full: in restricted mode): the arguments to use, whether it
// runs with the restriction's environment, and an error when it is not run.
// The git that reads runs with the restriction; in restricted mode no other
// git runs, so a new use of git in the editor is refused until it is added
// here.
func restrictedArgs(name string, args []string, full bool) ([]string, bool, error) {
	switch name {
	case "gh":
		if len(args) >= 2 && args[0] == "pr" && args[1] == "checkout" {
			// the git the user asks for: as usual unless in restricted mode
			if full {
				return nil, false, errRestricted
			}
			return args, false, nil
		}
		// gh runs git too: the environment reaches it
		return args, true, nil
	case "git":
		if len(args) > 0 {
			switch args[0] {
			case "fetch":
				// the fetch of a pull request, which the editor makes by
				// itself: not in restricted mode; otherwise without the hooks
				// and the transport that runs a command
				if full {
					return nil, false, errRestricted
				}
				return append([]string{"-c", "core.hooksPath=" + os.DevNull, "-c", "protocol.ext.allow=never", "fetch"}, args[1:]...), false, nil
			// --ignore-submodules: the settings of a submodule are not the
			// folder's, and submodule.<name>.ignore is stronger than
			// diff.ignoreSubmodules, so it is given as an argument
			case "diff", "show", "log":
				return append([]string{args[0], "--no-ext-diff", "--no-textconv", "--ignore-submodules=all"}, args[1:]...), true, nil
			case "status":
				return append([]string{"status", "--ignore-submodules=all"}, args[1:]...), true, nil
			case "ls-files", "grep", "rev-parse", "rev-list", "merge-base", "symbolic-ref", "cat-file":
				return args, true, nil
			}
		}
		if full {
			return nil, false, errRestricted
		}
	}
	return args, false, nil
}

// configOptions are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (a *Core) configOptions() config.Options {
	o := a.build().Config
	o.NoProject = a.Restricted
	return o
}

// TrustAsk is the question, when a folder that is not trusted opens, whether
// to trust it. Sel is the row picked: one of the trustChoices.
type TrustAsk struct {
	Sel int
}

// The rows of the question, in order.
const (
	trustThis = iota
	trustParent
	trustNot
	trustChoices
)

// handleTrustKey takes the keys while the question is open: every key goes to
// it, and nothing else happens until it is answered.
func (a *Core) handleTrustKey(key string) []Effect {
	q := a.TrustAsk
	switch key {
	case "down", "j", "ctrl+j", "tab":
		q.Sel = (q.Sel + 1) % trustChoices
	case "up", "k", "ctrl+k", "shift+tab":
		q.Sel = (q.Sel + trustChoices - 1) % trustChoices
	case "enter":
		return a.answerTrust(q.Sel)
	case "esc", "ctrl+c":
		return a.answerTrust(trustNot)
	}
	return nil
}

// answerTrust closes the question with choice. Trusting reads the folder's
// settings and lets its git run as configured from then on.
func (a *Core) answerTrust(choice int) []Effect {
	a.TrustAsk = nil
	if choice == trustNot {
		if a.Restricted {
			return nil
		}
		// asked by :trust in a folder that opened without asking: it goes into
		// restricted mode, as the question says
		a.Restricted = true
		restrict(a.Root, restrictFull)
		return a.ExecCommand("config-reload")
	}
	dir := a.Root
	if choice == trustParent {
		dir = filepath.Dir(a.Root)
	}
	var failed error
	if err := trustFolder(a.build().Config, dir); err != nil {
		// still trusted while this editor runs
		failed = msg.Err("trust.err.save", err)
	}
	a.Restricted = false
	restrict(a.Root, restrictOff)
	a.Msg, a.MsgErr = msg.Msg{}, false
	effects := a.ExecCommand("config-reload")
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := a.Msg, a.MsgErr
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	a.Search.In[FInclude].SetValue(strings.Join(a.Cfg.Search.Include, ","))
	a.Search.In[FExclude].SetValue(strings.Join(a.Cfg.Search.Exclude, ","))
	effects = append(effects, a.ExecCommand("lsp-restart")...)
	a.Explorer.loadGitStatus()
	switch {
	case failed != nil:
		a.Fail(failed)
	case reloadErr:
		a.Msg, a.MsgErr = reloadMsg, true
	default:
		a.Info("trust.trusted", dir)
	}
	return effects
}

// TrustOverlay is the question as a screen.Overlay: the title, the lines that
// explain it (a dim line is a note), and the rows to pick, with Active the
// picked one. It has no place in a pane (the TUI centres it). It changes
// nothing.
func (a *Core) TrustOverlay() screen.Overlay {
	line := func(m msg.Msg, dim bool) screen.Line {
		if m.IsZero() {
			return screen.Line{}
		}
		return screen.Line{Spans: []screen.Span{{Text: a.text(m)}}, Dim: dim}
	}
	ov := screen.Overlay{
		Kind:  screen.OverlayTrust,
		Title: msg.T("trust.title"),
		Lines: []screen.Line{
			// the path is drawn as it is, its control characters as signs
			line(msg.S(Visible(a.Root)), true),
			line(msg.Msg{}, false),
			line(msg.T("trust.uses"), false),
			line(msg.T("trust.uses.project"), false),
			line(msg.T("trust.uses.git"), false),
			line(msg.T("trust.restricted"), false),
			line(msg.T("trust.always"), true),
		},
		Items: []screen.Item{
			{Label: msg.T("trust.choice.this")},
			{Label: msg.T("trust.choice.parent", Visible(filepath.Dir(a.Root)))},
			{Label: msg.T("trust.choice.not")},
		},
		Hint: msg.T("trust.hint"),
	}
	if a.TrustAsk != nil {
		ov.Active = a.TrustAsk.Sel
	}
	return ov
}

// restrictModeOf is how a folder opens: in restricted mode when it is not
// trusted and has something to restrict, guarded when it is only not trusted.
func restrictModeOf(untrusted, restricted bool) restrictMode {
	switch {
	case restricted:
		return restrictFull
	case untrusted:
		return restrictGuard
	}
	return restrictOff
}

// restrictIfNeeded puts a folder that is not trusted, and opened with nothing
// to restrict, in restricted mode once it has something (project settings
// made after it opened), and asks (single-file mode does not ask).
func (a *Core) restrictIfNeeded() {
	if a.Restricted {
		return
	}
	if r, ok := restrictionOf(a.Root); !ok || r.full || !needsTrust(a.Root) {
		return
	}
	a.Restricted = true
	restrict(a.Root, restrictFull)
	if !a.single {
		a.TrustAsk = &TrustAsk{}
	}
}

// trustCommand is :trust: it asks whether to trust the folder, also one that
// opened without asking.
func (a *Core) trustCommand() {
	if a.single {
		return
	}
	if isTrusted(a.build().Config, a.Root) {
		a.Info("trust.already", a.Root)
		return
	}
	a.TrustAsk = &TrustAsk{}
}
