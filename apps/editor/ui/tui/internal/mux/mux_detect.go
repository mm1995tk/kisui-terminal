package mux

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// muxProcessNames maps the process name of a multiplexer to its name in
// [terminal] multiplexer. A name matches when the process name starts with it
// ("tmux: server" is how Linux shows the tmux server).
var muxProcessNames = []struct{ prefix, kind string }{
	{prefix: "herdr", kind: "herdr"},
	{prefix: "tmux", kind: "tmux"},
	{prefix: "zellij", kind: "zellij"},
	{prefix: "cmux", kind: "cmux"},
}

// processName is the name of a process without its folder (ps tells the path).
func processName(comm string) string { return filepath.Base(strings.TrimSpace(comm)) }

func muxKindOf(comm string) string {
	comm = processName(comm)
	for _, n := range muxProcessNames {
		if strings.HasPrefix(comm, n.prefix) {
			return n.kind
		}
	}
	return ""
}

// Around lists the multiplexers that the process pid runs in, the innermost
// first, from its parent processes. It stops at kisui-terminal: a multiplexer
// above it is one that kisui-terminal was started from, and the terminal pane is
// not in it, though its environment variables are there. Environment variables
// cannot tell which of several nested multiplexers is the inner one either.
// parents returns the parent pid and the name of a process; nil means the
// system's (/proc, or ps).
func Around(pid int, parents func(pid int) (int, string, bool)) []string {
	if parents == nil {
		parents = systemParent
	}
	var kinds []string
	cur, _, ok := parents(pid) // the parent of pid
	seen := map[int]bool{}
	for ok && cur > 1 && !seen[cur] {
		seen[cur] = true
		next, comm, ok2 := parents(cur) // the name of cur, and its parent
		if !ok2 || strings.HasPrefix(processName(comm), "kisui") {
			break
		}
		if k := muxKindOf(comm); k != "" {
			kinds = append(kinds, k)
		}
		cur = next
	}
	return kinds
}

// systemParent returns the parent pid and the name of process pid.
func systemParent(pid int) (int, string, bool) {
	if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil {
		// pid (comm) state ppid ...; comm may contain spaces and parentheses.
		s := string(b)
		l, r := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
		if l >= 0 && r > l {
			if f := strings.Fields(s[r+1:]); len(f) >= 2 {
				if ppid, err := strconv.Atoi(f[1]); err == nil {
					return ppid, s[l+1 : r], true
				}
			}
		}
	}
	// macOS and others: ps -o ppid=,comm= -p pid
	out, err := exec.Command("ps", "-o", "ppid=,comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, "", false
	}
	line := strings.TrimSpace(string(out))
	sp := strings.IndexAny(line, " \t")
	if sp < 0 {
		return 0, "", false
	}
	ppid, err := strconv.Atoi(line[:sp])
	if err != nil {
		return 0, "", false
	}
	return ppid, strings.TrimSpace(line[sp:]), true
}
