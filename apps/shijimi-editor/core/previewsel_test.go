package core

import (
	"strings"
	"testing"
)

// selectAll is the text of the whole document, as copying it reads.
func selectAll(doc MdDoc, w int) string {
	return previewSelText(doc, AgentPos{}, AgentPos{Row: len(doc.Lines) - 1, Col: w - 1}, w)
}

func TestPreviewSelTextLikeABrowser(t *testing.T) {
	src := "# Title\n\nOne two three four five six seven eight nine ten eleven twelve.\n\n" +
		"- item one\n- [x] done\n  1. nested\n\n> quoted text\n\n" +
		"| a | b |\n|---|---|\n| 1 | two words here |\n\n" +
		"```go\nfunc main() {  }\n```\n\n---\n\nend"
	w := 30
	doc := RenderMarkdown(src, w, MdOpts{})
	want := "Title\n\nOne two three four five six seven eight nine ten eleven twelve.\n\n" +
		"item one\ndone\nnested\n\nquoted text\n\n" +
		"a\tb\n1\ttwo words here\n\n" +
		"func main() {  }\n\nend"
	if got := selectAll(doc, w); got != want {
		t.Fatalf("copied\n%q\nwant\n%q", got, want)
	}
}

func TestPreviewSelTextPartial(t *testing.T) {
	doc := RenderMarkdown("hello world\n\n- abc def", 40, MdOpts{})
	// from "world" to "ab" of the list item (row 2, after the bullet "• ")
	got := previewSelText(doc, AgentPos{Row: 0, Col: 6}, AgentPos{Row: 2, Col: 3}, 40)
	if want := "world\n\nab"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// dragged backwards, the same
	if back := previewSelText(doc, AgentPos{Row: 2, Col: 3}, AgentPos{Row: 0, Col: 6}, 40); back != got {
		t.Fatalf("backwards %q", back)
	}
}

func TestPreviewSelTextLongCodeAndCells(t *testing.T) {
	code := "x := \"" + "abcdefghij" + "abcdefghij" + "abcdefghij\""
	src := "```\n" + code + "\n```\n\n| k | v |\n|---|---|\n| key | a long value that is wrapped in its cell |\n"
	w := 24
	doc := RenderMarkdown(src, w, MdOpts{})
	want := code + "\n\nk\tv\nkey\ta long value that is wrapped in its cell"
	if got := selectAll(doc, w); got != want {
		t.Fatalf("copied\n%q\nwant\n%q", got, want)
	}
}

func TestMdCopyMatchesLines(t *testing.T) {
	src := "# h\n\n> a\n> > b\n\n| x |\n|---|\n| y |\n\n```\nc\n```\n\n![alt](a.png)\n"
	doc := RenderMarkdown(src, 20, MdOpts{})
	if len(doc.Copy) != len(doc.Lines) {
		t.Fatalf("%d copy rows for %d lines", len(doc.Copy), len(doc.Lines))
	}
}

func TestPreviewSelTextTableCells(t *testing.T) {
	src := "| k | v |\n|---|---|\n| key | abcdefghijklmnopqrstuvwxyz |\n"
	w := 18
	doc := RenderMarkdown(src, w, MdOpts{})
	// a cut inside a word joins without a space
	if got, want := selectAll(doc, w), "k\tv\nkey\tabcdefghijklmnopqrstuvwxyz"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	// only the first cell of the row "key": no tab after it
	row := 3 // the border, the header, the rule under it
	key := doc.Copy[row].Cells[0]
	got := previewSelText(doc, AgentPos{Row: row, Col: key[0]}, AgentPos{Row: row, Col: key[1] - 1}, w)
	if got != "key" {
		t.Fatalf("one cell copied %q", got)
	}
}

func TestPreviewSelTextKeepsBlankCodeLines(t *testing.T) {
	doc := RenderMarkdown("```\n\nprint\n\n```\n", 20, MdOpts{})
	if got, want := selectAll(doc, 20), "\nprint\n"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
}

func TestPreviewSelTextEmptyColumnAndWrappedStart(t *testing.T) {
	doc := RenderMarkdown("| | value |\n|---|---|\n| | data |\n", 30, MdOpts{})
	if got, want := selectAll(doc, 30), "\tvalue\n\tdata"; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	doc = RenderMarkdown("one two three four", 10, MdOpts{})
	// from the blank right of "one two" into the row below
	if got := previewSelText(doc, AgentPos{Row: 0, Col: 8}, AgentPos{Row: 1, Col: 4}, 10); got != "three" {
		t.Fatalf("copied %q", got)
	}
}

func TestPreviewSelTextMermaidSource(t *testing.T) {
	a, _ := newTestCore(t, t.TempDir(), "", 80, 24)
	src := "graph TD\n    A --> B"
	doc := RenderMarkdown("```mermaid\n"+src+"\n```\n", 30, MdOpts{Mermaid: a.MermaidLines})
	if got := selectAll(doc, 30); !strings.HasPrefix(got, src+"\n") {
		t.Fatalf("copied %q", got)
	}
}
