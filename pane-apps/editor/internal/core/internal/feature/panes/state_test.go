package panes_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/panes"
)

// opened is a state with the files 1 to n open, each shown in turn. 0 is no
// file.
func opened(n int) *panes.State[int] {
	s := new(panes.State[int])
	for i := range n {
		s.Add(i + 1)
		s.Settle()
	}
	return s
}

// want checks what is open, what the panes show (the focused one first) and the
// side of the focused one.
func want(t *testing.T, s *panes.State[int], open []int, cur, other, side int) {
	t.Helper()
	if !slices.Equal(s.All(), open) || s.Cur() != cur || s.Other() != other || s.Side() != side {
		t.Errorf("open %v, shown %d and %d on side %d; want %v, %d and %d on side %d",
			s.All(), s.Cur(), s.Other(), s.Side(), open, cur, other, side)
	}
}

// Closing shows the file that takes the place of the closed one, or the one
// before it at the end.
func TestClose(t *testing.T) {
	s := opened(4)
	s.Show(2)
	s.Close(s.Cur())
	want(t, s, []int{1, 3, 4}, 3, 0, 0)
	s.Show(4)
	s.Close(s.Cur())
	want(t, s, []int{1, 3}, 3, 0, 0)
	s.Close(s.Cur())
	s.Close(s.Cur())
	want(t, s, nil, 0, 0, 0)
	s.Close(s.Cur()) // nothing is shown
	want(t, s, nil, 0, 0, 0)
}

// A file that the focused pane does not show closes without changing what it
// shows; the pane beside goes with its file.
func TestCloseAnotherFile(t *testing.T) {
	s := opened(4)
	s.Close(2)
	want(t, s, []int{1, 3, 4}, 4, 0, 0)
	s.Split() // 4 on the left, nothing on the right
	s.Show(3)
	s.Settle()
	s.Close(1)
	if want(t, s, []int{3, 4}, 3, 4, 1); !s.IsSplit() {
		t.Error("the split is gone with a file that no pane shows")
	}
	s.Close(4)
	if want(t, s, []int{3}, 3, 0, 0); s.IsSplit() {
		t.Error("still split")
	}
}

func TestCloseAllBut(t *testing.T) {
	s := opened(3)
	s.Split()
	if closed := s.CloseAllBut(2); !slices.Equal(closed, []int{1, 3}) || s.IsSplit() || s.Last() != 0 {
		t.Errorf("closed %v, split %v, last %d", closed, s.IsSplit(), s.Last())
	}
	want(t, s, []int{2}, 2, 0, 0)
	s.CloseAllBut(0)
	want(t, s, nil, 0, 0, 0)
}

// The file opened last takes the place of another in the list.
func TestReplace(t *testing.T) {
	s := opened(4)
	s.Replace(2, 4)
	want(t, s, []int{1, 4, 3}, 4, 0, 0)
}

// Last goes back and forth between two files, counts an event as one step
// however many files it went through, and does not name a closed file.
func TestLast(t *testing.T) {
	s := opened(3)
	if s.Last() != 2 {
		t.Errorf("last = %d", s.Last())
	}
	s.Show(2)
	s.Show(1)
	if s.Settle(); s.Last() != 3 {
		t.Errorf("after one event through 2: last = %d", s.Last())
	}
	s.Show(3)
	s.Settle()
	if s.Close(s.Cur()); s.Last() != 1 {
		t.Errorf("after closing: last = %d", s.Last())
	}
	s.Show(1)
	if s.Settle(); s.Last() == 1 || s.Last() == 3 {
		t.Errorf("last = %d, with 1 shown and 3 closed", s.Last())
	}
}

// The new pane is on the right and shows the last file, or nothing.
func TestSplit(t *testing.T) {
	s := opened(2)
	s.Split()
	want(t, s, []int{1, 2}, 1, 2, 1)
	one := opened(1)
	one.Split()
	one.Settle()
	want(t, one, []int{1}, 0, 1, 1)
}

// The two panes never show the same file: chosen in the focused pane, the file
// of the other one takes the focus there (Show), or is swapped over (ShowHere).
func TestFileOfTheOtherPane(t *testing.T) {
	s := opened(3)
	s.Split() // 2 is on the right, 3 on the left
	s.Settle()
	s.Show(3)
	s.Settle()
	want(t, s, []int{1, 2, 3}, 3, 2, 0)
	s.ShowHere(2)
	s.Settle()
	want(t, s, []int{1, 2, 3}, 2, 3, 0)
}

func TestFocusSide(t *testing.T) {
	s := opened(2)
	if s.FocusSide(1) {
		t.Error("moved with one pane")
	}
	s.Split()
	if s.FocusSide(1) || !s.FocusSide(0) {
		t.Error("the focus was on the right")
	}
	want(t, s, []int{1, 2}, 2, 1, 0)
}

// Each pane goes back to its own last file.
func TestLastOfEachPane(t *testing.T) {
	s := opened(4)
	s.Split() // 3 on the right, 4 on the left
	s.Settle()
	s.Show(1)
	s.Settle()
	s.FocusSide(0)
	s.Show(2)
	s.Settle()
	if s.Last() != 4 {
		t.Errorf("the left pane goes back to %d", s.Last())
	}
	if s.FocusSide(1); s.Last() != 3 {
		t.Errorf("the right pane goes back to %d", s.Last())
	}
}

func TestUnsplit(t *testing.T) {
	for _, c := range []struct {
		keepFocused bool
		cur         int
	}{
		{keepFocused: true, cur: 1},
		{keepFocused: false, cur: 2},
	} {
		s := opened(2)
		s.Split()
		if changed := s.Unsplit(c.keepFocused); changed == c.keepFocused || s.IsSplit() {
			t.Errorf("keep %v: changed %v, split %v", c.keepFocused, changed, s.IsSplit())
		}
		want(t, s, []int{1, 2}, c.cur, 0, 0)
	}
}

// Closing the file of a pane drops the pane; with the other pane empty, the next
// file is shown and the split stays.
func TestCloseInASplit(t *testing.T) {
	s := opened(3)
	s.Split()
	s.Close(s.Cur())
	s.Settle()
	if want(t, s, []int{1, 3}, 3, 0, 0); s.IsSplit() {
		t.Error("still split")
	}
	empty := opened(2)
	empty.Show(2)
	empty.CloseAllBut(2)
	empty.Split() // nothing on the right, 2 on the left
	empty.Add(3)
	empty.Settle()
	empty.FocusSide(0)
	want(t, empty, []int{2, 3}, 2, 3, 0)
}

// A repeat of keys does several things before Settle: the file of the other pane
// may be shown and closed in one go.
func TestCloseTheFileOfTheOtherPane(t *testing.T) {
	s := opened(2)
	s.Split() // 1 on the right, 2 on the left
	s.Settle()
	s.Show(2)
	s.Close(s.Cur())
	want(t, s, []int{1}, 1, 0, 1)
	s.Settle()
	want(t, s, []int{1}, 1, 0, 1)
}

// Whatever is done, the panes show open files only, and never the same one.
func TestPanesShowOpenFiles(t *testing.T) {
	ops := []func(s *panes.State[int], n int){
		func(s *panes.State[int], n int) {
			if !s.Has(n) {
				s.Add(n)
			}
		},
		func(s *panes.State[int], n int) { s.Show(n) },
		func(s *panes.State[int], n int) { s.ShowHere(n) },
		func(s *panes.State[int], _ int) { s.Close(s.Cur()) },
		func(s *panes.State[int], n int) { s.CloseAllBut(n) },
		func(s *panes.State[int], _ int) {
			if !s.IsSplit() && s.Cur() != 0 {
				s.Split()
			}
		},
		func(s *panes.State[int], n int) { s.FocusSide(n % 2) },
		func(s *panes.State[int], n int) { s.Unsplit(n%2 == 0) },
		func(s *panes.State[int], n int) {
			if c := s.Cur(); c != n && c != 0 && s.Has(n) {
				s.Replace(n, c)
			}
		},
	}
	r := uint32(1)
	next := func(n int) int { r = r*1664525 + 1013904223; return int(r>>16) % n }
	s := new(panes.State[int])
	for i := range 20000 {
		op, n := next(len(ops)), 1+next(5)
		ops[op](s, n)
		if s.Cur() != 0 && !s.Has(s.Cur()) {
			t.Fatalf("step %d (operation %d on %d): %d is not open: %+v", i, op, n, s.Cur(), *s)
		}
		if next(4) == 0 {
			continue // the next step comes before Settle
		}
		s.Settle()
		for _, f := range []int{s.Cur(), s.Other(), s.Last()} {
			if f != 0 && !s.Has(f) {
				t.Fatalf("step %d (operation %d on %d): %d is not open: %+v", i, op, n, f, *s)
			}
		}
		if s.Cur() != 0 && (s.Cur() == s.Other() || s.Cur() == s.Last()) || !s.IsSplit() && s.Other() != 0 {
			t.Fatalf("step %d (operation %d on %d): %+v", i, op, n, *s)
		}
	}
}

// Recent begins with the file seen before the current one, which is at the end.
// All stays as the files were opened.
func TestRecent(t *testing.T) {
	recent := func(s *panes.State[int], order ...int) {
		t.Helper()
		if got := s.Recent(); !slices.Equal(got, order) {
			t.Errorf("recent %v, want %v", got, order)
		}
	}
	show := func(s *panes.State[int], t int) {
		s.Show(t)
		s.Settle()
	}
	s := opened(4)
	recent(s, 3, 2, 1, 4)
	show(s, 2)
	recent(s, 4, 3, 1, 2)
	show(s, 4)
	recent(s, 2, 3, 1, 4)
	want(t, s, []int{1, 2, 3, 4}, 4, 0, 0)

	s.Close(2) // a closed file leaves the list
	s.Settle()
	recent(s, 3, 1, 4)
	s.Add(5) // opened and gone from before anything was drawn
	s.Add(6)
	s.Settle()
	recent(s, 4, 3, 1, 5, 6)

	s.Split() // the pane on the right has the focus, and shows the file before
	s.Settle()
	recent(s, 6, 3, 1, 5, 4)
	s.FocusSide(0)
	s.Settle()
	recent(s, 4, 3, 1, 5, 6)

	s.CloseAllBut(3)
	s.Settle()
	recent(s, 3)
	s.Close(3)
	s.Settle()
	recent(s)
}

// Beside splits with the file that is shown staying the focused one.
func TestBeside(t *testing.T) {
	s := opened(3)
	s.Beside(1, 0)
	s.Settle()
	if want(t, s, []int{1, 2, 3}, 3, 1, 0); !s.IsSplit() {
		t.Error("not split")
	}
	s = opened(3)
	s.Beside(3, 1) // the same file is never in both
	s.Settle()
	if want(t, s, []int{1, 2, 3}, 3, 0, 1); !s.IsSplit() {
		t.Error("not split")
	}
}
