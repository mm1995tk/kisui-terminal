// Package clipboard is the clipboard of the operating system, reached through
// the helper tools that are installed (wl-copy, xclip, xsel, pbcopy).
package clipboard

import (
	"os"
	"os/exec"
	"strings"
)

type tool struct {
	copy  []string
	paste []string
	env   string // required environment variable, if any
}

var tools = []tool{
	{copy: []string{"wl-copy"}, paste: []string{"wl-paste", "-n"}, env: "WAYLAND_DISPLAY"},
	{copy: []string{"xclip", "-selection", "clipboard"}, paste: []string{"xclip", "-o", "-selection", "clipboard"}, env: "DISPLAY"},
	{copy: []string{"xsel", "-ib"}, paste: []string{"xsel", "-ob"}, env: "DISPLAY"},
	{copy: []string{"pbcopy"}, paste: []string{"pbpaste"}, env: ""},
}

func find() *tool {
	for i := range tools {
		t := &tools[i]
		if t.env != "" && os.Getenv(t.env) == "" {
			continue
		}
		if _, err := exec.LookPath(t.copy[0]); err == nil {
			return t
		}
	}
	return nil
}

// Write copies s to the clipboard, and reports whether there is a helper tool
// for it. That the tool fails is ignored.
func Write(s string) bool {
	t := find()
	if t == nil {
		return false
	}
	cmd := exec.Command(t.copy[0], t.copy[1:]...)
	cmd.Stdin = strings.NewReader(s)
	_ = cmd.Start()
	go cmd.Wait()
	return true
}

// Read returns the text on the clipboard. ok is false when no helper tool is
// installed or it fails.
func Read() (text string, ok bool) {
	t := find()
	if t == nil {
		return "", false
	}
	out, err := exec.Command(t.paste[0], t.paste[1:]...).Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}
