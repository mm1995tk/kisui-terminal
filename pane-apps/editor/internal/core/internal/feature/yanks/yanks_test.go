package yanks_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
)

func yank(text string) yanks.Yank {
	return yanks.Yank{Text: text, Path: "a.go", Line: 1, At: time.Time{}}
}

func TestHistory(t *testing.T) {
	var h yanks.History
	for _, s := range []string{"one", "two", " \n", "", "one"} {
		h.Add(yank(s))
	}
	all := h.All()
	if len(all) != 2 || all[0].Text != "one" || all[1].Text != "two" {
		t.Fatalf("history = %+v", all)
	}
	const most = 50 // the history keeps no more
	for i := range most + 5 {
		h.Add(yank(fmt.Sprint("n", i)))
	}
	if all = h.All(); len(all) != most || all[0].Text != fmt.Sprint("n", most+4) {
		t.Errorf("%d kept, the first is %q", len(all), all[0].Text)
	}
}

func TestFirst(t *testing.T) {
	for _, c := range []struct {
		text, line string
		more       int
	}{
		{text: "one", line: "one", more: 0},
		{text: "\tone\n", line: "one", more: 0},
		{text: "\n  two {\n}\n", line: "two {", more: 2},
	} {
		if line, more := yank(c.text).First(); line != c.line || more != c.more {
			t.Errorf("%q: %q and %d more", c.text, line, more)
		}
	}
}
