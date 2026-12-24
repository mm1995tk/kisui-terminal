package proposal

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// waiting is the state with a proposal for each name, of the change of /name
// to "name's". Their IDs are 1, 2 and so on.
func waiting(names ...string) *State {
	s := State{waiting: nil, last: 0}
	for _, n := range names {
		s.Add(n, "/"+n, "x\n", n+"'s")
	}
	return &s
}

func check(t *testing.T, got []Outcome, want ...Outcome) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

// The user decides on the first; the next one follows.
func TestDecide(t *testing.T) {
	s := waiting("one", "two", "three")
	if s.First().id != 1 || s.Len() != 3 {
		t.Fatalf("first = %+v of %d", s.First(), s.Len())
	}
	check(t, s.Accept(), Accepted{ID: 1, Path: "/one", Text: "one's"})
	check(t, s.Reject(), Rejected{ID: 2, Path: "/two", Name: "two"})
	if s.First().id != 3 {
		t.Errorf("first = %+v", s.First())
	}
	s.Withdraw(3)
	if s.Len() != 0 || s.First() != nil {
		t.Errorf("%d left", s.Len())
	}
	check(t, s.Accept())
	check(t, s.Reject())
}

func TestClose(t *testing.T) {
	s := waiting("one", "same", "same", "two")
	check(t, s.CloseNamed("same"), Closed{ID: 2, Path: "/same", Name: "same"})
	check(t, s.CloseNamed("none"))
	check(t, s.CloseAll(),
		Closed{ID: 1, Path: "/one", Name: "one"},
		Closed{ID: 3, Path: "/same", Name: "same"},
		Closed{ID: 4, Path: "/two", Name: "two"})
	check(t, s.CloseAll())
	if s.Len() != 0 {
		t.Errorf("%d left", s.Len())
	}
}

// The scroll stays inside the lines, and each proposal starts at its top.
func TestScroll(t *testing.T) {
	var text strings.Builder
	for i := range 20 {
		fmt.Fprintln(&text, i)
	}
	s := waiting()
	s.Add("long", "/a", "", text.String()) // the hunk's head and 20 lines
	s.Add("next", "/b", "", text.String())
	s.Scroll(-1)
	if s.First().Scroll != 0 {
		t.Errorf("above the top: %d", s.First().Scroll)
	}
	s.Scroll(3)
	s.Fit(10)
	if s.First().Scroll != 3 {
		t.Errorf("scroll = %d", s.First().Scroll)
	}
	s.Scroll(50)
	s.Fit(10) // 7 rows of lines
	if s.First().Scroll != 14 {
		t.Errorf("at the end: %d", s.First().Scroll)
	}
	s.Fit(40)
	if s.First().Scroll != 0 {
		t.Errorf("when all lines fit: %d", s.First().Scroll)
	}
	s.Scroll(5)
	s.Reject()
	if s.First().Scroll != 0 {
		t.Errorf("the next one starts at %d", s.First().Scroll)
	}
}

func TestBox(t *testing.T) {
	for w, want := range map[int]int{10: 30, 100: 80, 300: 140} {
		if got := Width(w); got != want {
			t.Errorf("Width(%d) = %d, want %d", w, got, want)
		}
	}
	for h, want := range map[int]int{3: 4, 30: 26} {
		if got := Height(h); got != want {
			t.Errorf("Height(%d) = %d, want %d", h, got, want)
		}
	}
}
