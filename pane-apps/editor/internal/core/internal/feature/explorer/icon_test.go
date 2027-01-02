package explorer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
)

// node is the entry of the tree for a new file, or for a new folder when name ends in "/".
func node(t *testing.T, name string) *explorer.Node {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, name)
	var err error
	if strings.HasSuffix(name, "/") {
		err = os.Mkdir(path, 0o755)
	} else {
		err = os.WriteFile(path, nil, 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
	return explorer.New(root).Flat()[0]
}

// kind is the kind of the icon of n: the one a theme changes it by.
func kind(n *explorer.Node) string {
	named := map[string]theme.IconOverride{}
	for k := range explorer.IconKinds() {
		named[k] = theme.IconOverride{Glyph: k, Color: ""}
	}
	return explorer.IconFor(n, named).Glyph
}

func TestIconFor(t *testing.T) {
	for name, want := range map[string]string{
		"main.go": "go", "flake.nix": "nix", "README.md": "markdown", "a.PNG": "image",
		"go.sum": "go", "unknown.xyz": "default", "src/": "folder",
	} {
		n := node(t, name)
		if got := kind(n); got != want {
			t.Errorf("%s: got %s want %s", name, got, want)
		}
		if ic := explorer.IconFor(n, nil); ic.Glyph == "" || ic.Color == "" {
			t.Errorf("%s: no glyph or color: %+v", name, ic)
		}
	}
	tree, _ := treeWith(t)
	tree.Toggle(tree.Selected())
	if got := kind(tree.Selected()); got != "folder-open" {
		t.Errorf("an open folder: got %s", got)
	}
}

// An override changes the parts it has, of its kind only.
func TestIconForWithOverrides(t *testing.T) {
	n := node(t, "main.go")
	plain := explorer.IconFor(n, nil)
	got := explorer.IconFor(n, map[string]theme.IconOverride{"go": {Color: "#123456", Glyph: ""}, "nix": {Color: "", Glyph: "N"}})
	if got.Color != "#123456" || got.Glyph != plain.Glyph {
		t.Errorf("color override: got %+v", got)
	}
	got = explorer.IconFor(n, map[string]theme.IconOverride{"go": {Glyph: "G", Color: ""}})
	if got.Glyph != "G" || got.Color != plain.Color {
		t.Errorf("glyph override: got %+v", got)
	}
}

// The kinds of icon a theme changes exist.
func TestThemeIconKindsExist(t *testing.T) {
	kinds := explorer.IconKinds()
	for _, th := range theme.All {
		for k := range th.Icons {
			if !kinds[k] {
				t.Errorf("%s: unknown icon kind %q", th.Name, k)
			}
		}
	}
}
