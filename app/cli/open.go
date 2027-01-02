package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/mm1995tk/kisui-terminal/app/cli/internal/tty"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// maxInlineBytes is the largest image "kisui open" sends to the terminal itself
// (the file, and the PNG made from it): the bytes go through the pty (and, in a
// remote pane, ssh) in base64. A bigger one opens in a pane, which has the limit
// of the pane.
const maxInlineBytes = 16 << 20

// runOpen is "kisui open [--pane] <file|url>". An image is shown in the pane it
// runs in, at the cursor, by the escape sequences of kitty's graphics protocol
// written to stdout (so it works in a remote pane too, and kisui serve takes no
// part in it). Everything else, and an image with --pane (or one that cannot be
// shown that way: see tty.InlineImage), is for the "kisui serve" of the pane: it
// shows the file (a video, an image or a PDF, by its kind) or the http or https
// page in a pane of the workspace. It returns the process exit code.
func runOpen(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(dict.Current().OpenUsage())
		return 0
	}
	inPane := false
	if i := slices.Index(args, "--pane"); i >= 0 {
		inPane = true
		args = slices.Delete(slices.Clone(args), i, i+1)
	}
	// --app shows an app of kisui (cmd/kisui) in a pane. --text is an older name of
	// --app editor. Neither is in the help.
	cmd, app := "open", ""
	if i := slices.Index(args, "--app"); i >= 0 && i+1 < len(args) {
		cmd, app = "open-app", args[i+1]
		args = slices.Delete(slices.Clone(args), i, i+2)
	}
	if i := slices.Index(args, "--text"); i >= 0 {
		cmd, app = "open-app", "editor"
		args = slices.Delete(slices.Clone(args), i, i+1)
	}
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(os.Stderr, dict.Current().OpenUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	target := args[0]
	if cmd != "open" || !panecmd.HasScheme(target) {
		if target, err = filepath.Abs(target); err != nil {
			fmt.Fprintln(os.Stderr, dict.Current().OpenFailed(err))
			return 1
		}
		if !inPane && cmd == "open" {
			if seq, ok := tty.InlineImage(int(os.Stdout.Fd()), target, maxInlineBytes); ok {
				if _, err := os.Stdout.Write(seq); err != nil {
					fmt.Fprintln(os.Stderr, dict.Current().OpenFailed(err))
					return 1
				}
				return 0
			}
		}
	}
	var env []string
	if p, ok := os.LookupEnv("PATH"); ok && cmd == "open-app" {
		env = []string{"PATH=" + p} // the app runs the tools (git, language servers) that this shell finds
	}
	if _, err := pane.Do(panecmd.Request{
		Cmd:        cmd,
		Target:     target,
		Pane:       "",
		Token:      "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        env,
		Title:      "",
		Name:       app,
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.OpenFailed))
		return 1
	}
	return 0
}

// paneError is the message of err from panecmd: that the command does not run
// in a pane, that "kisui serve" is not running, or else the reason why it
// refused in the words of refused.
func paneError(err error, refused func(dict.Dict, error) string) string {
	switch {
	case errors.Is(err, panecmd.ErrNotInPane):
		return dict.Current().PaneOutside()
	case errors.Is(err, panecmd.ErrNoServer):
		return dict.Current().PaneNoServe(err)
	}
	return refused(dict.Current(), err)
}
