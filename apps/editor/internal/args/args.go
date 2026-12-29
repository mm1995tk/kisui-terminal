// Package args reads the arguments the editor is started with. The command
// (package cli) and the App in a pane of kisui-terminal (package backend) share it.
package args

import (
	"os"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Args is what the arguments of a start ask for: a directory to open, or
// a file to edit alone (single is true), and whether to show the Markdown
// preview beside the file when it opens. TUI is --tui: the editor stays in the
// terminal, also in a pane of kisui-terminal, whose window would draw it
// otherwise.
type Args struct {
	Dir     string
	File    string
	Single  bool
	Preview bool
	TUI     bool
}

// Parse reads the arguments of a start that is not a subcommand,
// --help or --version (args is os.Args[1:]). Options come before the path.
// "--" ends the options, so that a file name may begin with "-". An option it
// does not know is an error, not a file name, and so is --preview without a
// file or with a directory. Arguments after the path are ignored, so that a
// caller that passes more to $EDITOR still gets the file opened.
func Parse(args []string) (Args, error) {
	preview, tui := false, false
	i := 0
	for ; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			i++
			break
		}
		if len(a) < 2 || a[0] != '-' {
			break
		}
		if a == "--preview" {
			preview = true
			continue
		}
		if a == "--tui" {
			tui = true
			continue
		}
		return Args{Dir: ".", File: "", Single: false, Preview: preview, TUI: tui}, core.MsgErr1(dict.Dict.ShjArgUnknown, a)
	}
	if i >= len(args) {
		s := Args{Dir: ".", File: "", Single: false, Preview: preview, TUI: tui}
		if preview {
			return s, core.MsgErr(dict.Dict.ShjArgPreviewFile)
		}
		return s, nil
	}
	path := args[i]
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		s := Args{Dir: path, File: "", Single: false, Preview: preview, TUI: tui}
		if preview {
			return Args{Dir: ".", File: "", Single: false, Preview: preview, TUI: tui}, core.MsgErr1(dict.Dict.ShjArgPreviewDir, path)
		}
		return s, nil
	}
	return Args{Dir: ".", File: path, Single: true, Preview: preview, TUI: tui}, nil
}
