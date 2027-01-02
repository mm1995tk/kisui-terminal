package session_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/session"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func deskAt(root string) *desk.State {
	d := desk.New(desk.Place{Root: root, Top: "", Single: false}, nil)
	return &d
}

func openIn(d *desk.State) func(path string) bool {
	return func(path string) bool {
		_, ok := d.Open(path)
		d.Settle()
		return ok
	}
}

func names(ts []*desk.Tab) []string {
	var out []string
	for _, t := range ts {
		out = append(out, filepath.Base(t.Path()))
	}
	return out
}

// The files, the cursor and the last files go over, but for a file that is gone.
func TestFilesGoOver(t *testing.T) {
	root := t.TempDir()
	d := deskAt(root)
	for _, n := range []string{"a.txt", "gone.txt", "b.txt"} {
		p := filepath.Join(root, n)
		if err := os.WriteFile(p, []byte("one\ntwo\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		openIn(d)(p)
	}
	d.CurText().Buf.Cur = buffer.Pos{Row: 1, Col: 2}
	r := regions.Start(regions.FocusEditor)
	left, err := session.Of(d, explorer.New(root), &r).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	s, ok := session.Decode(left)
	if !ok {
		t.Fatalf("not read again: %s", left)
	}
	next := deskAt(root)
	s.OpenFiles(next, openIn(next))
	if got := names(next.All()); !slices.Equal(got, []string{"a.txt", "b.txt"}) {
		t.Errorf("open: %v", got)
	}
	if cur := next.CurText(); cur == nil || filepath.Base(cur.Path()) != "b.txt" || cur.Buf.Cur != (buffer.Pos{Row: 1, Col: 2}) {
		t.Errorf("shown: %+v", cur)
	}
	if got := s.Focused(next); got != regions.FocusEditor {
		t.Errorf("focus %d, want the text", got)
	}
}

// The focus goes to the file tree when what had it is not there.
func TestFocused(t *testing.T) {
	for _, focus := range []string{"files", "changes", "text", "of another version"} {
		s, _ := session.Decode([]byte(`{"focus":"` + focus + `"}`))
		if got := s.Focused(deskAt(t.TempDir())); got != regions.FocusExplorer {
			t.Errorf("%s: focus %d, want the file tree", focus, got)
		}
	}
}

// The names in the JSON stay: an editor of another version reads them.
func TestEncodedNames(t *testing.T) {
	root := t.TempDir()
	r := regions.Start(regions.FocusEditor)
	left, err := session.Of(deskAt(root), explorer.New(root), &r).Encode()
	want := `{"tabs":[],"recent":[],"beside":-1,"split":false,"side":0,"focus":"text","sideBar":` + map[bool]string{true: "true", false: "false"}[r.Layout().SideShown] + `,"folders":null,"selected":""}`
	if err != nil || string(left) != want {
		t.Errorf("%s, %v\nwant %s", left, err, want)
	}
	if _, ok := session.Decode([]byte("{")); ok {
		t.Error("half of a session is read")
	}
}
