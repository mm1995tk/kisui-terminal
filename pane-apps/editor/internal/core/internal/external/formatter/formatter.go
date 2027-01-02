// Package formatter runs the formatter command that the settings name for a
// language.
package formatter

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// timeout bounds one run.
const timeout = 10 * time.Second

// Run gives text as f formats it: text goes to the standard input of the
// command, which runs in the folder root, and its standard output is the answer.
// name stands in the arguments for "%{buffer_name}".
func Run(f *settings.Formatter, root, name, text string) (string, error) {
	args := make([]string, len(f.Args))
	for i, s := range f.Args {
		args[i] = strings.ReplaceAll(s, "%{buffer_name}", name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, f.Command, args...)
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(text)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "", msg.Err2(dict.Dict.FormatterTimeout, f.Command, int(timeout.Seconds()))
	case err != nil:
		return "", errors.New(firstNonEmptyLine(stderr.String(), err.Error()))
	}
	return stdout.String(), nil
}

// firstNonEmptyLine returns the first non-empty line of s, or def when there is none.
func firstNonEmptyLine(s, def string) string {
	for l := range strings.SplitSeq(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return def
}
