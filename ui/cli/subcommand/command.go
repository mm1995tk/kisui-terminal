// Package subcommand is what the commands of kisui are made of, for those in
// ui/cli and those of the Apps (apps/<name>/ui/cli) alike: the entry of a
// command, its flags, its tables, and the request to the window.
package subcommand

import "github.com/mm1995tk/kisui-terminal/dict"

// Command is a subcommand of kisui. A command has Run, or Sub: the commands
// under it ("kisui <group> <command>", such as "kisui pane split"), or both
// (Run takes the arguments that do not start with the name of one of Sub, as
// "kisui proxy" does). To add one, add it to the commands of ui/cli (or of its
// App, or to the Sub of its group) and its line of the help to dict.
type Command struct {
	Name string
	Args string        // the arguments in the help, such as "<file|url>"
	Help dict.Sentence // its line in the help
	Run  func(args []string) int
	Sub  []Command
}
