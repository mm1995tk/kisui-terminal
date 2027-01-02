// Package browser is the browser of this machine, reached through the command
// that opens a URL (xdg-open, open).
package browser

import (
	"bytes"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// openers lists the commands that open a URL in the default browser, per OS.
var openers = map[string][]string{
	"linux":  {"xdg-open"},
	"darwin": {"open"},
}

// Open runs the opener and waits for it, so a non-zero exit is reported.
func Open(url string) error {
	for _, name := range openers[runtime.GOOS] {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		var stderr bytes.Buffer
		cmd := exec.Command(path, url)
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			if out := strings.TrimSpace(stderr.String()); out != "" {
				return msg.Err2(dict.Dict.OpenFailed, name, out)
			}
			return msg.Err2(dict.Dict.OpenFailedErr, name, err)
		}
		return nil
	}
	if len(openers[runtime.GOOS]) == 0 {
		return msg.Err1(dict.Dict.OpenUnsupportedOS, runtime.GOOS)
	}
	return msg.Err1(dict.Dict.OpenNoOpener, strings.Join(openers[runtime.GOOS], " / "))
}

// Remote reports whether the editor runs over SSH, where a browser opened here
// would not appear on the screen of the person.
func Remote() bool {
	return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != ""
}
