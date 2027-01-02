package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// "kisui sidebar", "kisui scale", "kisui notice" and "kisui mascot": the
// Commands of the window that act on the whole window (#517), not on a tab.
// Each asks the window (package subcommand), which does what the key of the Command
// does. The window takes them only from a pane of the computer it runs on.

// runSidebarToggle is "kisui sidebar toggle": show or hide the sidebar.
func runSidebarToggle(args []string) int {
	return runWindowNoArgs(args, dict.Dict.SidebarToggleUsage, "sidebar toggle", "sidebar.toggle")
}

// runScale is "kisui scale in|out|reset": make the display larger, smaller,
// or the original size (while a browser tab is shown, the size of its page,
// as the key does).
func runScale(args []string) int {
	if subcommand.IsHelp(args) {
		fmt.Println(dict.Current().ScaleUsage())
		return 0
	}
	if len(args) != 1 || (args[0] != "in" && args[0] != "out" && args[0] != "reset") {
		fmt.Fprintln(os.Stderr, dict.Current().ScaleUsage())
		return 2
	}
	return subcommand.WindowRun("scale", "scale", map[string]any{"action": args[0]}, nil)
}

// runNoticeUpdate is "kisui notice update": update to the new version that a
// notice offers, and restart.
func runNoticeUpdate(args []string) int {
	return runWindowNoArgs(args, dict.Dict.NoticeUpdateUsage, "notice update", "notice.update")
}

// runNoticeDismiss is "kisui notice dismiss": dismiss the newest notice.
func runNoticeDismiss(args []string) int {
	return runWindowNoArgs(args, dict.Dict.NoticeDismissUsage, "notice dismiss", "notice.dismiss")
}

// runNoticeFocusNotified is "kisui notice focus-notified": go to the pane that
// showed the last notification.
func runNoticeFocusNotified(args []string) int {
	return runWindowNoArgs(args, dict.Dict.NoticeFocusNotifiedUsage, "notice focus-notified", "notice.focusNotified")
}

// runNoticeOpenDownload is "kisui notice open-download <name>": open the file
// the built-in browser downloaded last, only when its name is name (a page
// can make any file the last download), and print its name.
func runNoticeOpenDownload(args []string) int {
	if subcommand.IsHelp(args) {
		fmt.Println(dict.Current().NoticeOpenDownloadUsage())
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, nil)
	if !ok || len(f.Rest) != 1 || strings.TrimSpace(f.Rest[0]) == "" {
		fmt.Fprintln(os.Stderr, dict.Current().NoticeOpenDownloadUsage())
		return 2
	}
	return printDownload("notice open-download", "notice.openDownload", map[string]any{"name": f.Rest[0]})
}

// runNoticeRevealDownload is "kisui notice reveal-download": show the folder
// of the file the built-in browser downloaded last, and print its name.
func runNoticeRevealDownload(args []string) int {
	if code, done := noArgs(args, dict.Dict.NoticeRevealDownloadUsage); done {
		return code
	}
	return printDownload("notice reveal-download", "notice.revealDownload", nil)
}

// printDownload asks the window to do command on the last download and
// prints the name of the file it answers.
func printDownload(name, command string, args any) int {
	var out struct {
		Name string `json:"name"`
	}
	if code := subcommand.WindowRun(name, command, args, &out); code != 0 {
		return code
	}
	fmt.Println(tableCell(out.Name))
	return 0
}

// mascotList is the answer to "mascot.list". "kisui mascot list --json"
// prints it as it is.
type mascotList struct {
	// Current is the name of the character in use, null when none is chosen.
	Current *string       `json:"current"`
	Entries []mascotEntry `json:"entries"`
}

// mascotEntry is one character of mascotList.
type mascotEntry struct {
	Name string `json:"name"`
	// Error is why the character cannot be used, null when it can.
	Error *string `json:"error"`
}

// runMascotList is "kisui mascot list [--json]": the characters that can be
// chosen, with a "*" in front of the one in use.
func runMascotList(args []string) int {
	if subcommand.IsHelp(args) {
		fmt.Println(dict.Current().MascotListUsage())
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, []string{"--json"})
	if !ok || len(f.Rest) != 0 {
		fmt.Fprintln(os.Stderr, dict.Current().MascotListUsage())
		return 2
	}
	var out mascotList
	if code := subcommand.WindowRun("mascot list", "mascot.list", nil, &out); code != 0 {
		return code
	}
	var err error
	if f.On["--json"] {
		if out.Entries == nil {
			out.Entries = []mascotEntry{}
		}
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		err = e.Encode(out)
	} else {
		err = writeMascotList(os.Stdout, out)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError("mascot list", err))
		return 1
	}
	return 0
}

// writeMascotList writes the characters for a person: one line each, "*" in
// front of the one in use, and why after one that cannot be used.
func writeMascotList(w io.Writer, l mascotList) error {
	var b strings.Builder
	for _, e := range l.Entries {
		mark := " "
		if l.Current != nil && *l.Current == e.Name {
			mark = "*"
		}
		line := mark + " " + tableCell(e.Name)
		if e.Error != nil {
			line += "  (" + tableCell(*e.Error) + ")"
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// runMascotSelect is "kisui mascot select <name>": use the character name
// (written to config.local.toml, as the key does; no dialog opens).
func runMascotSelect(args []string) int {
	if subcommand.IsHelp(args) {
		fmt.Println(dict.Current().MascotSelectUsage())
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, nil)
	if !ok || len(f.Rest) != 1 || strings.TrimSpace(f.Rest[0]) == "" {
		fmt.Fprintln(os.Stderr, dict.Current().MascotSelectUsage())
		return 2
	}
	return subcommand.WindowRun("mascot select", "mascot.select", map[string]any{"name": f.Rest[0]}, nil)
}

// runMascotReload is "kisui mascot reload": read the character in use again.
func runMascotReload(args []string) int {
	return runWindowNoArgs(args, dict.Dict.MascotReloadUsage, "mascot reload", "mascot.reload")
}

// runWindowNoArgs asks the window to do command, which takes no arguments.
// usage is its usage and name the words after "kisui".
func runWindowNoArgs(args []string, usage dict.Sentence, name, command string) int {
	if code, done := noArgs(args, usage); done {
		return code
	}
	return subcommand.WindowRun(name, command, nil, nil)
}
