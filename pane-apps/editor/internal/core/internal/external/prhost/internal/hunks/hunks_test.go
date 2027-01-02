package hunks_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost/internal/hunks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
)

// Lines are followed through a diff without context: the hunks above move
// them, a hunk that touches them (or adds between them) loses them.
func TestFollow(t *testing.T) {
	head := "diff --git a/a.txt b/a.txt\nindex 1..2 100644\n--- a/a.txt\n+++ b/a.txt\n"
	for _, c := range []struct {
		name, diff  string
		line, extra int
		want        int
		found       hunks.Found
	}{
		{name: "added at the top", diff: head + "@@ -0,0 +1,2 @@\n+x\n+y\n", line: 1, extra: 0, want: 3, found: hunks.Same},
		{name: "added just above", diff: head + "@@ -2,0 +3 @@\n+x\n", line: 3, extra: 0, want: 4, found: hunks.Same},
		{name: "added just below", diff: head + "@@ -3,0 +4 @@\n+x\n", line: 3, extra: 0, want: 3, found: hunks.Same},
		{name: "removed above", diff: head + "@@ -1,2 +0,0 @@\n-x\n-y\n", line: 3, extra: 0, want: 1, found: hunks.Same},
		{name: "changed above and below", diff: head + "@@ -1 +1,3 @@\n-x\n+a\n+b\n+c\n@@ -9 +11 @@\n-y\n+z\n", line: 5, extra: 1, want: 7, found: hunks.Same},
		{name: "the line changed", diff: head + "@@ -3 +3 @@\n-x\n+y\n", line: 3, extra: 0, want: 0, found: hunks.Gone},
		{name: "the line removed", diff: head + "@@ -2,3 +1,0 @@\n-x\n-y\n-z\n", line: 4, extra: 0, want: 0, found: hunks.Gone},
		{name: "the last line of a range changed", diff: head + "@@ -4 +4 @@\n-x\n+y\n", line: 3, extra: 1, want: 0, found: hunks.Gone},
		{name: "added inside a range", diff: head + "@@ -3,0 +4 @@\n+x\n", line: 3, extra: 1, want: 0, found: hunks.Gone},
		{name: "the file removed", diff: "diff --git a/a.txt b/a.txt\ndeleted file mode 100644\n--- a/a.txt\n+++ /dev/null\n@@ -1 +0,0 @@\n-x\n", line: 1, extra: 0, want: 0, found: hunks.Gone},
		{name: "the file new", diff: "diff --git a/a.txt b/a.txt\nnew file mode 100644\n--- /dev/null\n+++ b/a.txt\n@@ -0,0 +1 @@\n+x\n", line: 1, extra: 0, want: 0, found: hunks.Unknown},
		{name: "a header that cannot be read", diff: head + "@@ -x +y @@\n", line: 1, extra: 0, want: 0, found: hunks.Unknown},
		{name: "not compared as text", diff: "diff --git a/a.txt b/a.txt\nindex 1..2 100644\nBinary files a/a.txt and b/a.txt differ\n", line: 3, extra: 0, want: 0, found: hunks.Unknown},
	} {
		if got, found := hunks.Follow(c.diff, c.line, c.extra); got != c.want || found != c.found {
			t.Errorf("%s: %d, %v, want %d, %v", c.name, got, found, c.want, c.found)
		}
	}
}

// Where a line of the new side is in a diff, as GitLab names lines.
func TestLineOfTheHead(t *testing.T) {
	// old: 1 a, 2 b, 3 c, 4 d, 5 e, 6 f, 7 g, 8 h, 9 i, 10 j, 11 k, 12 l
	// new: a, B1, B2 (for b), c, d, e, f, g, h, i (j removed), k, l, M
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n\\ No newline at end of file\n"
	for line, want := range map[int]hunks.Line{
		1: {
			New:     1,
			Old:     1,
			Added:   false,
			Removed: false,
		},
		2: {
			New:     2,
			Old:     3,
			Added:   true,
			Removed: false,
		}, // the old side stands after b there
		3: {
			New:     3,
			Old:     3,
			Added:   true,
			Removed: false,
		},
		4: {
			New:     4,
			Old:     3,
			Added:   false,
			Removed: false,
		},
		5: {
			New:     5,
			Old:     4,
			Added:   false,
			Removed: false,
		},
		6: {
			New:     6,
			Old:     5,
			Added:   false,
			Removed: false,
		}, // between the hunks
		7: {
			New:     7,
			Old:     6,
			Added:   false,
			Removed: false,
		},
		8: {
			New:     8,
			Old:     7,
			Added:   false,
			Removed: false,
		},
		10: {
			New:     10,
			Old:     9,
			Added:   false,
			Removed: false,
		},
		11: {
			New:     11,
			Old:     11,
			Added:   false,
			Removed: false,
		},
		12: {
			New:     12,
			Old:     12,
			Added:   false,
			Removed: false,
		},
		13: {
			New:     13,
			Old:     13,
			Added:   true,
			Removed: false,
		},
		20: {
			New:     20,
			Old:     19,
			Added:   false,
			Removed: false,
		}, // past the diff
	} {
		if got := hunks.LineOf(text, prline.Head, line); got != want {
			t.Errorf("line %d = %+v, want %+v", line, got, want)
		}
	}
	// a new file: GitLab counts its old side from 0
	if got := hunks.LineOf("@@ -0,0 +1,2 @@\n+x\n+y\n", prline.Head, 2); got != (hunks.Line{
		New:     2,
		Old:     0,
		Added:   true,
		Removed: false,
	}) {
		t.Errorf("new file: %+v", got)
	}
	// no diff (a file only renamed): every line is unchanged
	if got := hunks.LineOf("", prline.Head, 4); got != (hunks.Line{
		New:     4,
		Old:     4,
		Added:   false,
		Removed: false,
	}) {
		t.Errorf("no diff: %+v", got)
	}
	// the output of git: the headers of the file are not lines
	git := "diff --git a/a.go b/a.go\nindex 1..2 100644\n--- a/a.go\n+++ b/a.go\n@@ -3,3 +3,4 @@ func x() {\n c\n+N\n d\n e\n"
	if got := hunks.LineOf(git, prline.Head, 4); got != (hunks.Line{
		New:     4,
		Old:     4,
		Added:   true,
		Removed: false,
	}) {
		t.Errorf("git diff, added: %+v", got)
	}
	if got := hunks.LineOf(git, prline.Head, 5); got != (hunks.Line{
		New:     5,
		Old:     4,
		Added:   false,
		Removed: false,
	}) {
		t.Errorf("git diff, unchanged: %+v", got)
	}
	if got := hunks.LineOf(git, prline.Head, 2); got != (hunks.Line{
		New:     2,
		Old:     2,
		Added:   false,
		Removed: false,
	}) {
		t.Errorf("git diff, before the hunk: %+v", got)
	}
}

// Where a line of the base is in a diff, as GitLab names lines.
func TestLineOfTheBase(t *testing.T) {
	// old: 1 a, 2 b, 3 c, 4 d, 5 e, 6 f, 7 g, 8 h, 9 i, 10 j, 11 k, 12 l
	// new: a, B1, B2 (for b), c, d, e, f, g, h, i (j removed), k, l, M
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n\\ No newline at end of file\n"
	for line, want := range map[int]hunks.Line{
		1: {
			New:     1,
			Old:     1,
			Added:   false,
			Removed: false,
		},
		2: {
			New:     2,
			Old:     2,
			Removed: true,
			Added:   false,
		}, // the new side stands before B1 there
		3: {
			New:     4,
			Old:     3,
			Added:   false,
			Removed: false,
		},
		5: {
			New:     6,
			Old:     5,
			Added:   false,
			Removed: false,
		}, // between the hunks
		9: {
			New:     10,
			Old:     9,
			Added:   false,
			Removed: false,
		},
		10: {
			New:     11,
			Old:     10,
			Removed: true,
			Added:   false,
		},
		11: {
			New:     11,
			Old:     11,
			Added:   false,
			Removed: false,
		},
		20: {
			New:     21,
			Old:     20,
			Added:   false,
			Removed: false,
		}, // past the diff
	} {
		if got := hunks.LineOf(text, prline.Base, line); got != want {
			t.Errorf("base line %d = %+v, want %+v", line, got, want)
		}
	}
	if got := hunks.LineOf("", prline.Base, 4); got != (hunks.Line{
		New:     4,
		Old:     4,
		Added:   false,
		Removed: false,
	}) {
		t.Errorf("no diff: %+v", got)
	}
}
