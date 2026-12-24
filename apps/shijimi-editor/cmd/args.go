package cmd

import (
	"os"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// startArgs is what the arguments of a start ask for: a directory to open, or
// a file to edit alone (single is true), and whether to show the Markdown
// preview beside the file when it opens.
type startArgs struct {
	dir     string
	file    string
	single  bool
	preview bool
}

// parseStartArgs reads the arguments of a start that is not a subcommand,
// --help or --version (args is os.Args[1:]). Options come before the path.
// "--" ends the options, so that a file name may begin with "-". An option it
// does not know is an error, not a file name, and so is --preview without a
// file or with a directory. Arguments after the path are ignored, so that a
// caller that passes more to $EDITOR still gets the file opened.
func parseStartArgs(args []string) (startArgs, error) {
	preview := false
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
		return startArgs{dir: ".", file: "", single: false, preview: preview}, core.MsgErr("cli.arg.unknown", a)
	}
	if i >= len(args) {
		s := startArgs{dir: ".", file: "", single: false, preview: preview}
		if preview {
			return s, core.MsgErr("cli.arg.previewfile")
		}
		return s, nil
	}
	path := args[i]
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		s := startArgs{dir: path, file: "", single: false, preview: preview}
		if preview {
			return startArgs{dir: ".", file: "", single: false, preview: preview}, core.MsgErr("cli.arg.previewdir", path)
		}
		return s, nil
	}
	return startArgs{dir: ".", file: path, single: true, preview: preview}, nil
}
