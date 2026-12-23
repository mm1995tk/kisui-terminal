package markdown

import (
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
)

// mdPlain is the text of a rendered document, a row per line.
func mdPlain(src string, w int) string {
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
	}, plainLex)
	var rows []string
	for _, l := range doc.Lines {
		rows = append(rows, strings.TrimRight(linePlain(l), " "))
	}
	return strings.Join(rows, "\n")
}

func TestMarkdownHidesHTMLComments(t *testing.T) {
	src := "before <!-- hidden --> after\n\n<!--\nmany\nlines\n-->\n\nnext\n<!-- one line -->\nsame paragraph\n\n`<!-- code -->`\n\n```\n<!-- fenced -->\n```\n"
	got := mdPlain(src, 40)
	for _, gone := range []string{"hidden", "many", "lines", "one line"} {
		if strings.Contains(got, gone) {
			t.Fatalf("%q is shown:\n%s", gone, got)
		}
	}
	for _, kept := range []string{"before after", "next same paragraph", "<!-- code -->", "<!-- fenced -->"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("%q is missing:\n%s", kept, got)
		}
	}
}

func TestMarkdownHTMLTags(t *testing.T) {
	src := "<div align=\"center\">\n\nline one<br>line two<br/>\n\n</div>\n\n- a<br>b\n\npress <kbd>Ctrl</kbd> and <b>bold</b>, mail <a@b.c> or <https://x.y>\n\n| h |\n|---|\n| x<br>y |\n"
	got := mdPlain(src, 60)
	want := []string{"line one", "line two", "• a", "  b", "press Ctrl and bold, mail <a@b.c> or <https://x.y>", "x y"}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Fatalf("%q is missing:\n%s", w, got)
		}
	}
	for _, gone := range []string{"<div", "</div>", "<br", "<kbd>", "<b>"} {
		if strings.Contains(got, gone) {
			t.Fatalf("%q is shown:\n%s", gone, got)
		}
	}
	if strings.HasPrefix(got, "\n") {
		t.Fatalf("a line of tags alone should not leave an empty row at the top:\n%q", got)
	}
}

func TestMarkdownCommentsInQuotesTablesAndLists(t *testing.T) {
	src := "> <!--\n> hidden\n> -->\n\nvisible\n\n| h |\n|---|\n| x <!-- cell --> y |\n\n- item\n  <!-- in item -->\n  more\n"
	got := mdPlain(src, 40)
	for _, gone := range []string{"hidden", "cell", "in item", "<!--", "-->"} {
		if strings.Contains(got, gone) {
			t.Fatalf("%q is shown:\n%s", gone, got)
		}
	}
	for _, kept := range []string{"visible", "x y", "item more"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("%q is missing:\n%s", kept, got)
		}
	}
}

func TestMarkdownBrInCodeSpanIsKept(t *testing.T) {
	got := mdPlain("write `<br>` or \\<br> here<br>next", 60)
	if !strings.Contains(got, "<br>") || !strings.Contains(got, "\nnext") {
		t.Fatalf("got:\n%s", got)
	}
}

func TestMarkdownBrKeepsInlineStyles(t *testing.T) {
	doc := Render("**first<br>second** and [one<br>two](https://example.com)", 60, Opts{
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
	}, plainLex)
	got := mdPlain("**first<br>second** and [one<br>two](https://example.com)", 60)
	if strings.Contains(got, "**") || strings.Contains(got, "https") || !strings.Contains(got, "first\nsecond and one\ntwo") {
		t.Fatalf("got:\n%s", got)
	}
	bold := 0
	for _, l := range doc.Lines {
		for _, sp := range l.Spans {
			if sp.Bold && (sp.Text == "first" || sp.Text == "second") {
				bold++
			}
		}
	}
	if bold != 2 {
		t.Fatalf("bold on %d rows: %+v", bold, doc.Lines)
	}
}

func TestMarkdownCommentEdgeCases(t *testing.T) {
	got := mdPlain("literal \\<!-- not a comment\n\nvisible\n\n> ```html\n> <!-- example -->\n> ```\n\nafter\n", 40)
	for _, kept := range []string{"<!-- not a comment", "visible", "<!-- example -->", "after"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("%q is missing:\n%s", kept, got)
		}
	}
}

func TestMarkdownBrTwiceAndQuotedAttributes(t *testing.T) {
	got := mdPlain("first<br><br>second<br>\n\nbefore <span title=\"1 > 0\">visible</span> after", 60)
	if !strings.Contains(got, "first\n\nsecond\n\nbefore visible after") {
		t.Fatalf("got:\n%q", got)
	}
}

func TestMarkdownFenceAndBrInAttributes(t *testing.T) {
	got := mdPlain("```markdown\n> ```\n<!-- literal\n```\n\nvisible\n\nbefore <span title=\"<br>\">x</span> after", 60)
	for _, kept := range []string{"<!-- literal", "visible", "before x after"} {
		if !strings.Contains(got, kept) {
			t.Fatalf("%q is missing:\n%s", kept, got)
		}
	}
}

func TestMarkdownUnclosedFenceInQuote(t *testing.T) {
	got := mdPlain("> ```\n> quoted code\n\n<!-- hidden -->\nvisible", 40)
	if strings.Contains(got, "hidden") || !strings.Contains(got, "visible") {
		t.Fatalf("got:\n%s", got)
	}
}

// linePlain is the text of l as it is drawn.
func linePlain(l style.Line) string {
	var sb strings.Builder
	for _, sp := range l.Spans {
		sb.WriteString(cells.Visible(sp.Text))
	}
	return sb.String()
}
