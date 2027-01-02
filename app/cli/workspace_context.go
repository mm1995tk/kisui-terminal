package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/core/contextrule"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// "kisui workspace context": read the Workspace context of the workspace of
// this pane (the URLs and the folder paths the user registered to it), and
// "kisui workspace context add": add a URL or a folder of this machine to it.
// The window asks the person at it every time before it adds, shows all of
// what is added, and does not remember the answer, so only what a person saw
// and allowed gets in (as when they add it with the keys); there is no command
// that changes or removes an item. The window picks the workspace from the
// machine that asked and the terminal tab of the pane; no argument chooses one
// (app/desktop/src/features/workspace_context/context-commands.ts has the rule).
//
// "kisui global-context" (global_context.go) does the same with the Global
// context, which belongs to no workspace; the checks, the table and the
// request of "add" here are used by both.

// contextInfo is one item of the answer to "workspace.context" and
// "global.context". "kisui workspace context --json" and "kisui
// global-context --json" print these as they are, so the names of the
// fields are what an agent reads. A kind to come (a note) adds its own fields.
type contextInfo struct {
	// Kind is "url" or "path".
	Kind string `json:"kind"`
	// Title is the title, or "". It is the title the user gave, unless
	// TitleFrom says where else it came from.
	Title string `json:"title"`
	// TitleFrom is "page" when the title of a "url" is the title of the web
	// page, taken when the user registered the page they were looking at:
	// text the page chose, not the user. It is left out for a title the
	// user gave, and for no title.
	TitleFrom string `json:"titleFrom,omitempty"`
	// URL is the http or https URL of a "url".
	URL string `json:"url,omitempty"`
	// Machine is the machine the folder of a "path" is on, by the name
	// --machine takes ("local" for the computer the window runs on).
	Machine string `json:"machine,omitempty"`
	// Unlisted is true when the machine of a "path" is not in the machine list
	// of the window any more: Machine is then the ssh destination it was
	// registered with, which --machine does not take.
	Unlisted bool `json:"unlisted,omitempty"`
	// Path is the folder of a "path": an absolute path, or "~" or "~/...".
	Path string `json:"path,omitempty"`
}

// titleFromPage is the TitleFrom of a title taken from the web page.
const titleFromPage = "page"

// shownContextTitle is the title as the table and the line of "add" print
// it: a title taken from the web page is marked, so that a reader does not
// take it for one the user gave.
func shownContextTitle(it contextInfo) string {
	if it.Title != "" && it.TitleFrom == titleFromPage {
		return dict.Current().WorkspaceContextFromPage() + " " + it.Title
	}
	return it.Title
}

// contextWorkspace is the workspace the items belong to.
type contextWorkspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// contextOutput is the answer to "workspace.context", and what --json prints.
type contextOutput struct {
	Workspace contextWorkspace `json:"workspace"`
	Items     []contextInfo    `json:"items"`
	// Omitted is the number of items the list in the window shows but this
	// answer leaves out: they hold a character that
	// must not be printed, do not follow the rules of registering, or did not
	// fit in the size the answer may have. An item the window dropped when it
	// read its file is not in that list, and is not counted.
	Omitted int `json:"omitted"`
}

// printableContext is out with only what may be printed: the items that
// printableItems keeps (the others are counted in Omitted), and the id and the
// name of the workspace when they have the form of a name.
func printableContext(out contextOutput) contextOutput {
	if !contextrule.ValidName(out.Workspace.ID) {
		out.Workspace.ID = ""
	}
	if !contextrule.ValidName(out.Workspace.Name) {
		out.Workspace.Name = ""
	}
	kept, dropped := printableItems(out.Items)
	out.Items = kept
	out.Omitted += dropped
	return out
}

// printableItems keeps the items that have the form of the Workspace context
// (app/core/contextrule: allowed characters only, single spaces, an http or https
// URL without a user name, an absolute or "~" path), never nil, and counts
// the others in dropped. The window checked them already; this checks again
// where they are printed, because the answer came through "kisui serve" of
// this machine.
func printableItems(items []contextInfo) (kept []contextInfo, dropped int) {
	kept = []contextInfo{}
	for _, it := range items {
		ok := contextrule.ValidTitle(it.Title)
		switch it.Kind {
		case "url":
			ok = ok && contextrule.ValidURL(it.URL) && it.Machine == "" && it.Path == "" && !it.Unlisted &&
				(it.TitleFrom == "" || it.TitleFrom == titleFromPage && it.Title != "")
		case "path":
			ok = ok && contextrule.ValidPath(it.Path) && it.Machine != "" && contextrule.ValidName(it.Machine) &&
				it.URL == "" && it.TitleFrom == ""
		default:
			ok = false
		}
		if !ok {
			dropped++
			continue
		}
		kept = append(kept, it)
	}
	return kept, dropped
}

// runWorkspaceContext is "kisui workspace context [--json]": the Workspace
// context of the workspace the terminal tab of this pane is in.
func runWorkspaceContext(args []string) int {
	usage := dict.Current().WorkspaceContextUsage()
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, []string{"--json"})
	if !ok || len(f.Rest) != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	var out contextOutput
	if code := subcommand.WindowRun("workspace context", "workspace.context", map[string]any{}, &out); code != 0 {
		return code
	}
	out = printableContext(out)
	var err error
	if f.On["--json"] {
		err = writeWorkspaceContextJSON(os.Stdout, out)
	} else {
		err = writeContextItems(os.Stdout, out.Items)
		if err == nil && out.Omitted > 0 {
			fmt.Fprintln(os.Stderr, dict.Current().WorkspaceContextOmitted(out.Omitted))
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError("workspace context", err))
		return 1
	}
	return 0
}

// writeWorkspaceContextJSON writes the answer as {"workspace": {...},
// "items": [...], "omitted": n}, no items as [].
func writeWorkspaceContextJSON(w io.Writer, out contextOutput) error {
	if out.Items == nil {
		out.Items = []contextInfo{}
	}
	return writeContextJSON(w, out)
}

// writeContextJSON writes v as indented JSON, with & of a URL as it is.
func writeContextJSON(w io.Writer, v any) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	e.SetEscapeHTML(false)
	return e.Encode(v)
}

// writeContextItems writes the items as a table for a person: one line
// each, with the kind, the title, the machine (of a path) and the URL or path.
func writeContextItems(w io.Writer, items []contextInfo) error {
	rows := [][]string{dict.Current().WorkspaceContextHeader()}
	for _, it := range items {
		where := it.URL
		if it.Kind == "path" {
			where = it.Path
		}
		machine := it.Machine
		if it.Unlisted {
			machine += " " + dict.Current().WorkspaceContextUnlisted()
		}
		rows = append(rows, []string{tableCell(it.Kind), tableCell(shownContextTitle(it)), tableCell(machine), tableCell(where)})
	}
	_, err := io.WriteString(w, subcommand.AlignColumns(rows))
	return err
}

// contextAddArgs is the request of "workspace.context.add" and
// "global.context.add".
type contextAddArgs struct {
	// Kind is "url" or "path".
	Kind string `json:"kind"`
	// Value is the URL, or the folder of this machine (absolute, or "~" or
	// "~/..."). The window checks it again, and the folder is on the machine
	// of the pane: no argument chooses another machine.
	Value string `json:"value"`
	// Title is the title, or "".
	Title string `json:"title,omitempty"`
}

// contextAddOutput is the answer to "workspace.context.add".
type contextAddOutput struct {
	// Status is "added", or "had" when the workspace had it already (the
	// window then changes nothing, not even the title).
	Status    string           `json:"status"`
	Workspace contextWorkspace `json:"workspace"`
	Item      contextInfo      `json:"item"`
}

// contextAddRequest makes the request of "kisui workspace context add" and
// "kisui global-context add" from the argument and the title. An argument with "://" is a URL, anything else a
// folder of this machine (home is the home folder, for "~" and "~/..."): it
// must be a folder, as the system finds it. A relative path is made absolute
// from cwd. A path with a "." or ".." component is sent as the real folder it
// names (symbolic links resolved): removing ".." as text could name another
// folder when the part before it is a link. Any other path is sent as it is
// ("~" and "~/..." too); the window checks the rest of the rules.
func contextAddRequest(arg, title, cwd, home string) (contextAddArgs, error) {
	if strings.Contains(arg, "://") {
		return contextAddArgs{Kind: "url", Value: arg, Title: title}, nil
	}
	tilde := arg == "~" || strings.HasPrefix(arg, "~/")
	// the path the system looks up, with no part changed as text
	local := arg
	switch {
	case tilde:
		local = home + strings.TrimPrefix(arg, "~")
	case !filepath.IsAbs(arg):
		local = cwd + string(filepath.Separator) + arg
	}
	notFolder := func(why error) error {
		return errors.New(dict.Current().WorkspaceContextAddNotFolder(arg, why))
	}
	st, err := os.Stat(local)
	if err != nil {
		return contextAddArgs{}, notFolder(err)
	}
	if !st.IsDir() {
		return contextAddArgs{}, notFolder(errors.New(dict.Current().WorkspaceContextAddFile()))
	}
	value := arg
	switch {
	case hasDotPart(arg):
		if value, err = filepath.EvalSymlinks(local); err != nil {
			return contextAddArgs{}, notFolder(err)
		}
	case !tilde:
		// with no "." or "..", Clean only drops repeated and trailing slashes
		value = filepath.Clean(local)
	}
	return contextAddArgs{Kind: "path", Value: value, Title: title}, nil
}

// hasDotPart reports whether the path p has a "." or ".." component.
func hasDotPart(p string) bool {
	for part := range strings.SplitSeq(p, string(filepath.Separator)) {
		if part == "." || part == ".." {
			return true
		}
	}
	return false
}

// runWorkspaceContextAdd is "kisui workspace context add [--title <title>]
// <url|path>": add a URL, or a folder of this machine, to the Workspace
// context of the workspace of this pane. The window asks the person at it
// every time; it adds nothing when they do not allow it.
func runWorkspaceContextAdd(args []string) int {
	var out contextAddOutput
	code := runContextAdd("workspace context add", "workspace.context.add", dict.Current().WorkspaceContextAddUsage(), args, &out)
	if code == 0 && !subcommand.IsHelp(args) {
		fmt.Println(contextAddText(out))
	}
	return code
}

// runContextAdd is what the commands that add an item share: it reads args,
// asks the window to do command, and reads its answer into out. name is the
// words after "kisui", for the message of a failure. With --help it prints
// usage and does not touch out. It returns the process exit code.
func runContextAdd(name, command, usage string, args []string, out any) int {
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, []string{"--title"}, nil)
	if !ok || len(f.Rest) != 1 || strings.TrimSpace(f.Rest[0]) == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError(name, err))
		return 1
	}
	home, _ := os.UserHomeDir()
	rq, err := contextAddRequest(f.Rest[0], f.Value["--title"], cwd, home)
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError(name, err))
		return 1
	}
	// the window asks a person, so "kisui serve" waits longer
	return subcommand.WindowRunWith(name, panecmd.Request{
		Command:    command,
		Long:       true,
		Cmd:        "",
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
		Args:       nil,
		Probe:      false,
		Program:    "",
	}, rq, out)
}

// contextAddText is the line "kisui workspace context add" prints: whether it
// was added or was there already, the workspace, and the item.
func contextAddText(out contextAddOutput) string {
	sentence := dict.Dict.WorkspaceContextAddAdded
	if out.Status == "had" {
		sentence = dict.Dict.WorkspaceContextAddHad
	}
	ws := formOrEmpty(out.Workspace.Name, contextrule.ValidName)
	if ws == "" {
		ws = formOrEmpty(out.Workspace.ID, contextrule.ValidName)
	}
	return sentence(dict.Current(), tableCell(ws), tableCell(contextItemText(out.Item)))
}

// formOrEmpty is s, or "" when it does not have the form valid checks. The
// answer came through "kisui serve", so "add" checks it again, as "kisui
// workspace context" does.
func formOrEmpty(s string, valid func(string) bool) string {
	if !valid(s) {
		return ""
	}
	return s
}

// contextItemText is an item in the line "add" prints: the URL, or the machine
// and the folder, and the title. A part that does not have the form of the
// Workspace context is left out.
func contextItemText(it contextInfo) string {
	what := formOrEmpty(it.URL, contextrule.ValidURL)
	if it.Kind == "path" {
		what = formOrEmpty(it.Machine, contextrule.ValidName) + ": " + formOrEmpty(it.Path, contextrule.ValidPath)
	}
	if t := formOrEmpty(it.Title, contextrule.ValidTitle); t != "" {
		what += " (" + shownContextTitle(contextInfo{
			Title:     t,
			TitleFrom: it.TitleFrom,
			Kind:      "",
			URL:       "",
			Machine:   "",
			Unlisted:  false,
			Path:      "",
		}) + ")"
	}
	return what
}
