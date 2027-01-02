package prhost_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost/glabfake"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
)

// The place of a thread as GitHub gives it.
func TestGitHubThreadLines(t *testing.T) {
	type threadCase struct {
		place string
		want  prline.Range
	}
	cases := []threadCase{
		{place: `"diffSide":"RIGHT","startLine":null,"line":7`, want: prline.Line(prline.Head, 7)},
		{place: `"diffSide":"LEFT","startLine":null,"line":7`, want: prline.Line(prline.Base, 7)},
		{place: `"diffSide":"LEFT","startLine":5,"line":7`, want: prline.Lines(prline.Base, 5, 7)},
		{place: `"diffSide":"RIGHT","startLine":7,"line":7`, want: prline.Line(prline.Head, 7)},
		{place: `"diffSide":"LEFT","startLine":null,"line":null`, want: prline.None(prline.Base)},
	}
	var nodes []string
	for _, c := range cases {
		nodes = append(nodes, `{"id":"T","path":"a",`+c.place+`,"subjectType":"LINE","comments":{"nodes":[{"body":"x"}]}}`)
	}
	stubGH(t, func(req map[string]any) string {
		if strings.Contains(req["query"].(string), "reviewThreads") {
			return `{"data":{"node":{"reviewThreads":{"nodes":[` + strings.Join(nodes, ",") + `]}}}}`
		}
		return `{"data":{}}`
	})
	info := prdata.Info{
		ID:          "PR",
		Number:      0,
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	d, err := prhost.LoadReview(t.TempDir(), &info)
	if err != nil || len(d.Threads) != len(cases) {
		t.Fatalf("%d threads, %v", len(d.Threads), err)
	}
	for i, c := range cases {
		if got := d.Threads[i].Lines; got != c.want {
			t.Errorf("%s: %+v, want %+v", c.place, got, c.want)
		}
	}
}

// The place GitLab is given for a thread on the base: a removed line by its
// old number alone, an unchanged line by both, as from the head.
func TestGitLabPositionOfBaseLines(t *testing.T) {
	root := glRepo(t)
	diff, _ := json.Marshal("@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n")
	r := glabfake.New()
	r.Diffs = `[{"old_path":"a.go","new_path":"a.go","diff":` + string(diff) + `}]`
	place := func(l prline.Range) string {
		t.Helper()
		at, err := placeOn(t, root, r, "a.go", l)
		if err != nil {
			t.Fatal(err)
		}
		return at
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
	if at, err := placeOn(t, root, r, "a.go", prline.Range{}); err == nil || at != "" {
		t.Errorf("a thread on no line was given the place %s", at)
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
	if err := prhost.Submit("", pr, "COMMENT", "", threads); err != nil {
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
