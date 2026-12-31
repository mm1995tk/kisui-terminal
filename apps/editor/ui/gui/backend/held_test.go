package backend

import (
	"fmt"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

func TestTreeReusesRowsAfterLargeFolder(t *testing.T) {
	const children = nearby + 1
	files := map[string]string{"after.txt": "", "last.txt": ""}
	for i := range children {
		files[fmt.Sprintf("dir/%03d.txt", i)] = ""
	}
	s := newTestSession(t, folder(t, files), "")
	w := newWindow()
	w.take(t, s.frame())
	for _, step := range []struct {
		action string
		sent   int
	}{
		{"expand", 1 + children},
		{"collapse", 1},
	} {
		send(s, `{"t":"node","key":"files","row":0,"clicks":1}`)
		w.take(t, s.frame())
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

func TestTreeIncludesChangedNodeID(t *testing.T) {
	var tr tree
	var node core.TreeNode
	node.ID = "a/file"
	tr.take("files", []core.TreeNode{node})
	node.ID = "b/file"
	m := tr.take("files", []core.TreeNode{node})
	if m == nil || len(m.Parts) != 1 || len(m.Parts[0].Nodes) != 1 || m.Parts[0].Nodes[0].ID != node.ID {
		t.Fatalf("changed ID was not sent: %+v", m)
	}
}
