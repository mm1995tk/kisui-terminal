package prhost

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
)

// The place of a thread as GitHub gives it.
func TestGhLines(t *testing.T) {
	n := func(i int) *int { return &i }
	for _, c := range []struct {
		side        string
		start, line *int
		want        prline.Range
	}{
		{side: "RIGHT", start: nil, line: n(7), want: prline.Line(prline.Head, 7)},
		{side: "LEFT", start: nil, line: n(7), want: prline.Line(prline.Base, 7)},
		{side: "LEFT", start: n(5), line: n(7), want: prline.Lines(prline.Base, 5, 7)},
		{side: "RIGHT", start: n(7), line: n(7), want: prline.Line(prline.Head, 7)},
		{side: "LEFT", start: nil, line: nil, want: prline.None(prline.Base)},
	} {
		if got := ghLines(c.side, c.start, c.line); got != c.want {
			t.Errorf("ghLines(%s) = %+v, want %+v", c.side, got, c.want)
		}
	}
}

// Where a line of the base is in a diff, as GitLab names lines.
func TestGlLineOfBase(t *testing.T) {
	// old: 1 a, 2 b, 3 c, 4 d, 5 e, 6 f, 7 g, 8 h, 9 i, 10 j, 11 k, 12 l
	// new: a, B1, B2 (for b), c, d, e, f, g, h, i (j removed), k, l, M
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n\\ No newline at end of file\n"
	for line, want := range map[int]glLine{
		1: {
			new:     1,
			old:     1,
			added:   false,
			removed: false,
		},
		2: {
			new:     2,
			old:     2,
			removed: true,
			added:   false,
		}, // the new side stands before B1 there
		3: {
			new:     4,
			old:     3,
			added:   false,
			removed: false,
		},
		5: {
			new:     6,
			old:     5,
			added:   false,
			removed: false,
		}, // between the hunks
		9: {
			new:     10,
			old:     9,
			added:   false,
			removed: false,
		},
		10: {
			new:     11,
			old:     10,
			removed: true,
			added:   false,
		},
		11: {
			new:     11,
			old:     11,
			added:   false,
			removed: false,
		},
		20: {
			new:     21,
			old:     20,
			added:   false,
			removed: false,
		}, // past the diff
	} {
		if got := glLineOf(text, prline.Base, line); got != want {
			t.Errorf("base line %d = %+v, want %+v", line, got, want)
		}
	}
	if got := glLineOf("", prline.Base, 4); got != (glLine{
		new:     4,
		old:     4,
		added:   false,
		removed: false,
	}) {
		t.Errorf("no diff: %+v", got)
	}
}

// The place GitLab is given for a thread on the base: a removed line by its
// old number alone, an unchanged line by both, as from the head.
func TestGitLabPositionOfBaseLines(t *testing.T) {
	h := gitlabHost{root: t.TempDir()}
	refs := glDiffRefs{BaseSha: "BASE", StartSha: "START", HeadSha: "HEAD"}
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n"
	diffs := map[string]glFileDiff{"a.go": {
		OldPath:   "a.go",
		NewPath:   "a.go",
		Diff:      text,
		Collapsed: false,
		TooLarge:  false,
	}}
	place := func(l prline.Range) string {
		thread := prdata.Thread{
			Path:     "a.go",
			Lines:    l,
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
			Comments: nil,
		}
		pos, err := h.position(refs, diffs, &thread)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("new=%v old=%v range=%v", pos["new_line"], pos["old_line"], pos["line_range"])
	}
	const sha = "1bf4fdcca6c69b16320601b75601e06a8a68d102" // the SHA-1 of "a.go"
	if got, want := place(prline.Line(prline.Base, 10)), "new=<nil> old=10 range=<nil>"; got != want {
		t.Errorf("a removed line: %s, want %s", got, want)
	}
	if got, want := place(prline.Line(prline.Base, 3)), "new=4 old=3 range=<nil>"; got != want {
		t.Errorf("an unchanged line: %s, want %s", got, want)
	}
	if got, same := place(prline.Line(prline.Base, 3)), place(prline.Line(prline.Head, 4)); got != same {
		t.Errorf("an unchanged line is another place from the base (%s) than from the head (%s)", got, same)
	}
	want := "new=<nil> old=10 range=map[end:map[line_code:" + sha + "_10_11 old_line:10 type:old] start:map[line_code:" + sha + "_9_10 new_line:10 old_line:9]]"
	if got := place(prline.Lines(prline.Base, 9, 10)); got != want {
		t.Errorf("lines 9-10 of the base:\n%s\nwant\n%s", got, want)
	}
	thread := prdata.Thread{
		Path:     "a.go",
		ID:       "",
		Lines:    prline.Range{},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	if _, err := h.position(refs, diffs, &thread); err == nil {
		t.Error("a thread on no line was given a place")
	}
}

// A comment on lines of the base goes to GitHub with side LEFT.
func TestGitHubSubmitBaseSide(t *testing.T) {
	info := prdata.Info{
		ID:          "PR",
		Number:      1,
		HeadRefOid:  "abc",
		URL:         "https://example/pr/1",
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	threads := []*prdata.Thread{
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Base, 9),
			Comments: []prdata.Comment{{Body: "line", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "a.go",
			Lines:    prline.Lines(prline.Base, 3, 5),
			Comments: []prdata.Comment{{Body: "range", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Head, 9),
			Comments: []prdata.Comment{{Body: "head", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
	}
	var sent []string
	stubGH(t, func(req map[string]any) string {
		s := req["query"].(string)
		switch {
		case strings.Contains(s, "reviews(states: PENDING"):
			return `{"data":{"node":{"reviews":{"nodes":[]}}}}`
		case strings.Contains(s, "addPullRequestReview("):
			return `{"data":{"addPullRequestReview":{"pullRequestReview":{"id":"R1"}}}}`
		case strings.Contains(s, "addPullRequestReviewThread"):
			v := req["variables"].(map[string]any)
			sent = append(sent, fmt.Sprintf("%s line=%v start=%v", s[strings.Index(s, "line: $line"):strings.Index(s, "})")], v["line"], v["start"]))
		}
		return `{"data":{}}`
	})
	if err := Submit("", pr, "COMMENT", "", threads); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"line: $line, side: LEFT line=9 start=<nil>",
		"line: $line, side: LEFT, startLine: $start, startSide: LEFT line=5 start=3",
		"line: $line, side: RIGHT line=9 start=<nil>",
	}
	if !slices.Equal(sent, want) {
		t.Errorf("sent:\n%s\nwant:\n%s", strings.Join(sent, "\n"), strings.Join(want, "\n"))
	}
}
