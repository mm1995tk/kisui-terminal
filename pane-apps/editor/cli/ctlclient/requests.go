package ctlclient

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"

// Each of these asks the editor t for one thing and returns what it says, "" for
// nothing. A path is absolute.

// Diff shows the diff mode, at the file path unless it is "".
func Diff(t Target, path string) (string, error) {
	return ask(t, core.CtlRequest{Cmd: "diff", Op: "", Path: path, Line: "", Text: "", Stops: nil})
}

// Exec runs the command line.
func Exec(t Target, line string) (string, error) {
	return ask(t, core.CtlRequest{Cmd: "exec", Op: "", Path: "", Line: line, Text: "", Stops: nil})
}

// Point shows the lines ("35" or "35-37") of the file path, with the words text in a
// bubble unless it is "".
func Point(t Target, path, lines, text string) (string, error) {
	return ask(t, core.CtlRequest{Cmd: "point", Op: "", Path: path, Line: lines, Text: text, Stops: nil})
}

// MarkAdd puts a mark with the words text on the line of the file path.
func MarkAdd(t Target, path, line, text string) (string, error) {
	return ask(t, core.CtlRequest{Cmd: "mark", Op: "add", Path: path, Line: line, Text: text, Stops: nil})
}

// MarkList lists the marks.
func MarkList(t Target) (string, error) {
	return ask(t, core.CtlRequest{Cmd: "mark", Op: "list", Path: "", Line: "", Text: "", Stops: nil})
}

// MarkClear removes the marks of the file path, or every mark when it is "".
func MarkClear(t Target, path string) (string, error) {
	return ask(t, core.CtlRequest{Cmd: "mark", Op: "clear", Path: path, Line: "", Text: "", Stops: nil})
}
