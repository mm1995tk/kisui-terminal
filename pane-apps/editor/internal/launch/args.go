package launch

import (
	"errors"
	"os"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/support/args"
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

// startArgs are the options of a start and what follows them.
type startArgs struct {
	preview, tui bool
	// words are the path and what follows it.
	words []string
}

// startSpec says how they are written: the options come before the path, and
// after it everything is a word.
var startSpec = args.Of(
	args.Switch(func(s *startArgs) *bool { return &s.preview }, "--preview").Repeatable(),
	args.Switch(func(s *startArgs) *bool { return &s.tui }, "--tui").Repeatable(),
	args.Tail(func(s *startArgs) *[]string { return &s.words }),
)

// Parse reads the arguments of a start that is not a subcommand,
// --help or --version (argv is os.Args[1:]). Options come before the path.
// "--" ends the options, so that a file name may begin with "-". An option it
// does not know is an error, not a file name, and so is --preview without a
// file or with a directory. Arguments after the path are ignored, so that a
// caller that passes more to $EDITOR still gets the file opened.
func Parse(argv []string) (Args, error) {
	var s startArgs
	err := startSpec.ParseInto(&s, argv)
	here := Args{Dir: ".", File: "", Single: false, Preview: s.preview, TUI: s.tui}
	if e, ok := errors.AsType[args.Error](err); ok {
		return here, core.MsgErr1(dict.Dict.ShjArgUnknown, e.Word)
	}
	if len(s.words) == 0 {
		if s.preview {
			return here, core.MsgErr(dict.Dict.ShjArgPreviewFile)
		}
		return here, nil
	}
	path := s.words[0]
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		if s.preview {
			return here, core.MsgErr1(dict.Dict.ShjArgPreviewDir, path)
		}
		return Args{Dir: path, File: "", Single: false, Preview: false, TUI: s.tui}, nil
	}
	return Args{Dir: ".", File: path, Single: true, Preview: s.preview, TUI: s.tui}, nil
}
