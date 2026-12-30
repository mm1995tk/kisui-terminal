package explorer

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
)

func TestIconFor(t *testing.T) {
	cases := []struct {
		n    Node
		want Icon
	}{
		{n: Node{
			Name:     "main.go",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: icoGo},
		{n: Node{
			Name:     "flake.nix",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: icoNix},
		{n: Node{
			Name:     "README.md",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: icoMarkdown},
		{n: Node{
			Name:     "a.PNG",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: icoImage},
		{n: Node{
			Name:     "go.sum",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: icoGo},
		{n: Node{
			Name:     "unknown.xyz",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: iconDefault},
		{n: Node{
			Name:     "src",
			isDir:    true,
			Path:     "",
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: iconFolder},
		{n: Node{
			Name:     "src",
			isDir:    true,
			expanded: true,
			Path:     "",
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, want: iconFolderOpen},
	}
	for _, c := range cases {
		if got := IconFor(&c.n, nil); got != c.want {
			t.Errorf("%s: got %+v want %+v", c.n.Name, got, c.want)
		}
	}
}

// An override changes the parts it has, of its kind only.
func TestIconForWithOverrides(t *testing.T) {
	n := Node{
		Name:     "main.go",
		Path:     "",
		isDir:    false,
		expanded: false,
		loaded:   false,
		depth:    0,
		parent:   nil,
		children: nil,
	}
	got := IconFor(&n, map[string]theme.IconOverride{"go": {Color: "#123456", Glyph: ""}, "nix": {Color: "", Glyph: "N"}})
	if got.Color != "#123456" || got.Glyph != icoGo.Glyph {
		t.Errorf("color override: got %+v", got)
	}
	got = IconFor(&n, map[string]theme.IconOverride{"go": {Glyph: "G", Color: ""}})
	if got.Glyph != "G" || got.Color != icoGo.Color {
		t.Errorf("glyph override: got %+v", got)
	}
}

// The kinds of icon a theme changes exist.
func TestThemeIconKindsExist(t *testing.T) {
	kinds := IconKinds()
	for _, th := range theme.All {
		for k := range th.Icons {
			if !kinds[k] {
				t.Errorf("%s: unknown icon kind %q", th.Name, k)
			}
		}
	}
}
