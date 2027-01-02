// Package start is what a start of the editor opens, as the commands hand it over
// (cmd/shj, and cmd/kisui for a pane): a folder or one file, already told apart. It
// has the errors of arguments that ask for neither, too, because their sentences are
// the editor's.
package start

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Start is what the editor opens: a Folder or a File.
//
//sumtype:decl
type Start interface{ start() }

// Folder is a folder to work in.
type Folder struct{ Dir string }

// File is a file to edit alone, which need not be there yet. Preview shows the
// Markdown preview beside it when it opens.
type File struct {
	Path    string
	Preview bool
}

func (Folder) start() {}
func (File) start()   {}

// UnknownOption is the error of an option that shj does not have.
func UnknownOption(option string) error { return core.MsgErr1(dict.Dict.ShjArgUnknown, option) }

// PreviewWithoutFile is the error of a preview of nothing.
func PreviewWithoutFile() error { return core.MsgErr(dict.Dict.ShjArgPreviewFile) }

// PreviewOfFolder is the error of a preview of the folder dir.
func PreviewOfFolder(dir string) error { return core.MsgErr1(dict.Dict.ShjArgPreviewDir, dir) }
