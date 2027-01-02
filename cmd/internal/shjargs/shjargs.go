// Package shjargs is the arguments that start the editor. Two commands take them: shj
// in a terminal, and kisui for the editor in a pane, which the shj of that pane hands
// its own arguments to.
package shjargs

import (
	"errors"
	"os"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/start"
	"github.com/mm1995tk/kisui-terminal/support/args"
)

// Args is what the arguments ask for.
type Args struct {
	Start start.Start
	// TUI is --tui: the editor stays in the terminal, also in a pane of
	// kisui-terminal, whose window would draw it otherwise.
	TUI bool
}

// written is the arguments as they are written.
type written struct {
	preview, tui bool
	// words are the path and what follows it.
	words []string
}

// spec: the options come before the path, and after it everything is a word.
var spec = args.Of(
	args.Switch(func(w *written) *bool { return &w.preview }, "--preview").Repeatable(),
	args.Switch(func(w *written) *bool { return &w.tui }, "--tui").Repeatable(),
	args.Tail(func(w *written) *[]string { return &w.words }),
)

// Parse reads the arguments of a start. "--" ends the options, so that a file name
// may begin with "-". An option it does not know is an error, not a file name, and so
// is --preview without a file or with a folder. Without a path it is the current
// folder. What follows the path is ignored, so that a caller that passes more to
// $EDITOR still gets the file opened.
func Parse(argv []string) (Args, error) {
	w, err := spec.Parse(argv)
	if e, ok := errors.AsType[args.Error](err); ok {
		return Args{Start: nil, TUI: false}, start.UnknownOption(e.Word)
	}
	s, err := w.start()
	return Args{Start: s, TUI: w.tui}, err
}

func (w written) start() (start.Start, error) {
	if len(w.words) == 0 {
		if w.preview {
			return nil, start.PreviewWithoutFile()
		}
		return start.Folder{Dir: "."}, nil
	}
	path := w.words[0]
	if st, err := os.Stat(path); err != nil || !st.IsDir() {
		return start.File{Path: path, Preview: w.preview}, nil
	}
	if w.preview {
		return nil, start.PreviewOfFolder(path)
	}
	return start.Folder{Dir: path}, nil
}

// fieldSpec is the arguments of an editor that is an input field of another App.
var fieldSpec = args.Of(args.Text("--field", func(name *string) *string { return name }))

// Field reads the arguments of an editor that is an input field of another App: it
// edits one text, which the window gives it, and the name (such as "query.sql") only
// decides the syntax. ok is false when argv is not one of those. Only kisui starts
// one; shj has no such option.
func Field(argv []string) (name string, ok bool) {
	name, err := fieldSpec.Parse(argv)
	return name, err == nil && name != ""
}
