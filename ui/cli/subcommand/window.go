package subcommand

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/dict"
)

// The commands that ask the window ("kisui tab" and the ones to come). The
// window owns its workspaces, tabs, focus and what is shown, so "kisui serve"
// passes the request on without looking at it (the request "window" of
// core/panecmd): a name written like the id of a command of the window
// ("tab.rename") and its arguments as a JSON object. The window does it and
// answers with JSON. To add such a command, add it to the commands and
// call WindowRun; "kisui serve" stays as it is, and the window gets a handler
// of that name (ui/gui/src/features/commands/windowRun.ts).

// WindowRun asks the window to do command with args (marshalled to a JSON
// object; nil for none) and reads its answer into out (nil to drop it). name
// is the words after "kisui" ("tab rename"), for the message of a failure,
// which it writes to stderr. It returns the process exit code.
func WindowRun(name, command string, args, out any) int {
	return WindowRunWith(name, panecmd.Request{
		Command:    command,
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
		Long:       false,
		Probe:      false,
		Program:    "",
	}, args, out)
}

// WindowRunWith is WindowRun with the request to fill (for Long: a request
// the window asks a person about, which waits longer).
func WindowRunWith(name string, rq panecmd.Request, args, out any) int {
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	rq.Cmd = "window"
	if args != nil {
		if rq.Args, err = json.Marshal(args); err != nil {
			fmt.Fprintln(os.Stderr, WindowError(name, err))
			return 1
		}
	}
	r, err := pane.Do(rq)
	if err == nil && out != nil {
		if len(r.Result) == 0 {
			err = errors.New("the window answered nothing")
		} else {
			err = json.Unmarshal(r.Result, out)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, WindowError(name, err))
		return 1
	}
	return 0
}

// WindowError is the message for a failure of "kisui <name>".
func WindowError(name string, err error) string {
	switch {
	case errors.Is(err, panecmd.ErrNotInPane):
		return dict.Current().PaneOutside()
	case errors.Is(err, panecmd.ErrNoServer):
		return dict.Current().PaneNoServe(err)
	}
	return fmt.Sprintf("kisui %s: %s", name, err)
}

// Flags is what ParseFlags read: the values of the flags that take one, the
// flags without a value that were given, and the other words in order.
type Flags struct {
	Value map[string]string
	On    map[string]bool
	Rest  []string
}

// ParseFlags reads args: the flags of value take a value ("--flag v" or
// "--flag=v"; not blank), the ones of toggle take none. Each may come once,
// anywhere among the other words; after "--" every word is a plain word (for
// one that starts with "-"). It reports false for an unknown flag, a flag
// given twice, or a missing value.
func ParseFlags(args []string, value, toggle []string) (Flags, bool) {
	f := Flags{Value: map[string]string{}, On: map[string]bool{}, Rest: nil}
	has := func(list []string, s string) bool {
		return slices.Contains(list, s)
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			f.Rest = append(f.Rest, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "--") {
			if len(a) > 1 && a[0] == '-' {
				return Flags{Value: nil, On: nil, Rest: nil}, false
			}
			f.Rest = append(f.Rest, a)
			continue
		}
		name, v, inline := strings.Cut(a, "=")
		switch {
		case has(value, name):
			if _, dup := f.Value[name]; dup {
				return Flags{Value: nil, On: nil, Rest: nil}, false
			}
			if !inline {
				if i+1 >= len(args) {
					return Flags{Value: nil, On: nil, Rest: nil}, false
				}
				i++
				v = args[i]
			}
			if strings.TrimSpace(v) == "" {
				return Flags{Value: nil, On: nil, Rest: nil}, false
			}
			f.Value[name] = v
		case has(toggle, name) && !inline && !f.On[name]:
			f.On[name] = true
		default:
			return Flags{Value: nil, On: nil, Rest: nil}, false
		}
	}
	return f, true
}

// IsHelp reports whether args ask for the usage ("-h" or "--help" alone).
func IsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help")
}
