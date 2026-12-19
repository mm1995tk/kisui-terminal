package core

import (
	"sort"
	"testing"
)

func TestNodeLessDirsFirstDotFirst(t *testing.T) {
	ns := []*Node{
		{
			Name:     ".gitignore",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, {
			Name:     ".github",
			isDir:    true,
			Path:     "",
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, {
			Name:     "README.md",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		},
		{
			Name:     "src",
			isDir:    true,
			Path:     "",
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, {
			Name:     "go.mod",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		}, {
			Name:     ".env",
			Path:     "",
			isDir:    false,
			expanded: false,
			loaded:   false,
			depth:    0,
			parent:   nil,
			children: nil,
		},
	}
	sort.SliceStable(ns, func(i, j int) bool { return nodeLess(ns[i], ns[j]) })
	want := []string{".github", "src", ".env", ".gitignore", "go.mod", "README.md"}
	for i, n := range ns {
		if n.Name != want[i] {
			t.Fatalf("pos %d: got %s want %s", i, n.Name, want[i])
		}
	}
}
