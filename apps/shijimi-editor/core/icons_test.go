package core

import "testing"

func TestIconFor(t *testing.T) {
	cases := []struct {
		n    Node
		want fileIcon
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
		}, want: IcoGo},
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
		}, want: IcoGo},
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
		if got := IconFor(&c.n); got != c.want {
			t.Errorf("%s: got %+v want %+v", c.n.Name, got, c.want)
		}
	}
}

func TestThemeIconKindsExist(t *testing.T) {
	kinds := map[string]bool{iconFolder.kind: true, iconFolderOpen.kind: true, iconDefault.kind: true}
	for _, ic := range iconByName {
		kinds[ic.kind] = true
	}
	for _, ic := range iconByExt {
		kinds[ic.kind] = true
	}
	for _, th := range Themes {
		for k := range th.Icons {
			if !kinds[k] {
				t.Errorf("%s: unknown icon kind %q", th.Name, k)
			}
		}
	}
}

func TestIconForFollowsTheme(t *testing.T) {
	prev := CurTheme
	t.Cleanup(func() { ActivateTheme(prev) })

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
	ActivateTheme(&DarkPlus)
	if got := IconFor(&n); got != IcoGo {
		t.Fatalf("dark-plus: got %+v want %+v", got, IcoGo)
	}

	custom := DarkPlus
	custom.Icons = map[string]IconOverride{"go": {Color: "#123456", Glyph: ""}}
	ActivateTheme(&custom)
	got := IconFor(&n)
	if got.Color != "#123456" || got.Glyph != IcoGo.Glyph {
		t.Errorf("color override: got %+v", got)
	}

	custom.Icons = map[string]IconOverride{"go": {Glyph: "G", Color: ""}}
	ActivateTheme(&custom)
	got = IconFor(&n)
	if got.Glyph != "G" || got.Color != IcoGo.Color {
		t.Errorf("glyph override: got %+v", got)
	}
}
