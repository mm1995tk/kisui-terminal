package web

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/mm1995tk/kisui-terminal/core/config"
)

// machine is an entry of [[gui.machines]], in the shape the window reads
// (ConfigMachine), with command: how to run a command on the machine with its
// standard input and output (such as ["docker", "exec", "-i", "app"]). Without
// it, the machine is reached with "ssh <ssh>".
type machine struct {
	SSH         string   `toml:"ssh" json:"ssh"`
	Name        string   `toml:"name" json:"name,omitempty"`
	StartDir    string   `toml:"start_dir" json:"startDir,omitempty"`
	Shell       string   `toml:"shell" json:"shell,omitempty"`
	AllowPaneTo []string `toml:"allow_pane_to" json:"allowPaneTo,omitempty"`
	Command     []string `toml:"command" json:"-"`
}

// gui is what the window reads at start (GuiConfig). The browser version has
// no built-in browser, and does not write the settings yet.
type gui struct {
	Machines        []machine `json:"machines"`
	Browser         bool      `json:"browser"`
	Shortcuts       []any     `json:"shortcuts"`
	PasskeyRejected []string  `json:"passkeyRejected"`
}

type file struct {
	UILanguage string `toml:"ui-language"`
	GUI        struct {
		Machines []machine `toml:"machines"`
	} `toml:"gui"`
}

func readFiles(suffix string) []file {
	dir, ok := config.UserDir(suffix)
	if !ok {
		return nil
	}
	var out []file
	for _, name := range []string{"config.toml", "config.local.toml"} {
		var f file
		if _, err := toml.DecodeFile(filepath.Join(dir, name), &f); err == nil {
			out = append(out, f)
		}
	}
	return out
}

// guiConfig merges [[gui.machines]] of the two files the way the shell does:
// by ssh, an entry of config.local.toml replacing the one of config.toml.
func guiConfig(suffix string) gui {
	g := gui{Machines: []machine{}, Shortcuts: []any{}, PasskeyRejected: []string{}}
	idx := map[string]int{}
	for _, f := range readFiles(suffix) {
		for _, m := range f.GUI.Machines {
			if m.SSH == "" {
				continue
			}
			if i, ok := idx[m.SSH]; ok {
				g.Machines[i] = m
				continue
			}
			idx[m.SSH] = len(g.Machines)
			g.Machines = append(g.Machines, m)
		}
	}
	return g
}

func uiLanguageOf(suffix string) string {
	lang := "en"
	for _, f := range readFiles(suffix) {
		if f.UILanguage != "" {
			lang = f.UILanguage
		}
	}
	return lang
}

// sshHosts are the Host names of ~/.ssh/config without patterns.
func sshHosts() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return []string{}
	}
	f, err := os.Open(filepath.Join(home, ".ssh", "config"))
	if err != nil {
		return []string{}
	}
	defer f.Close()
	out := []string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 2 || !strings.EqualFold(fs[0], "host") {
			continue
		}
		for _, h := range fs[1:] {
			if !strings.ContainsAny(h, "*?!") {
				out = append(out, h)
			}
		}
	}
	return out
}
