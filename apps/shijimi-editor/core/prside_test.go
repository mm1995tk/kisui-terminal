package core

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/review"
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
		{row: dv.NewIdx[8], left: false, lines: []prline.Range{head(9)}}, // lineg: head line 9, base line 7
		{row: dv.NewIdx[8], left: true, lines: []prline.Range{base(7)}},
		{row: dv.OldIdx[9], left: true, lines: []prline.Range{base(10)}}, // linej, changed
		{row: dv.OldIdx[9], left: false, lines: []prline.Range{head(12)}},
		{row: dv.NewIdx[4], left: false, lines: []prline.Range{head(5)}}, // new1: the base has no line there
		{row: dv.NewIdx[4], left: true, lines: nil},
		{row: -1, left: false, lines: nil},
		{row: len(dv.Rows), left: true, lines: nil},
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
		{row: dv.OldIdx[9], left: false, lines: []prline.Range{base(10)}},
		{row: dv.NewIdx[11], left: false, lines: []prline.Range{head(12)}},
		{row: dv.NewIdx[8], left: false, lines: []prline.Range{head(9), base(7)}},
		{row: dv.NewIdx[8], left: true, lines: nil}, // there is no pane of the base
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
	thread := prdata.Thread{
		ID:       "L10",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Base, 10),
		Comments: []prdata.Comment{{Body: "x", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	del := &thread
	thread2 := prdata.Thread{
		ID:       "L7",
		Path:     "a.txt",
		Lines:    prline.Lines(prline.Base, 6, 7),
		Comments: []prdata.Comment{{Body: "x", Author: "", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	same := &thread2
	at := func(th *prdata.Thread) string {
		prCard := PrCard{
			Thread:    th,
			Path:      "a.txt",
			ByPointer: false,
			At:        nil,
		}
		ov := a.CardOverlay(&prCard, 40, 4)
		if ov.At == nil {
			return ov.Pane + " -"
		}
		return fmt.Sprintf("%s %d", ov.Pane, ov.At.Row)
	}
	file, base := tb.Path(), a.BuildDiffPanes(tb, a.DiffFor(tb), DiffGeom{
		H:      10,
		LeftW:  40,
		RightW: 40,
		Top:    0,
		RightX: 0,
		BarX:   0,
	}, PaneOpts{
		cursorAt:     buffer.Pos{Row: 0, Col: 0},
		extras:       nil,
		IndentGuides: false,
		title:        nil,
		diags:        nil,
		point:        nil,
		marks:        nil,
		bubble:       hang.Bubble{After: 0, Rows: 0},
	})[0].ID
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
	thread := prdata.Thread{
		Path:     "a.txt",
		Lines:    prline.Lines(prline.Head, 9, 10),
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	if got := a.suggestFrom("a.txt", thread.Lines); !slices.Equal(got, []string{"lineg", "lineh"}) {
		t.Errorf("head lines 9-10: %q", got)
	}
	thread2 := prdata.Thread{
		Path:     "a.txt",
		Lines:    prline.Lines(prline.Base, 9, 10),
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	if got := a.suggestFrom("a.txt", thread2.Lines); got != nil {
		t.Errorf("base lines 9-10 gave the lines %q of the file", got)
	}
	thread3 := prdata.Thread{
		Lines:    prline.Line(prline.Base, 1),
		Comments: []prdata.Comment{{Body: "```suggestion\nx\n```", Author: "", Created: time.Time{}}},
		ID:       "",
		Path:     "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	if review.Suggestion(&thread3) != nil {
		t.Error("a suggestion on a line of the base can be applied")
	}
}

// With HEAD on the right (":gitdiff pr-head") and changes in the working
// tree that are not committed, a suggestion starts from the lines shown, HEAD's,
// not from the lines of the file with the same numbers.
func TestSuggestFromTheShownHead(t *testing.T) {
	a, file := prApp(t)
	b := a.CurText().Buf
	b.InsertAt(buffer.Pos{Row: 0, Col: 0}, "local1\nlocal2\n")
	if err := b.Save(); err != nil {
		t.Fatal(err)
	}
	a.Gd.Right = RightHead
	loadSides(a)
	shown := a.CurText()
	if !shown.ReadOnlyShown() || a.curTab().Path() != file {
		t.Fatal("the HEAD view is not shown")
	}
	shown.Buf.Cur = buffer.Pos{Row: 9, Col: 0}
	a.ReviewKey("c")
	if a.Review.Composer == nil {
		t.Fatalf("no comment editor: %q", tt(a.Status.Msg))
	}
	a.HandleKey(keys.Key{
		Code:        's',
		Mod:         keys.ModCtrl,
		Text:        "",
		ShiftedCode: 0,
		BaseCode:    0,
		Repeat:      false,
	})
	if got := a.Review.Composer.Ta.Value(); got != "```suggestion\nchanged\n```\n" {
		t.Errorf("a new comment on line 10 of HEAD starts from %q", got)
	}
	// editing a comment of a card goes the same way
	thread := prdata.Thread{
		Path:     "a.txt",
		Lines:    prline.Lines(prline.Head, 10, 11),
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	if got := a.suggestFrom("a.txt", thread.Lines); !slices.Equal(got, []string{"changed", "linek"}) {
		t.Errorf("a thread on lines 10-11 of HEAD starts from %q", got)
	}
}
