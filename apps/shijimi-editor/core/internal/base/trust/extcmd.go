package trust

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The external commands the editor runs in a folder (command), and how each
// of them runs in a folder that is not trusted. One table (extCommands) says,
// for each command:
//
//   - allow: which of its arguments run in a folder that is not trusted;
//   - dest: how the server it talks to is chosen;
//   - folderConfig: which files in the folder it reads settings of its own
//     from, so that a folder that has one asks whether to trust it
//     (Needed).
//
// A command the table does not have, and arguments its allow does not list,
// do not run in a folder that is not trusted (restricted mode, and a folder
// that opened without asking) until the folder is trusted. A new command, or a
// new use of one, is added here first.

// destination is how a command run in a folder that is not trusted chooses the
// server it talks to.
type destination int

const (
	// destNone: it talks to no server.
	destNone destination = iota
	// destNamed: the editor names the server (and the repository) in the
	// arguments; named checks that the arguments do.
	destNamed
	// destLoggedIn: the command chooses among the hosts the user has logged
	// in to, in the user's own settings of the command.
	destLoggedIn
)

// extCommand is a row of the table.
type extCommand struct {
	// allow is how args run in a folder that is not trusted: the arguments
	// to use, or ErrRestricted. nil: the command does not run there at all.
	allow func(args []string) ([]string, error)
	// env: it runs with the restriction's environment (it runs git, which
	// the environment reaches).
	env bool
	// dest is how the server is chosen; named, for destNamed, reports
	// whether args name it.
	dest  destination
	named func(args []string) bool
	// folderConfig reports whether the folder root has a file of the
	// command's own settings that it would read. nil: it reads none.
	folderConfig func(root string) bool
}

// extCommands is the table, by the name of the command.
var extCommands = map[string]extCommand{
	"git": {
		allow:        allowGit,
		env:          true,
		dest:         destNone,
		folderConfig: hasRepoGitCommands,
		named:        nil,
	},
	"gh": ghCommand,
	"glab": {
		// glab reads settings of its own from the repository and chooses
		// the server from its remotes, and nothing turns that off: it waits
		// until the folder is trusted. When it runs, the editor names the
		// server and the project (gitlabHost.glTarget): --hostname to
		// glab api, --repo to glab mr checkout.
		allow: nil,
		dest:  destNamed,
		named: func(args []string) bool {
			return flagValue(args, "--hostname") != "" || flagValue(args, "--repo") != ""
		},
		folderConfig: hasGlabConfig,
		env:          false,
	},
	"tea": {
		// only the requests to the API, to the server of the remote origin:
		// every other tea (the checkout of a pull request, a clone, a login)
		// waits. The git tea runs to read the remotes has the environment.
		allow: func(args []string) ([]string, error) {
			if len(args) == 0 || args[0] != "api" {
				return nil, ErrRestricted
			}
			return args, nil
		},
		env:  true,
		dest: destNamed,
		// --remote origin, and no other choice of the remote or the login
		named: func(args []string) bool {
			return len(args) >= 3 && args[1] == "--remote" && args[2] == "origin" &&
				!slices.ContainsFunc(args[3:], func(a string) bool {
					for _, f := range []string{"--remote", "-R", "--login", "-l", "--repo", "-r"} {
						if a == f || strings.HasPrefix(a, f+"=") {
							return true
						}
					}
					return false
				})
		},
		folderConfig: nil,
	},
}

// ghCommand is the row of gh. It is a row of its own so that how gh chooses
// its server can be changed in one place.
//
// The editor does not name the server to gh: gh chooses the repository from
// the remotes of the folder, and talks only to the hosts the user has logged
// in to (gh auth login), from the user's own settings; the folder has no
// settings of gh. Naming it (-R, --hostname) would change what gh does on
// GitHub: in a clone of a fork it would no longer see the pull requests of
// the repository it was forked from, and it would fail when origin uses the
// alias of an SSH host.
var ghCommand = extCommand{
	allow: func(args []string) ([]string, error) {
		// the list and the lookup of pull requests, and the GraphQL API of
		// their reviews; the checkout of a pull request and every other gh
		// wait
		for _, ok := range [][]string{{"pr", "list"}, {"pr", "view"}, {"api", "graphql"}} {
			if len(args) >= 2 && args[0] == ok[0] && args[1] == ok[1] {
				return args, nil
			}
		}
		return nil, ErrRestricted
	},
	// gh runs git too
	env:          true,
	dest:         destLoggedIn,
	named:        nil,
	folderConfig: nil,
}

// allowGit is how git runs in a folder that is not trusted: only the git that
// reads runs, with the restriction; any other git (fetch, pull, stash, ...)
// waits.
func allowGit(args []string) ([]string, error) {
	if len(args) > 0 {
		switch args[0] {
		// --ignore-submodules: the settings of a submodule are not the
		// folder's, and submodule.<name>.ignore is stronger than
		// diff.ignoreSubmodules, so it is given as an argument
		case "diff", "show", "log":
			return append([]string{args[0], "--no-ext-diff", "--no-textconv", "--ignore-submodules=all"}, args[1:]...), nil
		case "status":
			return append([]string{"status", "--ignore-submodules=all"}, args[1:]...), nil
		case "ls-files", "grep", "rev-parse", "rev-list", "merge-base", "symbolic-ref", "cat-file":
			return args, nil
		}
	}
	return nil, ErrRestricted
}

// RestrictedArgs is how the command name with args runs in a folder that is
// not trusted, in restricted mode or not (extCommands): the arguments to use,
// whether it runs with the restriction's environment, and ErrRestricted when
// it does not run.
func RestrictedArgs(name string, args []string) ([]string, bool, error) {
	c, ok := extCommands[name]
	if !ok || c.allow == nil {
		return nil, false, ErrRestricted
	}
	if c.dest == destNamed && !c.named(args) {
		return nil, false, ErrRestricted
	}
	args, err := c.allow(args)
	if err != nil {
		return nil, false, err
	}
	return args, c.env, nil
}

// flagValue is the value of the flag f in args (as "f value" or "f=value"),
// or "".
func flagValue(args []string, f string) string {
	for i, a := range args {
		if a == f && i+1 < len(args) {
			return args[i+1]
		}
		if v, ok := strings.CutPrefix(a, f+"="); ok {
			return v
		}
	}
	return ""
}

// hasRepoGitCommands reports whether the repository's own config names a
// command the git the editor runs would run, or its folder of hooks has a
// hook.
func hasRepoGitCommands(root string) bool {
	filters, other := repoGitCommands(root)
	return len(filters) > 0 || other || hasRepoHooks(root)
}

// hasGlabConfig reports whether the repository has a file of glab's settings
// (.git/glab-cli/config.yml): in the folder of the worktree's git, in the one
// the worktrees share, and in .git under the folder (where glab looks when the
// folder is not the top of the repository).
func hasGlabConfig(root string) bool {
	dirs := []string{filepath.Join(root, ".git")}
	cmd := GitCommand("rev-parse", "--git-dir", "--git-common-dir")
	cmd.Dir = root
	if out, err := cmd.Output(); err == nil {
		for d := range strings.SplitSeq(strings.TrimSuffix(string(out), "\n"), "\n") {
			d = strings.TrimSuffix(d, "\r")
			if d == "" {
				continue
			}
			if !filepath.IsAbs(d) {
				d = filepath.Join(root, d)
			}
			dirs = append(dirs, d)
		}
	}
	for _, d := range dirs {
		if st, err := os.Stat(filepath.Join(d, "glab-cli", "config.yml")); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

// commandsNeedTrust reports whether root has a file of the settings of a
// command in the table, which the command would read.
func commandsNeedTrust(root string) bool {
	for _, c := range extCommands {
		if c.folderConfig != nil && c.folderConfig(root) {
			return true
		}
	}
	return false
}
