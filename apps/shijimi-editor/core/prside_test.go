package core

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/prline"
)

// The base and the head commit of a pull request number their lines apart.
// These tests are about a line number never being used for the other side:
// which lines a row of the diff shows, where a thread of the base is, and
// what is sent to each host for a comment on a line of the base.

// prSidesApp is prApp with two lines added after line 4 of a.txt, so that the
// lines after them have another number on each side: base line 10 (linej) is
// changed, and is head line 12.
func prSidesApp(t *testing.T, split bool) (*Core, *Tab, *DiffView) {
	t.Helper()
	a, _ := prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return slices.Insert(lines, 4, "new1", "new2")
	})
	a.Gd.Split = split
	tb := a.CurText()
	return a, tb, a.DiffFor(tb)
}

func TestRowLines(t *testing.T) {
	head, base := func(n int) prline.Range { return prline.Line(prline.Head, n) }, func(n int) prline.Range { return prline.Line(prline.Base, n) }
	_, _, dv := prSidesApp(t, true)
	// side by side: each pane shows the lines of its own side
	for _, c := range []struct {
		row   int
		left  bool
		lines []prline.Range
	}{
		{dv.NewIdx[8], false, []prline.Range{head(9)}}, // lineg: head line 9, base line 7
		{dv.NewIdx[8], true, []prline.Range{base(7)}},
		{dv.OldIdx[9], true, []prline.Range{base(10)}}, // linej, changed
		{dv.OldIdx[9], false, []prline.Range{head(12)}},
		{dv.NewIdx[4], false, []prline.Range{head(5)}}, // new1: the base has no line there
		{dv.NewIdx[4], true, nil},
		{-1, false, nil},
		{len(dv.Rows), true, nil},
	} {
		if got := dv.RowLines(c.row, c.left); !slices.Equal(got, c.lines) {
			t.Errorf("side by side, row %d, left=%v: %v, want %v", c.row, c.left, got, c.lines)
		}
	}
	// one pane: a deleted line is of the base, an added one of the head,
	// and an unchanged line is a line of both
	_, _, dv = prSidesApp(t, false)
	for _, c := range []struct {
		row   int
		left  bool
		lines []prline.Range
	}{
		{dv.OldIdx[9], false, []prline.Range{base(10)}},
		{dv.NewIdx[11], false, []prline.Range{head(12)}},
		{dv.NewIdx[8], false, []prline.Range{head(9), base(7)}},
		{dv.NewIdx[8], true, nil}, // there is no pane of the base
	} {
		if got := dv.RowLines(c.row, c.left); !slices.Equal(got, c.lines) {
			t.Errorf("unified, row %d, left=%v: %v, want %v", c.row, c.left, got, c.lines)
		}
	}
	if dv.OldIdx[9] == dv.NewIdx[11] {
		t.Error("the deleted and the added line share a row in a unified diff")
	}
}

// A hunk holds lines of both sides, each counted in its own numbers.
func TestInHunkOfTheBase(t *testing.T) {
	_, _, dv := prSidesApp(t, true)
	// base: lines 2-7 around the added lines (after line 4), 7-13 around line 10
	for line, want := range map[int]bool{1: false, 2: true, 4: true, 7: true, 10: true, 13: true, 14: false, 20: false} {
		if got := dv.InHunk(prline.Line(prline.Base, line)); got != want {
			t.Errorf("base line %d in a hunk = %v, want %v", line, got, want)
		}
	}
	// head: lines 2-9 around lines 5-6, 9-15 around line 12
	for line, want := range map[int]bool{1: false, 2: true, 9: true, 15: true, 16: false} {
		if got := dv.InHunk(prline.Line(prline.Head, line)); got != want {
			t.Errorf("head line %d in a hunk = %v, want %v", line, got, want)
		}
	}
	if dv.InHunk(prline.Lines(prline.Base, 13, 14)) || !dv.InHunk(prline.Lines(prline.Base, 9, 11)) || dv.InHunk(prline.None(prline.Base)) {
		t.Error("a run of lines is in a hunk when its two ends are")
	}
}

// A card hangs where the mark of its thread is: a thread of the base in the
// pane of the base, on its line there, not on the line of the file that has
// the same number.
func TestCardOverlayOfBaseThread(t *testing.T) {
	a, tb, _ := prSidesApp(t, true)
	del := &PrThread{ID: "L10", Path: "a.txt", Lines: prline.Line(prline.Base, 10), Comments: []PrComment{{Body: "x"}}}
	same := &PrThread{ID: "L7", Path: "a.txt", Lines: prline.Lines(prline.Base, 6, 7), Comments: []PrComment{{Body: "x"}}}
	at := func(th *PrThread) string {
		ov := a.CardOverlay(&PrCard{Thread: th, Path: "a.txt"}, 40, 4)
		if ov.At == nil {
			return ov.Pane + " -"
		}
		return fmt.Sprintf("%s %d", ov.Pane, ov.At.Line)
	}
	file, base := tb.Path(), a.BuildDiffPanes(tb, a.DiffFor(tb), DiffGeom{H: 10, LeftW: 40, RightW: 40}, PaneOpts{})[0].ID
	if base == file {
		t.Fatalf("the pane of the base has the ID of the file's: %q", base)
	}
	if got, want := at(del), base+" 9"; got != want {
		t.Errorf("side by side, deleted line: %q, want %q", got, want)
	}
	if got, want := at(same), base+" 6"; got != want {
		t.Errorf("side by side, unchanged line: %q, want %q", got, want)
	}
	// one pane: on the line of the file that shows the same line; a deleted
	// line is no line of the file
	a.Gd.Split = false
	a.DiffFor(tb)
	if got, want := at(same), file+" 8"; got != want {
		t.Errorf("unified, unchanged line: %q, want %q", got, want)
	}
	if got, want := at(del), file+" -"; got != want {
		t.Errorf("unified, deleted line: %q, want %q", got, want)
	}
}

// A suggestion starts from the lines of the head commit a thread is on: a
// thread on line 10 of the base does not take line 10 of the file.
func TestSuggestFromOnlyTheHead(t *testing.T) {
	a, _, _ := prSidesApp(t, true)
	if got := a.suggestFrom("a.txt", &PrThread{Path: "a.txt", Lines: prline.Lines(prline.Head, 9, 10)}); !slices.Equal(got, []string{"lineg", "lineh"}) {
		t.Errorf("head lines 9-10: %q", got)
	}
	if got := a.suggestFrom("a.txt", &PrThread{Path: "a.txt", Lines: prline.Lines(prline.Base, 9, 10)}); got != nil {
		t.Errorf("base lines 9-10 gave the lines %q of the file", got)
	}
	if suggestion(&PrThread{Lines: prline.Line(prline.Base, 1), Comments: []PrComment{{Body: "```suggestion\nx\n```"}}}) != nil {
		t.Error("a suggestion on a line of the base can be applied")
	}
}

// The place of a thread as GitHub gives it.
func TestGhLines(t *testing.T) {
	n := func(i int) *int { return &i }
	for _, c := range []struct {
		side        string
		start, line *int
		want        prline.Range
	}{
		{"RIGHT", nil, n(7), prline.Line(prline.Head, 7)},
		{"LEFT", nil, n(7), prline.Line(prline.Base, 7)},
		{"LEFT", n(5), n(7), prline.Lines(prline.Base, 5, 7)},
		{"RIGHT", n(7), n(7), prline.Line(prline.Head, 7)},
		{"LEFT", nil, nil, prline.None(prline.Base)},
	} {
		if got := ghLines(c.side, c.start, c.line); got != c.want {
			t.Errorf("ghLines(%s) = %+v, want %+v", c.side, got, c.want)
		}
	}
}

// A comment on lines of the base goes to GitHub with side LEFT.
func TestGitHubSubmitBaseSide(t *testing.T) {
	pr := &PrInfo{ID: "PR", Number: 1, HeadRefOid: "abc", URL: "https://example/pr/1"}
	threads := []*PrThread{
		{Path: "a.go", Lines: prline.Line(prline.Base, 9), Comments: []PrComment{{Body: "line"}}},
		{Path: "a.go", Lines: prline.Lines(prline.Base, 3, 5), Comments: []PrComment{{Body: "range"}}},
		{Path: "a.go", Lines: prline.Line(prline.Head, 9), Comments: []PrComment{{Body: "head"}}},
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
	if err := submitReview("", pr, "COMMENT", "", threads); err != nil {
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

// Where a line of the base is in a diff, as GitLab names lines.
func TestGlLineOfBase(t *testing.T) {
	// old: 1 a, 2 b, 3 c, 4 d, 5 e, 6 f, 7 g, 8 h, 9 i, 10 j, 11 k, 12 l
	// new: a, B1, B2 (for b), c, d, e, f, g, h, i (j removed), k, l, M
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n\\ No newline at end of file\n"
	for line, want := range map[int]glLine{
		1:  {new: 1, old: 1},
		2:  {new: 2, old: 2, removed: true}, // the new side stands before B1 there
		3:  {new: 4, old: 3},
		5:  {new: 6, old: 5}, // between the hunks
		9:  {new: 10, old: 9},
		10: {new: 11, old: 10, removed: true},
		11: {new: 11, old: 11},
		20: {new: 21, old: 20}, // past the diff
	} {
		if got := glLineOf(text, prline.Base, line); got != want {
			t.Errorf("base line %d = %+v, want %+v", line, got, want)
		}
	}
	if got := glLineOf("", prline.Base, 4); got != (glLine{new: 4, old: 4}) {
		t.Errorf("no diff: %+v", got)
	}
}

// The place GitLab is given for a thread on the base: a removed line by its
// old number alone, an unchanged line by both, as from the head.
func TestGitLabPositionOfBaseLines(t *testing.T) {
	h := gitlabHost{root: t.TempDir()}
	refs := glDiffRefs{BaseSha: "BASE", StartSha: "START", HeadSha: "HEAD"}
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n"
	diffs := map[string]glFileDiff{"a.go": {OldPath: "a.go", NewPath: "a.go", Diff: text}}
	place := func(l prline.Range) string {
		pos, err := h.position(refs, diffs, &PrThread{Path: "a.go", Lines: l})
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
	if _, err := h.position(refs, diffs, &PrThread{Path: "a.go"}); err == nil {
		t.Error("a thread on no line was given a place")
	}
}

// With HEAD on the right (":gitdiff pr-head") and changes in the working
// tree that are not committed, a suggestion starts from the lines shown, HEAD's,
// not from the lines of the file with the same numbers.
func TestSuggestFromTheShownHead(t *testing.T) {
	a, file := prApp(t)
	b := a.CurText().Buf
	b.InsertAt(buffer.Pos{}, "local1\nlocal2\n")
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	a.Gd.Right = RightHead
	loadSides(a)
	shown := a.CurText()
	if !shown.ReadOnlyShown() || a.curTab().Path() != file {
		t.Fatal("the HEAD view is not shown")
	}
	shown.Buf.Cur = buffer.Pos{Row: 9}
	a.ReviewKey("c")
	if a.Composer == nil {
		t.Fatalf("no comment editor: %q", tt(a.Msg))
	}
	if got := a.Composer.orig; !slices.Equal(got, []string{"changed"}) {
		t.Errorf("a new comment on line 10 of HEAD starts from %q", got)
	}
	// editing a comment of a card goes the same way
	if got := a.suggestFrom("a.txt", &PrThread{Path: "a.txt", Lines: prline.Lines(prline.Head, 10, 11)}); !slices.Equal(got, []string{"changed", "linek"}) {
		t.Errorf("a thread on lines 10-11 of HEAD starts from %q", got)
	}
}
