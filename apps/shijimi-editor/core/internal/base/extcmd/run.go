// Package extcmd runs the external commands of the editor (git, gh, glab,
// tea) in a folder. In a folder that is not trusted, a command runs only as
// the table of commands allows (table.go), restricted (restrict.go); which
// folders are trusted is not decided here.
package extcmd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// gitSafeConfig goes before the arguments of every git the editor runs. Many of
// them run without the user typing git (the status of the file tree, the diff,
// the list of files), so a command named in the repository's config
// (core.fsmonitor) is not run.
var gitSafeConfig = []string{"-c", "core.fsmonitor=false"}

// GitCommand is how the editor starts git: every git goes through it, so
// gitSafeConfig is added in one place.
func GitCommand(args ...string) *exec.Cmd {
	return exec.Command("git", append(append([]string{}, gitSafeConfig...), args...)...)
}

// Command is the command name with args to run in dir. In a folder that is not
// trusted, a command runs only as the table of commands allows (extCommands,
// RestrictedArgs), with the restriction; any other does not run (the error).
func Command(dir, name string, args ...string) (*exec.Cmd, error) {
	r, restricted := restrictionOf(dir)
	withEnv := false
	if restricted {
		var err error
		if args, withEnv, err = RestrictedArgs(name, args); err != nil {
			return nil, err
		}
	}
	var cmd *exec.Cmd
	if name == "git" {
		cmd = GitCommand(args...)
	} else {
		cmd = exec.Command(name, args...)
	}
	cmd.Dir = dir
	if withEnv {
		cmd.Env = append(os.Environ(), r.env()...)
	}
	return cmd, nil
}

// Run runs the command name with args in dir, with stdin (nil: none), and
// gives what it printed. In a folder that is not trusted it runs only as
// Command allows; a command that does not run there gives ErrRestricted.
func Run(dir string, stdin []byte, name string, args ...string) ([]byte, error) {
	cmd, err := Command(dir, name, args...)
	if err != nil {
		return nil, err
	}
	return Output(cmd, stdin, name)
}

// Output runs cmd (the command name) with stdin, and gives what it printed;
// the error has the first line of what it wrote to its standard error.
func Output(cmd *exec.Cmd, stdin []byte, name string) ([]byte, error) {
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("%s: %s", name, firstLine(msg))
	}
	return out, nil
}

// firstLine is the first line of s.
func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}
