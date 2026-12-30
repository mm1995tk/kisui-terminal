package yanks

import (
	"strings"
	"testing"
	"time"
)

func TestListShowsTheSelectedText(t *testing.T) {
	var h History
	h.Add(Yank{Text: strings.Repeat("a\n", 30), Path: "", Line: 0, At: time.Time{}})
	h.Add(Yank{Text: "short\n", Path: "", Line: 0, At: time.Time{}})
	l := NewList(&h)
	for _, c := range []struct {
		name                   string
		do                     func()
		lines, top, rows, over int
	}{
		{name: "the first", do: func() { l.Fit(0, 5) }, lines: 1, top: 0, rows: 5, over: 0},
		{name: "a long one", do: func() { l.Fit(1, 5) }, lines: 30, top: 0, rows: 5, over: 1},
		{name: "a page down", do: func() { l.Page("pgdown") }, lines: 30, top: 5, rows: 5, over: 1},
		{name: "past the end", do: func() { l.Scroll(100) }, lines: 30, top: 25, rows: 5, over: 1},
		{name: "more room than it takes", do: func() { l.Fit(1, 40) }, lines: 30, top: 20, rows: mostRows, over: 1},
		{name: "another", do: func() { l.Fit(0, 5) }, lines: 1, top: 0, rows: 5, over: 0},
		{name: "none", do: func() { l.Fit(-1, 0) }, lines: 0, top: 0, rows: 1, over: 0},
	} {
		c.do()
		lines, _, top, rows := l.Text()
		if len(lines) != c.lines || top != c.top || rows != c.rows || l.Overflows() != (c.over == 1) {
			t.Errorf("%s: %d lines, rows %d from %d, overflows %v", c.name, len(lines), rows, top, l.Overflows())
		}
	}
	if l.Page("j") {
		t.Error("j is no page")
	}
}
