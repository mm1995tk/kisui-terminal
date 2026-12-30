package state

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The base and the head commit of a pull request number their lines apart.
// These tests are about a line number never being used for the other side:
// which lines a row of the diff shows, where a thread of the base is, and
// what is sent to each host for a comment on a line of the base.

// prSidesApp is prApp with two lines added after line 4 of a.txt, so that the
// lines after them have another number on each side: base line 10 (linej) is
// changed, and is head line 12.
func prSidesApp(t *testing.T, split bool) (*State, *desk.Tab, *desk.DiffView) {
	t.Helper()
	a, _ := prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return slices.Insert(lines, 4, "new1", "new2")
	})
	*gitdiff.PartsForTest(a.desk.Diff()).Split = split
	tb := a.CurText()
	return a, tb, a.DiffFor(tb)
}

// A card hangs where the mark of its thread is, on a row of the diff: a thread of
// the base in the pane of the base, on its line there, not on the line of the
// file that has the same number.
func TestCardOfBaseThread(t *testing.T) {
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
		a.ShowCard(th, tb.Path(), false)
		p := popupNamed(t, a, view.PopupCard)
		at, ok := p.At.(view.AtText)
		if !ok {
			return "-"
		}
		return fmt.Sprintf("%s %d", at.ID, at.Row)
	}
	file, base := tb.Path(), a.BuildDiffPanes(tb, a.DiffFor(tb), frame.DiffGeom{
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
	if got, want := at(del), base+" 11"; got != want {
		t.Errorf("side by side, deleted line: %q, want %q", got, want)
	}
	if got, want := at(same), base+" 8"; got != want {
		t.Errorf("side by side, unchanged line: %q, want %q", got, want)
	}
	// one pane: on the row that shows the line, a deleted one too
	a.desk.Diff().Command("unified")
	a.DiffFor(tb)
	if got, want := at(same), file+" 8"; got != want {
		t.Errorf("unified, unchanged line: %q, want %q", got, want)
	}
	if got, want := at(del), file+" 11"; got != want {
		t.Errorf("unified, deleted line: %q, want %q", got, want)
	}
}

// A suggestion starts from the lines of the head commit a thread is on: a
// thread on line 10 of the base does not take line 10 of the file.
func TestSuggestFromOnlyTheHead(t *testing.T) {
	a, _, _ := prSidesApp(t, true)
	if got := a.suggestFrom("a.txt", prline.Lines(prline.Head, 9, 10)); !slices.Equal(got, []string{"lineg", "lineh"}) {
		t.Errorf("head lines 9-10: %q", got)
	}
	if got := a.suggestFrom("a.txt", prline.Lines(prline.Base, 9, 10)); got != nil {
		t.Errorf("base lines 9-10 gave the lines %q of the file", got)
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
	*gitdiff.PartsForTest(a.desk.Diff()).Right = gitdiff.RightHead
	loadSides(a)
	shown := a.CurText()
	if !shown.ReadOnlyShown() || a.desk.CurTab().Path() != file {
		t.Fatal("the HEAD view is not shown")
	}
	shown.Buf.Cur = buffer.Pos{Row: 9, Col: 0}
	a.ReviewKey("c")
	if a.review.Composer() == nil {
		t.Fatalf("no comment editor: %q", a.status.Msg().String())
	}
	a.HandleKey(keys.Key{
		Code:        's',
		Mod:         keys.ModCtrl,
		Text:        "",
		ShiftedCode: 0,
		BaseCode:    0,
		Repeat:      false,
	})
	if got := a.review.Composer().Ta.Value(); got != "```suggestion\nchanged\n```\n" {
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
