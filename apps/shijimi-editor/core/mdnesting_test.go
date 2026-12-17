package core

import (
	"strings"
	"testing"
	"time"
)

// nestingDepth is how deep the blocks nest.
func nestingDepth(blocks []MdBlock) int {
	d := 0
	for _, b := range blocks {
		if b.Kind == MdQuote || b.Kind == MdDetails {
			d = max(d, 1+nestingDepth(b.Inner))
		}
	}
	return d
}

// repeatTo is s repeated up to n bytes.
func repeatTo(s string, n int) string { return strings.Repeat(s, n/len(s)) }

func TestManyDetailsAreQuick(t *testing.T) {
	const size = 64 << 10
	cases := map[string]string{
		"details on one line":            repeatTo("<details>", size),
		"details line by line":           repeatTo("<details>\n", size),
		"details open":                   repeatTo("<details open>", size),
		"details with summary":           repeatTo("<details><summary>s</summary>\n", size),
		"quotes":                         repeatTo("> ", size) + "text",
		"quotes and details":             repeatTo("> <details open>\n", size),
		"details closed at end":          repeatTo("<details>\n", size/2) + repeatTo("</details>\n", size/2),
		"details side by side":           repeatTo("<details></details>", size),
		"details closed and opened":      "<details>\n" + repeatTo("</details><details>", size),
		"details with text side by side": repeatTo("<details><summary>s</summary>x</details>", size),
	}
	choosers := map[string]func(int, bool) bool{
		"all open":   nil,
		"as written": func(_ int, open bool) bool { return open },
	}
	for name, src := range cases {
		for how, chooser := range choosers {
			start := time.Now()
			doc := RenderMarkdown(src, 80, MdOpts{DetailsOpen: chooser})
			took := time.Since(start)
			if took > 100*time.Millisecond {
				t.Errorf("%s, %s: took %v", name, how, took)
			}
			if len(doc.Lines) == 0 {
				t.Errorf("%s, %s: nothing is shown", name, how)
			}
		}
		if d := nestingDepth(ParseMarkdown(src, false)); d > mdMaxNesting {
			t.Errorf("%s: nests %d deep, more than %d", name, d, mdMaxNesting)
		}
	}
}

func TestNestingUpToTheLimit(t *testing.T) {
	src := strings.Repeat("<details><summary>S</summary>\n", mdMaxNesting) + "body\n" + strings.Repeat("</details>\n", mdMaxNesting)
	blocks := ParseMarkdown(src, false)
	if d := nestingDepth(blocks); d != mdMaxNesting {
		t.Fatalf("nests %d deep, want %d", d, mdMaxNesting)
	}
	doc := RenderMarkdown(src, 80, MdOpts{})
	if len(doc.Details) != mdMaxNesting {
		t.Errorf("%d rows open and close a <details>, want %d", len(doc.Details), mdMaxNesting)
	}
	rows := strings.Split(strings.TrimRight(detailsText(doc), "\n"), "\n")
	if got := rows[len(rows)-1]; !strings.HasSuffix(got, "body") || strings.Count(got, "│") != mdMaxNesting {
		t.Errorf("innermost row = %q, want body after %d bars", got, mdMaxNesting)
	}

	quotes := ParseMarkdown(strings.Repeat("> ", mdMaxNesting+3)+"text", false)
	if d := nestingDepth(quotes); d != mdMaxNesting {
		t.Errorf("quotes nest %d deep, want %d", d, mdMaxNesting)
	}
}
