package session_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
)

// The nodes after a folder that opens are not sent again, also when they move by more
// rows than the 64 that one which moved is looked for in.
func TestTreeReusesRowsAfterLargeFolder(t *testing.T) {
	const children = 64 + 1
	files := map[string]string{"after.txt": "", "last.txt": ""}
	for i := range children {
		files[fmt.Sprintf("dir/%03d.txt", i)] = ""
	}
	s := newTestSession(t, folder(t, files), "")
	w := newWindow()
	w.take(t, s.Frame())
	for _, step := range []struct {
		action string
		sent   int
	}{
		{"expand", 1 + children},
		{"collapse", 1},
	} {
		send(s, `{"t":"node","key":"files","row":0,"clicks":1}`)
		w.take(t, s.Frame())
		var m schema.NodesMsg
		w.get(t, "nodes files", &m)
		sent := 0
		for _, p := range m.Parts {
			sent += len(p.Nodes)
		}
		if sent != step.sent {
			t.Errorf("%s sent %d nodes, want %d", step.action, sent, step.sent)
		}
		w.same(t, s, step.action)
	}
}

// What a frame takes from the one before is what it would have made: after each
// key, the window shows what one that begins now is shown.
func TestLinesTakenFromTheFrameBeforeAreRight(t *testing.T) {
	src := "package a\n\nfunc f() {\n" + strings.Repeat("\tif x {\n\t\tprintln(\"あ\", x)\n\t}\n\n", 40) + "}\n"
	dir := folder(t, map[string]string{"a.go": src})
	keys := strings.Fields("j j j j l l k 1 0 j x o a b enter c esc u k k O z esc d d g g / x enter n n esc 2 0 j J u")
	// Looking makes the next frame a whole one: look seldom too, for what goes wrong
	// only when many frames each take from the one before.
	for _, every := range []int{1, 7, len(keys)} {
		s := newTestSession(t, dir, dir+"/a.go")
		w := newWindow()
		w.take(t, s.Frame())
		for i, k := range keys {
			press(s, k)
			w.take(t, s.Frame())
			if (i+1)%every == 0 {
				w.same(t, s, fmt.Sprintf("looking every %d, after %s", every, strings.Join(keys[:i+1], " ")))
			}
		}
	}
}
