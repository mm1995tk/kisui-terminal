package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFocusSource(t *testing.T) {
	terms := map[string]bool{"t1": true, "t2": true, "t3": true}
	isTerm := func(id string) bool { return terms[id] }
	for _, tc := range []struct {
		name, focus, want string
		terms             []string
	}{
		{"the focused terminal", "t2", "t2", []string{"t1", "t2"}},
		{"nothing told: the first terminal", "", "t1", []string{"t1", "t2"}},
		{"the focused pane is gone", "t9", "t3", []string{"t3"}},
		{"no terminal", "", "", nil},
	} {
		if got := focusSource(tc.focus, tc.terms, isTerm); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// 保存する形（版 2）と、版 1 の読み方。
func TestLoadStateVersions(t *testing.T) {
	dir := t.TempDir()
	load := func(data string) ([]savedWS, error) {
		p := filepath.Join(dir, "workspaces.json")
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return LoadState(p)
	}
	if l, err := load(`{"version":1,"workspaces":[{"id":"w1","folder":"/a"}]}`); err != nil || len(l) != 1 || l[0].Folder != "/a" {
		t.Errorf("version 1: %+v %v", l, err)
	}
	v2 := `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1","cwd":"/a"},{"id":"t4","cwd":"/b"}],` +
		`"layout":{"dir":"right","ratio":0.3,"a":{"pane":"t1"},"b":{"pane":"t4"}},"focus":"t4"}]}`
	l, err := load(v2)
	if err != nil || len(l) != 1 || len(l[0].Panes) != 2 || l[0].Panes[1].Cwd != "/b" || l[0].Focus != "t4" || l[0].Layout == nil {
		t.Fatalf("version 2: %+v %v", l, err)
	}
	for name, bad := range map[string]string{
		"version 3":        `{"version":3,"workspaces":[]}`,
		"relative cwd":     `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1","cwd":"a"}]}]}`,
		"pane without id":  `{"version":2,"workspaces":[{"id":"w1","panes":[{"cwd":"/a"}]}]}`,
		"same pane twice":  `{"version":2,"workspaces":[{"id":"w1","panes":[{"id":"t1"},{"id":"t1"}]}]}`,
		"unknown property": `{"version":2,"workspaces":[{"id":"w1","nope":1}]}`,
	} {
		if _, err := load(bad); err == nil {
			t.Errorf("%s: read without an error", name)
		}
	}
}
