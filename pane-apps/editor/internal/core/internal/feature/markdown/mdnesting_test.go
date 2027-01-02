package markdown_test

import (
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
)

// maxNesting is how deep quotes and <details> nest; inside that many they are text.
const maxNesting = 8

// nestingDepth is how deep the blocks nest.
func nestingDepth(blocks []markdown.Block) int {
	d := 0
	for _, b := range blocks {
		if b.Kind == markdown.Quote || b.Kind == markdown.Details {
			d = max(d, 1+nestingDepth(b.Inner))
		}
	}
	return d
}

// repeatTo is s repeated up to n bytes.
func repeatTo(s string, n int) string { return strings.Repeat(s, n/len(s)) }

// cpuTime is the CPU time this process has used. Unlike the time on the clock,
// it does not go on while other tests have the CPU.
func cpuTime(t *testing.T) time.Duration {
	t.Helper()
	var u syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &u); err != nil {
		t.Fatal(err)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// renderTime is the least CPU time of a few renders of src. The garbage
// collector stays off during a render: its work depends on more than the text.
func renderTime(t *testing.T, src string, chooser func(int, bool) bool) (time.Duration, markdown.Doc) {
	t.Helper()
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	best := time.Duration(0)
	var doc markdown.Doc
	for i := range 3 {
		runtime.GC()
		start := cpuTime(t)
		doc = markdown.Render(src, 80, markdown.Opts{
			DetailsOpen: chooser,
			Mermaid:     nil,
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsHint: nil,
			DetailsName: "",
		})
		if took := cpuTime(t) - start; i == 0 || took < best {
			best = took
		}
	}
	return best, doc
}

// TestManyDetailsAreQuick looks for work that grows faster than the size of
// the text. A render is too slow only when it takes long and also grows more
// than twice as fast as the text: a slow machine makes the render slow, but not
// its growth.
func TestManyDetailsAreQuick(t *testing.T) {
	const size = 64 << 10
	cases := map[string]func(n int) string{
		"details on one line":            func(n int) string { return repeatTo("<details>", n) },
		"details line by line":           func(n int) string { return repeatTo("<details>\n", n) },
		"details open":                   func(n int) string { return repeatTo("<details open>", n) },
		"details with summary":           func(n int) string { return repeatTo("<details><summary>s</summary>\n", n) },
		"quotes":                         func(n int) string { return repeatTo("> ", n) + "text" },
		"quotes and details":             func(n int) string { return repeatTo("> <details open>\n", n) },
		"details closed at end":          func(n int) string { return repeatTo("<details>\n", n/2) + repeatTo("</details>\n", n/2) },
		"details side by side":           func(n int) string { return repeatTo("<details></details>", n) },
		"details closed and opened":      func(n int) string { return "<details>\n" + repeatTo("</details><details>", n) },
		"details with text side by side": func(n int) string { return repeatTo("<details><summary>s</summary>x</details>", n) },
	}
	choosers := map[string]func(int, bool) bool{
		"all open":   nil,
		"as written": func(_ int, open bool) bool { return open },
	}
	for name, gen := range cases {
		src := gen(size)
		for how, chooser := range choosers {
			took, doc := renderTime(t, src, chooser)
			if len(doc.Lines) == 0 {
				t.Errorf("%s, %s: nothing is shown", name, how)
			}
			if took <= 100*time.Millisecond {
				continue
			}
			// A quarter of the text should take about a quarter of the time;
			// work that grows with the square of the text takes a sixteenth.
			small, _ := renderTime(t, gen(size/4), chooser)
			if took > 8*small {
				t.Errorf("%s, %s: took %v, and %v for a quarter of the text", name, how, took, small)
			}
		}
		if d := nestingDepth(markdown.Parse(src, false)); d > maxNesting {
			t.Errorf("%s: nests %d deep, more than %d", name, d, maxNesting)
		}
	}
}

func TestNestingUpToTheLimit(t *testing.T) {
	src := strings.Repeat("<details><summary>S</summary>\n", maxNesting) + "body\n" + strings.Repeat("</details>\n", maxNesting)
	blocks := markdown.Parse(src, false)
	if d := nestingDepth(blocks); d != maxNesting {
		t.Fatalf("nests %d deep, want %d", d, maxNesting)
	}
	doc := markdown.Render(src, 80, bare)
	if len(doc.Details) != maxNesting {
		t.Errorf("%d rows open and close a <details>, want %d", len(doc.Details), maxNesting)
	}
	rows := strings.Split(strings.TrimRight(detailsText(doc), "\n"), "\n")
	if got := rows[len(rows)-1]; !strings.HasSuffix(got, "body") || strings.Count(got, "│") != maxNesting {
		t.Errorf("innermost row = %q, want body after %d bars", got, maxNesting)
	}

	quotes := markdown.Parse(strings.Repeat("> ", maxNesting+3)+"text", false)
	if d := nestingDepth(quotes); d != maxNesting {
		t.Errorf("quotes nest %d deep, want %d", d, maxNesting)
	}
}
