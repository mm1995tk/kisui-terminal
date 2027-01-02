// Package paths holds the small helpers for the paths of the folder that
// several parts of the editor share.
package paths

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
)

// SkipDirs are the directories that file walks (project search, the file
// palette) do not descend into.
var SkipDirs = map[string]bool{".git": true, "node_modules": true, ".direnv": true, "target": true, "dist": true, ".next": true}

// RelTo is p relative to root, or p itself when it is outside root.
func RelTo(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil && Within(p, root) {
		return r
	}
	return p
}

// StateDir is the user's state directory of shijimi-editor:
// $XDG_STATE_HOME/shijimi-editor (or ~/.local/state/shijimi-editor;
// shijimi-editor-nightly for a nightly build). ok is false when there is no
// home directory to put it in.
func StateDir(o settings.Options) (string, bool) {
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

// Within reports whether p is root or a path under it. A name that only
// starts with two dots (such as "..notes") is under it.
func Within(p, root string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
