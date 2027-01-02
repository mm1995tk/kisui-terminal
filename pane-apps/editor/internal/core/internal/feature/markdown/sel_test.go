package markdown_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// copied is what a drag from cell a to cell b copies of the preview v.
func copied(v markdown.Shown, a, b markdown.TextPos) string {
	s := newState()
	s.SelStart(v, a)
	return s.SelMove(v, b, true)
}

// copyAll is the text of the whole document src in a preview w wide, as copying it reads.
func copyAll(src string, w int) string {
	v := shownOver(src, w)
	return copied(v, markdown.TextPos{Row: 0, Col: 0}, markdown.TextPos{Row: newState().Part(v, 0, 0).Rows - 1, Col: w - 1})
}

func TestSelTextLikeABrowser(t *testing.T) {
	src := "# Title\n\nOne two three four five six seven eight nine ten eleven twelve.\n\n" +
		"- item one\n- [x] done\n  1. nested\n\n> quoted text\n\n" +
		"| a | b |\n|---|---|\n| 1 | two words here |\n\n" +
		"```go\nfunc main() {  }\n```\n\n---\n\nend"
	w := 30
	want := "Title\n\nOne two three four five six seven eight nine ten eleven twelve.\n\n" +
		"item one\ndone\nnested\n\nquoted text\n\n" +
		"a\tb\n1\ttwo words here\n\n" +
		"func main() {  }\n\nend"
	if got := copyAll(src, w); got != want {
		t.Fatalf("copied\n%q\nwant\n%q", got, want)
	}
}

func TestSelTextPartial(t *testing.T) {
	v := shownOver("hello world\n\n- abc def", 40)
	// from "world" to "ab" of the list item (row 2, after the bullet "• ")
	got := copied(v, markdown.TextPos{Row: 0, Col: 6}, markdown.TextPos{Row: 2, Col: 3})
	if want := "world\n\nab"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// dragged backwards, the same
	if back := copied(v, markdown.TextPos{Row: 2, Col: 3}, markdown.TextPos{Row: 0, Col: 6}); back != got {
		t.Fatalf("backwards %q", back)
	}
}

func TestSelTextLongCodeAndCells(t *testing.T) {
	code := "x := \"" + "abcdefghij" + "abcdefghij" + "abcdefghij\""
	src := "```\n" + code + "\n```\n\n| k | v |\n|---|---|\n| key | a long value that is wrapped in its cell |\n"
	w := 24
	want := code + "\n\nk\tv\nkey\ta long value that is wrapped in its cell"
	if got := copyAll(src, w); got != want {
		t.Fatalf("copied\n%q\nwant\n%q", got, want)
	}
}

func TestCopyMatchesLines(t *testing.T) {
	src := "# h\n\n> a\n> > b\n\n| x |\n|---|\n| y |\n\n```\nc\n```\n\n![alt](a.png)\n"
	doc := markdown.Render(src, 20, bare)
	if len(doc.Copy) != len(doc.Lines) {
		t.Fatalf("%d copy rows for %d lines", len(doc.Copy), len(doc.Lines))
	}
}

func TestSelTextTableCells(t *testing.T) {
	src := "| k | v |\n|---|---|\n| key | abcdefghijklmnopqrstuvwxyz |\n"
	w := 18
	// a cut inside a word joins without a space
	if got, want := copyAll(src, w), "k\tv\nkey\tabcdefghijklmnopqrstuvwxyz"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// only the first cell of the row "key": no tab after it
	row := 3 // the border, the header, the rule under it
	key := markdown.Render(src, w, bare).Copy[row].Cells[0]
	got := copied(shownOver(src, w), markdown.TextPos{Row: row, Col: key[0]}, markdown.TextPos{Row: row, Col: key[1] - 1})
	if got != "key" {
		t.Fatalf("one cell copied %q", got)
	}
}

func TestSelTextKeepsBlankCodeLines(t *testing.T) {
	if got, want := copyAll("```\n\nprint\n\n```\n", 20), "\nprint\n"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
}

func TestSelTextEmptyColumnAndWrappedStart(t *testing.T) {
	if got, want := copyAll("| | value |\n|---|---|\n| | data |\n", 30), "\tvalue\n\tdata"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	v := shownOver("one two three four", 10)
	// from the blank right of "one two" into the row below
	if got := copied(v, markdown.TextPos{Row: 0, Col: 8}, markdown.TextPos{Row: 1, Col: 4}); got != "three" {
		t.Fatalf("copied %q", got)
	}
}

func TestSelTextMermaidSource(t *testing.T) {
	src := "graph TD\n    A --> B"
	if got := copyAll("```mermaid\n"+src+"\n```\n", 30); !strings.HasPrefix(got, src+"\n") {
		t.Fatalf("copied %q", got)
	}
}

func TestDetailsHintIsNotCopied(t *testing.T) {
	v := shownOver("<details><summary>Title</summary>\nbody\n</details>\n", 60)
	if row := rowsText(newState(), v, 1); !strings.Contains(row, dict.Current().PreviewDetailsOpen()) {
		t.Fatalf("no hint in %q", row)
	}
	if got := copied(v, markdown.TextPos{Row: 0, Col: 0}, markdown.TextPos{Row: 0, Col: 59}); got != "Title" {
		t.Fatalf("copied %q", got)
	}
}
