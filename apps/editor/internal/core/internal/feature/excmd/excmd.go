// Package excmd is the ":" commands: what each is called and what it is given. A key can
// be bound to one (config.toml), and an agent runs them (shj exec). What a command does is
// the editor's to know, and which ones an agent may run is flow/agentlink's.
package excmd

import (
	"strconv"
	"strings"
)

// Command is what a ":" command asks for. There is a type for each part of the editor that
// carries some out, so that a part reads only its own.
//
//sumtype:decl
type Command interface{ command() }

// Unknown is a line whose name no command has.
type Unknown struct{}

// GoTo goes to a line of the text.
type GoTo struct{ Line int }

// Files is about the files that are open.
type Files struct {
	Do    FilesDo
	Arg   string
	Force bool // the form with "!", which loses what is not saved
}

// FilesDo is what Files does.
type FilesDo int

const (
	Save        FilesDo = iota // save the file, under the name given if there is one
	SaveAll                    // save every changed file
	Open                       // open the file given, or pick one
	New                        // make the file given
	Close                      // close the file
	CloseAll                   // close every file
	CloseOthers                // close every file but this one
	Reload                     // read the file from the disk again
	CopyRel                    // copy the path of the file, from the folder
	CopyAbs                    // copy its whole path
)

// Leave ends the editor.
type Leave struct {
	Do    LeaveDo
	Force bool // the form with "!", which loses what is not saved
}

// LeaveDo is what Leave does first.
type LeaveDo int

const (
	Quit        LeaveDo = iota // nothing
	SaveQuit                   // save the file
	SaveAllQuit                // save every changed file
)

// Language is for the language servers.
type Language struct{ Do LanguageDo }

// LanguageDo is what Language does.
type LanguageDo int

const (
	Format     LanguageDo = iota // format the file
	Signature                    // show the parameters of the call at the cursor
	CodeAction                   // list the quick fixes
	Symbols                      // list the symbols of the file
	AllSymbols                   // list the symbols of the project
	RestartLSP                   // start the language servers again
)

// Diff opens, changes or ends diff mode (gitdiff.State.Command).
type Diff struct{ Arg string }

// PullRequest compares with the pull request given, or picks one.
type PullRequest struct{ Arg string }

// Search opens the project search, for Arg if there is one.
type Search struct {
	Arg     string
	Replace bool
}

// Layout is about the regions of the screen.
type Layout struct {
	Do  LayoutDo
	Arg string
}

// LayoutDo is what Layout does.
type LayoutDo int

const (
	Shell   LayoutDo = iota // run the command given in the terminal, or show or hide it
	Preview                 // go on to the next way to show the Markdown preview
	Split                   // split the editor area
	Unsplit                 // end the split
	Tree                    // go to the file tree
)

// Settings is about the settings.
type Settings struct {
	Do  SettingsDo
	Arg string
}

// SettingsDo is what Settings does.
type SettingsDo int

const (
	Trust        SettingsDo = iota // ask whether the folder is trusted
	ReloadConfig                   // read the settings again
	Theme                          // take the theme given, or pick one
)

func (Unknown) command()     {}
func (GoTo) command()        {}
func (Files) command()       {}
func (Leave) command()       {}
func (Language) command()    {}
func (Diff) command()        {}
func (PullRequest) command() {}
func (Search) command()      {}
func (Layout) command()      {}
func (Settings) command()    {}

// Written is a command as it was written.
type Written struct {
	Command
	Name   string // the name it was called by
	Folder bool   // it needs a folder: single-file mode does not have it
}

// entry is a command: what it is called and what a line with one of its names asks for.
type entry struct {
	plain  []string
	forced []string // the names of the form with "!"
	folder bool     // it needs a folder
	read   func(arg string, force bool) Command
}

var commands = []entry{
	{plain: []string{"w", "write"}, forced: []string{"w!", "write!"}, folder: false, read: files(Save)},
	{plain: []string{"wa", "write-all"}, forced: nil, folder: false, read: files(SaveAll)},
	{plain: []string{"q", "quit", "qa", "quit-all"}, forced: []string{"q!", "quit!", "qa!", "quit-all!"}, folder: false, read: leave(Quit)},
	{plain: []string{"wq", "x", "write-quit"}, forced: []string{"wq!", "x!"}, folder: false, read: leave(SaveQuit)},
	{plain: []string{"wqa", "xa", "write-quit-all"}, forced: nil, folder: false, read: leave(SaveAllQuit)},
	{plain: []string{"o", "open", "e", "edit"}, forced: nil, folder: true, read: files(Open)},
	{plain: []string{"n", "new"}, forced: nil, folder: true, read: files(New)},
	{plain: []string{"bc", "bclose", "buffer-close"}, forced: []string{"bc!", "bclose!", "buffer-close!"}, folder: false, read: files(Close)},
	{plain: []string{"bca", "bclose-all", "buffer-close-all"}, forced: []string{"bca!", "bclose-all!", "buffer-close-all!"}, folder: false, read: files(CloseAll)},
	{plain: []string{"bco", "bclose-others", "buffer-close-others"}, forced: []string{"bco!", "bclose-others!", "buffer-close-others!"}, folder: false, read: files(CloseOthers)},
	{plain: []string{"fmt", "format"}, forced: nil, folder: false, read: language(Format)},
	{plain: []string{"signature", "sig"}, forced: nil, folder: false, read: language(Signature)},
	{plain: []string{"action", "code-action", "ca"}, forced: nil, folder: false, read: language(CodeAction)},
	{plain: []string{"symbol", "sym"}, forced: nil, folder: false, read: language(Symbols)},
	{plain: []string{"symbol-all", "sym-all"}, forced: nil, folder: false, read: language(AllSymbols)},
	{plain: []string{"copy-rel"}, forced: nil, folder: false, read: files(CopyRel)},
	{plain: []string{"copy-abs"}, forced: nil, folder: false, read: files(CopyAbs)},
	{plain: []string{"reload", "rl"}, forced: nil, folder: false, read: files(Reload)},
	{plain: []string{"sh", "run", "!"}, forced: nil, folder: true, read: layout(Shell)},
	{plain: []string{"preview", "md"}, forced: nil, folder: false, read: layout(Preview)},
	{plain: []string{"vsplit", "vs", "split", "sp"}, forced: nil, folder: true, read: layout(Split)},
	{plain: []string{"only", "on"}, forced: nil, folder: true, read: layout(Unsplit)},
	{plain: []string{"gitdiff", "gd", "review"}, forced: nil, folder: true, read: func(arg string, _ bool) Command { return Diff{Arg: arg} }},
	{plain: []string{"pr"}, forced: nil, folder: true, read: func(arg string, _ bool) Command { return PullRequest{Arg: arg} }},
	{plain: []string{"grep", "rg"}, forced: nil, folder: true, read: func(arg string, _ bool) Command { return Search{Arg: arg, Replace: false} }},
	{plain: []string{"replace", "rep"}, forced: nil, folder: true, read: func(arg string, _ bool) Command { return Search{Arg: arg, Replace: true} }},
	{plain: []string{"lsp-restart"}, forced: nil, folder: true, read: language(RestartLSP)},
	{plain: []string{"trust"}, forced: nil, folder: false, read: settings(Trust)},
	{plain: []string{"config-reload"}, forced: nil, folder: false, read: settings(ReloadConfig)},
	{plain: []string{"theme"}, forced: nil, folder: false, read: settings(Theme)},
	{plain: []string{"tree", "explorer"}, forced: nil, folder: true, read: layout(Tree)},
}

func files(do FilesDo) func(string, bool) Command {
	return func(arg string, force bool) Command { return Files{Do: do, Arg: arg, Force: force} }
}

func leave(do LeaveDo) func(string, bool) Command {
	return func(_ string, force bool) Command { return Leave{Do: do, Force: force} }
}

func language(do LanguageDo) func(string, bool) Command {
	return func(string, bool) Command { return Language{Do: do} }
}

func layout(do LayoutDo) func(string, bool) Command {
	return func(arg string, _ bool) Command { return Layout{Do: do, Arg: arg} }
}

func settings(do SettingsDo) func(string, bool) Command {
	return func(arg string, _ bool) Command { return Settings{Do: do, Arg: arg} }
}

// called is what a name stands for.
type called struct {
	entry
	force bool
}

var byName = func() map[string]called {
	m := map[string]called{}
	for _, e := range commands {
		for _, name := range e.plain {
			m[name] = called{entry: e, force: false}
		}
		for _, name := range e.forced {
			m[name] = called{entry: e, force: true}
		}
	}
	return m
}()

// Parse reads line, which is without the ":": the number of a line, or a name and what
// the command is given.
func Parse(line string) Written {
	if n, err := strconv.Atoi(line); err == nil {
		return Written{Command: GoTo{Line: n}, Name: line, Folder: false}
	}
	name, arg, _ := strings.Cut(line, " ")
	c, ok := byName[name]
	if !ok {
		return Written{Command: Unknown{}, Name: name, Folder: false}
	}
	return Written{Command: c.read(strings.TrimSpace(arg), c.force), Name: name, Folder: c.folder}
}

// Number is what the command is given as the number of a pull request, 12 or #12.
func (c PullRequest) Number() (n int, ok bool) {
	n, err := strconv.Atoi(strings.TrimPrefix(c.Arg, "#"))
	return n, err == nil
}
