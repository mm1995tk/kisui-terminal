package gitdiff

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/diff"
)

// modified is changed files at paths.
func modified(paths ...string) []*diff.File {
	files := make([]*diff.File, len(paths))
	for i, p := range paths {
		files[i] = file(p, "modified")
	}
	return files
}

func TestChangeTreeJoinsSingleChildFolders(t *testing.T) {
	ordered, rows := ChangeTree(modified("internal/diff/inline.go", "README.md", "cmd/shj/main.go", "internal/config/config.go", "internal/ui/a.go", "internal/ui/b/c.go"))
	var got []string
	for _, r := range rows {
		s := strings.Repeat("  ", r.Depth) + r.Name
		if r.File < 0 {
			s += "/"
		} else if ordered[r.File].Path() == "" {
			t.Errorf("row %q has no file", r.Name)
		}
		got = append(got, s)
	}
	want := []string{
		"cmd/shj/", "  main.go",
		"internal/", "  config/", "    config.go", "  diff/", "    inline.go", "  ui/", "    b/", "      c.go", "    a.go",
		"README.md",
	}
	if !slices.Equal(got, want) {
		t.Errorf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// files are in the order of the rows, so j/k follows the tree
	var paths []string
	for _, f := range ordered {
		paths = append(paths, f.Path())
	}
	if want := "cmd/shj/main.go,internal/config/config.go,internal/diff/inline.go,internal/ui/b/c.go,internal/ui/a.go,README.md"; strings.Join(paths, ",") != want {
		t.Errorf("order = %v", paths)
	}
}

func TestWheelKeepsTheSelectionOnScreen(t *testing.T) {
	var paths []string
	for i := range 10 {
		paths = append(paths, fmt.Sprintf("d%d/f.go", i))
	}
	g := showing(modified(paths...)...) // folder, file, folder, file, ...
	g.scroll = 6
	g.KeepSelVisible(3)
	if r := g.SelRow(); r < 6 || r > 8 {
		t.Errorf("scrolled down: row %d", r)
	}
	g.SelectRow(g.RowOf(9))
	g.scroll = 0
	g.KeepSelVisible(3)
	if r := g.SelRow(); r > 2 {
		t.Errorf("scrolled up: row %d", r)
	}
}

func TestFolderCollapse(t *testing.T) {
	g := showing(modified("a/x.go", "a/y.go", "b/z.go")...) // a, x, y, b, z
	g.SelectRow(g.RowOf(1))                                 // a/y.go
	g.SetFolder(g.FolderRow("a"), false)
	if g.selDir != "a" || len(g.Vis()) != 3 {
		t.Fatalf("selDir = %q, vis = %v", g.selDir, g.Vis())
	}
	g.Move(1) // skips the files of the closed folder
	if g.selDir != "b" {
		t.Errorf("j from a: selDir = %q, sel = %d", g.selDir, g.sel)
	}
	g.Move(1)
	if g.selDir != "" || g.File().Path() != "b/z.go" {
		t.Errorf("j from b: selDir = %q", g.selDir)
	}
	g.SetFolder(g.FolderRow("a"), true)
	if len(g.Vis()) != 5 || g.selDir != "" {
		t.Errorf("open: vis = %v, selDir = %q", g.Vis(), g.selDir)
	}
}

func TestReloadKeepsTheFolders(t *testing.T) {
	g := showing(modified("a/x.go", "b/y.go", "c/z.go")...)
	reload := func(paths ...string) {
		g.Reload()
		g.Apply(loaded(g, nil, modified(paths...)...), "/top")
	}
	g.SelectRow(g.RowOf(1)) // b/y.go
	g.SetFolder(g.FolderRow("c"), false)
	g.SelectRow(g.FolderRow("c"))
	reload("a/x.go", "b/y.go", "c/z.go")
	if g.selDir != "c" || !g.closed["c"] {
		t.Errorf("after reload: selDir = %q, closed = %v", g.selDir, g.closed)
	}
	// the selected file goes away and the next one is in the closed folder
	g.SelectRow(g.RowOf(1))
	reload("a/x.go", "c/z.go")
	if vis := g.Vis(); vis[VisPos(vis, g.SelRow())] != g.SelRow() {
		t.Errorf("selection hidden: row %d, vis %v", g.SelRow(), vis)
	}
}
