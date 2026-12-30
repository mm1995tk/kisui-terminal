// Package excmd is the ":" commands: what each is called and what it is given. A key can
// be bound to one (config.toml), and an agent runs them (shj exec). What a command does is
// the editor's to know, and which ones an agent may run is flow/agentlink's.
package excmd

import (
	"strconv"
	"strings"
)

// Do is what a command does.
type Do int

const (
	Unknown      Do = iota // no command has the name
	GoToLine               // go to the line Command.Line
	Save                   // save the file, under the name given if there is one
	SaveAll                // save every changed file
	Quit                   // end the editor
	SaveQuit               // save the file and end the editor
	SaveAllQuit            // save every changed file and end the editor
	Open                   // open the file given, or pick one
	New                    // make the file given
	Close                  // close the file
	CloseAll               // close every file
	CloseOthers            // close every file but this one
	Format                 // format the file
	Signature              // show the parameters of the call at the cursor
	CodeAction             // list the quick fixes
	Symbols                // list the symbols of the file
	AllSymbols             // list the symbols of the project
	CopyRel                // copy the path of the file, from the folder
	CopyAbs                // copy its whole path
	Reload                 // read the file from the disk again
	Shell                  // run the command given in the terminal, or show or hide it
	Preview                // go on to the next way to show the Markdown preview
	Split                  // split the editor area
	Unsplit                // end the split
	Diff                   // diff mode (gitdiff.State.Command)
	PullRequest            // compare with the pull request given, or pick one
	Grep                   // open the project search
	Replace                // open it to replace
	RestartLSP             // start the language servers again
	Trust                  // ask whether the folder is trusted
	ReloadConfig           // read the settings again
	Theme                  // take the theme given, or pick one
	Tree                   // go to the file tree
)

// Command is a command as it was written.
type Command struct {
	Do    Do
	Name  string // the name it was called by
	Arg   string // what follows the name
	Force bool   // the form with "!", which loses what is not saved
	Line  int    // of GoToLine
}

// names is what a command is called.
type names struct {
	plain  []string
	forced []string // the names of the form with "!"
	folder bool     // it needs a folder: single-file mode does not have it
}

var commands = map[Do]names{
	Save:         {plain: []string{"w", "write"}, forced: []string{"w!", "write!"}, folder: false},
	SaveAll:      {plain: []string{"wa", "write-all"}, forced: nil, folder: false},
	Quit:         {plain: []string{"q", "quit", "qa", "quit-all"}, forced: []string{"q!", "quit!", "qa!", "quit-all!"}, folder: false},
	SaveQuit:     {plain: []string{"wq", "x", "write-quit"}, forced: []string{"wq!", "x!"}, folder: false},
	SaveAllQuit:  {plain: []string{"wqa", "xa", "write-quit-all"}, forced: nil, folder: false},
	Open:         {plain: []string{"o", "open", "e", "edit"}, forced: nil, folder: true},
	New:          {plain: []string{"n", "new"}, forced: nil, folder: true},
	Close:        {plain: []string{"bc", "bclose", "buffer-close"}, forced: []string{"bc!", "bclose!", "buffer-close!"}, folder: false},
	CloseAll:     {plain: []string{"bca", "bclose-all", "buffer-close-all"}, forced: []string{"bca!", "bclose-all!", "buffer-close-all!"}, folder: false},
	CloseOthers:  {plain: []string{"bco", "bclose-others", "buffer-close-others"}, forced: []string{"bco!", "bclose-others!", "buffer-close-others!"}, folder: false},
	Format:       {plain: []string{"fmt", "format"}, forced: nil, folder: false},
	Signature:    {plain: []string{"signature", "sig"}, forced: nil, folder: false},
	CodeAction:   {plain: []string{"action", "code-action", "ca"}, forced: nil, folder: false},
	Symbols:      {plain: []string{"symbol", "sym"}, forced: nil, folder: false},
	AllSymbols:   {plain: []string{"symbol-all", "sym-all"}, forced: nil, folder: false},
	CopyRel:      {plain: []string{"copy-rel"}, forced: nil, folder: false},
	CopyAbs:      {plain: []string{"copy-abs"}, forced: nil, folder: false},
	Reload:       {plain: []string{"reload", "rl"}, forced: nil, folder: false},
	Shell:        {plain: []string{"sh", "run", "!"}, forced: nil, folder: true},
	Preview:      {plain: []string{"preview", "md"}, forced: nil, folder: false},
	Split:        {plain: []string{"vsplit", "vs", "split", "sp"}, forced: nil, folder: true},
	Unsplit:      {plain: []string{"only", "on"}, forced: nil, folder: true},
	Diff:         {plain: []string{"gitdiff", "gd", "review"}, forced: nil, folder: true},
	PullRequest:  {plain: []string{"pr"}, forced: nil, folder: true},
	Grep:         {plain: []string{"grep", "rg"}, forced: nil, folder: true},
	Replace:      {plain: []string{"replace", "rep"}, forced: nil, folder: true},
	RestartLSP:   {plain: []string{"lsp-restart"}, forced: nil, folder: true},
	Trust:        {plain: []string{"trust"}, forced: nil, folder: false},
	ReloadConfig: {plain: []string{"config-reload"}, forced: nil, folder: false},
	Theme:        {plain: []string{"theme"}, forced: nil, folder: false},
	Tree:         {plain: []string{"tree", "explorer"}, forced: nil, folder: true},
}

// called is what each name stands for.
type called struct {
	do    Do
	force bool
}

var byName = func() map[string]called {
	m := map[string]called{}
	for do, n := range commands {
		for _, name := range n.plain {
			m[name] = called{do: do, force: false}
		}
		for _, name := range n.forced {
			m[name] = called{do: do, force: true}
		}
	}
	return m
}()

// Parse reads line, which is without the ":": the number of a line, or a name and what
// the command is given.
func Parse(line string) Command {
	if n, err := strconv.Atoi(line); err == nil {
		return Command{Do: GoToLine, Name: line, Arg: "", Force: false, Line: n}
	}
	name, arg, _ := strings.Cut(line, " ")
	c := byName[name] // Unknown for a name that is not there
	return Command{Do: c.do, Name: name, Arg: strings.TrimSpace(arg), Force: c.force, Line: 0}
}

// NeedsFolder reports whether single-file mode does not have the command.
func (c Command) NeedsFolder() bool { return commands[c.Do].folder }

// Number is what the command is given as the number of a pull request, 12 or #12.
func (c Command) Number() (n int, ok bool) {
	n, err := strconv.Atoi(strings.TrimPrefix(c.Arg, "#"))
	return n, err == nil
}
