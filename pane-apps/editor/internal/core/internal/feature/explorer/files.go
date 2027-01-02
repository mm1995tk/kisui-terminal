package explorer

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// question is what an Ask asks.
type question int

const (
	newFile question = iota
	newFolder
	rename
)

// rel is path as it is shown: relative to the root.
func (t *Tree) rel(path string) string { return paths.RelTo(t.root.Path, path) }

// NewFileAtRoot asks for the name of a file to create in the root.
func (t *Tree) NewFileAtRoot() []Outcome { return askNewFile(t.root.Path) }

// NewFileHere asks for the name of a file to create where the cursor is.
func (t *Tree) NewFileHere() []Outcome { return askNewFile(t.TargetDir()) }

// askNewFile asks for the name of a file to create in the folder dir. A file
// without a name has nowhere to be saved, so one is never created.
func askNewFile(dir string) []Outcome {
	return []Outcome{Ask{
		Question: msg.T(dict.Dict.NewFile),
		Initial:  dir + string(filepath.Separator),
		about:    newFile,
		path:     "",
	}}
}

// NewFolderHere asks for the name of a folder to create where the cursor is.
func (t *Tree) NewFolderHere() []Outcome {
	return []Outcome{Ask{
		Question: msg.T(dict.Dict.NewFolder),
		Initial:  t.TargetDir() + string(filepath.Separator),
		about:    newFolder,
		path:     "",
	}}
}

// Rename asks for the new name of the selected entry.
func (t *Tree) Rename() []Outcome {
	n := t.Selected()
	if n == nil {
		return nil
	}
	return []Outcome{Ask{Question: msg.T(dict.Dict.NewName), Initial: n.Path, about: rename, path: n.Path}}
}

// Delete asks whether to delete the selected entry.
func (t *Tree) Delete() []Outcome {
	n := t.Selected()
	if n == nil {
		return nil
	}
	return []Outcome{Confirm{
		Question: msg.T1(dict.Dict.DeleteAsk, t.rel(n.Path)),
		Yes:      msg.T(dict.Dict.ConfirmDelete),
		No:       msg.T(dict.Dict.ConfirmKeep),
		path:     n.Path,
	}}
}

// Answered takes what the person entered for q.
func (t *Tree) Answered(q Ask, entered string) []Outcome {
	switch q.about {
	case newFile:
		return t.CreateFile(entered)
	case newFolder:
		return t.createFolder(entered)
	case rename:
		return t.renameTo(q.path, entered)
	}
	return nil
}

// CreateFile creates the file at v (relative to the root unless absolute),
// with its parent folders, unless it exists, and opens it.
func (t *Tree) CreateFile(v string) []Outcome {
	v = strings.TrimSpace(v)
	if v == "" || strings.HasSuffix(v, string(filepath.Separator)) {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(t.root.Path, v)
	}
	if _, err := os.Stat(v); err != nil {
		if err := os.MkdirAll(filepath.Dir(v), 0o755); err != nil {
			return failed(err)
		}
		if err := os.WriteFile(v, nil, 0o644); err != nil {
			return failed(err)
		}
	}
	t.Refresh()
	return []Outcome{Open{Path: v, clicked: false}}
}

func (t *Tree) createFolder(v string) []Outcome {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(t.root.Path, v)
	}
	if err := os.MkdirAll(v, 0o755); err != nil {
		return failed(err)
	}
	t.Refresh()
	t.Reveal(v)
	return nil
}

// renameTo renames old to v, which is relative to the folder of old unless
// absolute.
func (t *Tree) renameTo(old, v string) []Outcome {
	v = strings.TrimSpace(v)
	if v == "" || v == old {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(filepath.Dir(old), v)
	}
	if _, err := os.Stat(v); err == nil {
		return failed(msg.Err1(dict.Dict.Exists, t.rel(v)))
	}
	if err := os.Rename(old, v); err != nil {
		return failed(err)
	}
	return []Outcome{Renamed{From: old, To: v}}
}

// ShowRenamed puts the cursor on the entry of r under its new name.
func (t *Tree) ShowRenamed(r Renamed) []Outcome {
	t.Refresh()
	t.Reveal(r.To)
	return said(msg.T1(dict.Dict.Renamed, t.rel(r.To)))
}

// Confirmed deletes the entry of q: the person said yes to it.
func (t *Tree) Confirmed(q Confirm) []Outcome {
	if err := os.RemoveAll(q.path); err != nil {
		return failed(err)
	}
	t.Refresh()
	return said(msg.T1(dict.Dict.Deleted, t.rel(q.path)))
}
