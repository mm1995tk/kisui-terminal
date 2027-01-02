package jumplist_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/jumplist"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

func at(row int) jumplist.Loc { return jumplist.Loc{Path: "/a.txt", Row: row, Col: 0} }

// of is a list of the positions of rows, at the newest.
func of(rows ...int) *jumplist.List {
	var jl jumplist.List
	for _, r := range rows {
		jl.Push(at(r))
	}
	return &jl
}

// shown is the row that outs shows; it tells jl that the cursor is there.
func shown(t *testing.T, jl *jumplist.List, outs []jumplist.Outcome) int {
	t.Helper()
	if len(outs) != 1 {
		t.Fatalf("outcomes = %+v", outs)
	}
	s, ok := outs[0].(jumplist.Show)
	if !ok {
		t.Fatalf("outcomes = %+v", outs)
	}
	jl.Shown(s)
	return s.To.Row
}

// held is the rows of the positions of jl, whose cursor is at the newest: what
// going back from there shows.
func held(t *testing.T, jl *jumplist.List) []int {
	t.Helper()
	l := *jl // going back in the copy leaves jl where it is
	var rows []int
	for range l.Len() {
		rows = append(rows, shown(t, &l, l.Move(-1, nil)))
	}
	slices.Reverse(rows)
	return rows
}

func said(t *testing.T, outs []jumplist.Outcome, want any) {
	t.Helper()
	if len(outs) != 1 {
		t.Fatalf("outcomes = %+v", outs)
	}
	if n, ok := outs[0].(jumplist.Notice); !ok || !dicttest.Is(n.Msg, want) {
		t.Errorf("outcomes = %+v", outs)
	}
}

func TestBackRemembersWhereItLeft(t *testing.T) {
	jl, here := of(1, 2), at(9)
	if r := shown(t, jl, jl.Move(-1, &here)); r != 2 {
		t.Errorf("back -> %d", r)
	}
	if r := shown(t, jl, jl.Move(-1, &here)); r != 1 {
		t.Errorf("back -> %d", r)
	}
	said(t, jl.Move(-1, &here), dict.Dict.JumpNoBack)
	if r := shown(t, jl, jl.Move(1, &here)); r != 2 {
		t.Errorf("forward -> %d", r)
	}
	if r := shown(t, jl, jl.Move(1, &here)); r != 9 {
		t.Errorf("forward -> %d", r)
	}
	said(t, jl.Move(1, &here), dict.Dict.JumpNoForward)
}

func TestBackFromNowhere(t *testing.T) {
	jl := of(1, 2)
	if r := shown(t, jl, jl.Move(-1, nil)); r != 2 || jl.Len() != 2 {
		t.Errorf("back -> %d, %d positions", r, jl.Len())
	}
	var empty jumplist.List
	said(t, empty.Move(-1, nil), dict.Dict.JumpNoBack)
	said(t, empty.Move(1, nil), dict.Dict.JumpNoForward)
}

func TestPush(t *testing.T) {
	jl := of(1, 1, 2)
	if got := held(t, jl); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("the same position twice: %v", got)
	}
	here := at(3)
	shown(t, jl, jl.Move(-1, &here)) // on 2, with 3 in front
	jl.Push(at(5))
	if got := held(t, jl); !slices.Equal(got, []int{1, 5}) {
		t.Errorf("a new jump keeps the forward part: %v", got)
	}
	for r := range jumplist.Max + 20 {
		jl.Push(at(r))
	}
	if got := held(t, jl); len(got) != jumplist.Max || got[0] != 20 || got[jumplist.Max-1] != jumplist.Max+19 {
		t.Errorf("%d positions: %v", len(got), got)
	}
}

// A position whose file is gone leaves the list, and the next one in the same
// direction is shown.
func TestGoneIsSkipped(t *testing.T) {
	jl, here := of(1, 2, 3), at(9)
	outs := jl.Move(-1, &here)
	if r := shown(t, jl, jl.Gone(outs[0].(jumplist.Show))); r != 2 || jl.Len() != 3 {
		t.Errorf("back over a missing file -> %d, %d positions", r, jl.Len())
	}
	shown(t, jl, jl.Move(-1, &here)) // on 1
	outs = jl.Move(1, &here)
	if r := shown(t, jl, jl.Gone(outs[0].(jumplist.Show))); r != 9 || jl.Len() != 2 {
		t.Errorf("forward over a missing file -> %d, %d positions", r, jl.Len())
	}
	only := of(1)
	said(t, only.Gone(only.Move(-1, nil)[0].(jumplist.Show)), dict.Dict.JumpNoBack)
	if only.Len() != 0 {
		t.Errorf("%d positions", only.Len())
	}
}
