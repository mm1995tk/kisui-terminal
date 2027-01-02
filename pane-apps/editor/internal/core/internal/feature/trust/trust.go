// Package trust is the trust of a folder: which folders the user trusts,
// whether a folder has anything that asks for it, and the question to the user.
// How the commands of a folder that is not trusted are restricted is extcmd's.
// What follows from an answer in the rest of the editor it gives back as
// Outcomes.
package trust

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
)

// The trust of a folder (as Workspace Trust of VS Code). Some of what a folder
// holds is used just by opening it: the project's settings (.shijimi-editor/)
// and, in the git the editor runs by itself, the commands the repository's
// config (.git/config) names. Whoever made the folder wrote them, not
// necessarily the user. A folder that has any of them is opened in restricted
// mode, without them, until the user trusts it; the user is asked when it
// opens. Trusting a folder trusts the folders under it too.

// trustFile is the file that lists the trusted folders, one absolute path a
// line, under the user's state directory (paths.StateDir). It is not in the
// configuration directory, which the home-manager module may
// make read-only.
func trustFile(o settings.Options) (string, bool) {
	dir, ok := paths.StateDir(o)
	return filepath.Join(dir, "trusted-folders"), ok
}

// trustedFolders reads the list of trusted folders. A missing file is an
// empty list.
func trustedFolders(o settings.Options) []string {
	path, ok := trustFile(o)
	if !ok {
		return nil
	}
	data, err := regular.ReadFile(path)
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
func IsTrusted(o settings.Options, dir string) bool {
	dir = paths.Canonical(dir)
	for _, t := range trustedFolders(o) {
		if paths.Within(dir, t) {
			return true
		}
	}
	return false
}

// Add adds dir to the list of trusted folders.
func Add(o settings.Options, dir string) error {
	path, ok := trustFile(o)
	if !ok {
		return errors.New("no home directory")
	}
	dir = paths.Canonical(dir)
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
// .shijimi-editor/ (settings.Load reads them).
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

// Needed reports whether root has anything restricted mode leaves out, so
// that opening it asks whether to trust it: the project's settings, and the
// settings in the folder of the commands the editor runs (extcmd.NeedTrust).
func Needed(root string) bool {
	return hasProjectConfig(root) || extcmd.NeedTrust(root)
}
