package markdown

import (
	"strings"
	"testing"
)

// selectAll is the text of the whole document, as copying it reads.
func selectAll(doc Doc, w int) string {
	return selText(doc, TextPos{Row: 0, Col: 0}, TextPos{Row: len(doc.Lines) - 1, Col: w - 1}, w)
}

func TestSelTextLikeABrowser(t *testing.T) {
	src := "# Title\n\nOne two three four five six seven eight nine ten eleven twelve.\n\n" +
		"- item one\n- [x] done\n  1. nested\n\n> quoted text\n\n" +
		"| a | b |\n|---|---|\n| 1 | two words here |\n\n" +
		"```go\nfunc main() {  }\n```\n\n---\n\nend"
	w := 30
	doc := Render(src, w, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	want := "Title\n\nOne two three four five six seven eight nine ten eleven twelve.\n\n" +
		"item one\ndone\nnested\n\nquoted text\n\n" +
		"a\tb\n1\ttwo words here\n\n" +
		"func main() {  }\n\nend"
	if got := selectAll(doc, w); got != want {
		t.Fatalf("copied\n%q\nwant\n%q", got, want)
	}
}

func TestSelTextPartial(t *testing.T) {
	doc := Render("hello world\n\n- abc def", 40, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	// from "world" to "ab" of the list item (row 2, after the bullet "• ")
	got := selText(doc, TextPos{Row: 0, Col: 6}, TextPos{Row: 2, Col: 3}, 40)
	if want := "world\n\nab"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// dragged backwards, the same
	if back := selText(doc, TextPos{Row: 2, Col: 3}, TextPos{Row: 0, Col: 6}, 40); back != got {
		t.Fatalf("backwards %q", back)
	}
}

func TestSelTextLongCodeAndCells(t *testing.T) {
	code := "x := \"" + "abcdefghij" + "abcdefghij" + "abcdefghij\""
	src := "```\n" + code + "\n```\n\n| k | v |\n|---|---|\n| key | a long value that is wrapped in its cell |\n"
	w := 24
	doc := Render(src, w, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	want := code + "\n\nk\tv\nkey\ta long value that is wrapped in its cell"
	if got := selectAll(doc, w); got != want {
		t.Fatalf("copied\n%q\nwant\n%q", got, want)
	}
}

func TestCopyMatchesLines(t *testing.T) {
	src := "# h\n\n> a\n> > b\n\n| x |\n|---|\n| y |\n\n```\nc\n```\n\n![alt](a.png)\n"
	doc := Render(src, 20, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	if len(doc.Copy) != len(doc.Lines) {
		t.Fatalf("%d copy rows for %d lines", len(doc.Copy), len(doc.Lines))
	}
}

func TestSelTextTableCells(t *testing.T) {
	src := "| k | v |\n|---|---|\n| key | abcdefghijklmnopqrstuvwxyz |\n"
	w := 18
	doc := Render(src, w, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	// a cut inside a word joins without a space
	if got, want := selectAll(doc, w), "k\tv\nkey\tabcdefghijklmnopqrstuvwxyz"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// only the first cell of the row "key": no tab after it
	row := 3 // the border, the header, the rule under it
	key := doc.Copy[row].Cells[0]
	got := selText(doc, TextPos{Row: row, Col: key[0]}, TextPos{Row: row, Col: key[1] - 1}, w)
	if got != "key" {
		t.Fatalf("one cell copied %q", got)
	}
}

func TestSelTextKeepsBlankCodeLines(t *testing.T) {
	doc := Render("```\n\nprint\n\n```\n", 20, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	if got, want := selectAll(doc, 20), "\nprint\n"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
}

func TestSelTextEmptyColumnAndWrappedStart(t *testing.T) {
	doc := Render("| | value |\n|---|---|\n| | data |\n", 30, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	if got, want := selectAll(doc, 30), "\tvalue\n\tdata"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	doc = Render("one two three four", 10, Opts{
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	// from the blank right of "one two" into the row below
	if got := selText(doc, TextPos{Row: 0, Col: 8}, TextPos{Row: 1, Col: 4}, 10); got != "three" {
		t.Fatalf("copied %q", got)
	}
}

func TestSelTextMermaidSource(t *testing.T) {
	st, k := newState(), testKit("")
	src := "graph TD\n    A --> B"
	doc := Render("```mermaid\n"+src+"\n```\n", 30, Opts{
		Mermaid:     func(code string, w int) *Media { return st.DiagramLines(k, code, w) },
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	if got := selectAll(doc, 30); !strings.HasPrefix(got, src+"\n") {
		t.Fatalf("copied %q", got)
	}
}

func TestDetailsHintIsNotCopied(t *testing.T) {
	doc := Render("<details><summary>Title</summary>\nbody\n</details>\n", 60, Opts{
		DetailsOpen: func(int, bool) bool { return false },
		DetailsHint: func(bool) string { return "click: open" },
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	got := selText(doc, TextPos{Row: 0, Col: 0}, TextPos{Row: 0, Col: 59}, 60)
	if got != "Title" {
		t.Fatalf("copied %q", got)
	}
}
