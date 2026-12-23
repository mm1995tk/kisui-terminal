package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mm1995tk/kisui-terminal/core/i18n"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// runUpdate is "kisui update": the window of the pane it runs in looks for a
// newer version of kisui-terminal now. When there is one, the window shows its
// "a new version is available" notice (the same one as at start-up). It prints
// what the window found and returns the process exit code.
func runUpdate(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(i18n.Current().UpdateUsage())
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, i18n.Current().UpdateUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.Current().PaneOutside())
		return 1
	}
	r, err := pane.Do(panecmd.Request{
		Cmd:        "update",
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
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
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, i18n.Dictionary.UpdateFailed))
		return 1
	}
	return printUpdate(os.Stdout, os.Stderr, r.Update)
}

// printUpdate writes what the window found (u) and returns the exit code: 0
// unless the check failed.
func printUpdate(stdout, stderr io.Writer, u *panecmd.UpdateResult) int {
	switch {
	case u == nil:
		fmt.Fprintln(stderr, i18n.Current().UpdateFailed(errors.New("no answer")))
		return 1
	case u.Status == panecmd.UpdateAvailable:
		fmt.Fprintln(stdout, i18n.Current().UpdateAvailable(u.Version, u.Current))
	case u.Status == panecmd.UpdateLatest:
		fmt.Fprintln(stdout, i18n.Current().UpdateLatest(u.Current))
	case u.Status == panecmd.UpdateManual:
		fmt.Fprintln(stdout, i18n.Current().UpdateManual())
	default:
		fmt.Fprintln(stderr, i18n.Current().UpdateCheckFailed(u.Error))
		return 1
	}
	return 0
}
