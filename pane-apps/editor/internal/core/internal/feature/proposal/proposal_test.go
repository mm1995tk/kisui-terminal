package proposal_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
)

// waiting is the state with a proposal for each name, of the change of /name
// to "name's". Their IDs are 1, 2 and so on.
func waiting(names ...string) *proposal.State {
	var s proposal.State
	for _, n := range names {
		s.Add(n, "/"+n, "x\n", n+"'s")
	}
	return &s
}

func check(t *testing.T, got []proposal.Outcome, want ...proposal.Outcome) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

// The user decides on the first; the next one follows.
func TestDecide(t *testing.T) {
	s := waiting("one", "two", "three")
	if s.First().Path != "/one" || s.Len() != 3 {
		t.Fatalf("first = %+v of %d", s.First(), s.Len())
	}
	check(t, s.Accept(), proposal.Accepted{ID: 1, Path: "/one", Text: "one's"})
	check(t, s.Reject(), proposal.Rejected{ID: 2, Path: "/two", Name: "two"})
	if s.First().Path != "/three" {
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
	check(t, s.CloseNamed("same"), proposal.Closed{ID: 2, Path: "/same", Name: "same"})
	check(t, s.CloseNamed("none"))
	check(t, s.CloseAll(),
		proposal.Closed{ID: 1, Path: "/one", Name: "one"},
		proposal.Closed{ID: 3, Path: "/same", Name: "same"},
		proposal.Closed{ID: 4, Path: "/two", Name: "two"})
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
	for h, want := range map[int]int{3: 4, 30: 26} {
		if got := proposal.Height(h); got != want {
			t.Errorf("Height(%d) = %d, want %d", h, got, want)
		}
	}
	for h, want := range map[int]int{3: 1, 4: 1, 26: 23} {
		if got := proposal.BodyRows(h); got != want {
			t.Errorf("BodyRows(%d) = %d, want %d", h, got, want)
		}
	}
}
