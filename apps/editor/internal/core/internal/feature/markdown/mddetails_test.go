package markdown

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func detailsText(doc Doc) string {
	var b strings.Builder
	for _, l := range doc.Lines {
		for _, sp := range l.Spans {
			b.WriteString(sp.Text)
		}
		b.WriteString("\n")
	}
	return ansi.Strip(b.String())
}

const detailsSrc = "before\n\n<details>\n<summary>More   info</summary>\n\nhidden **text**\n\n<details open><summary>Inner</summary>\ndeep\n</details>\n</details>\n\n<details open>\n<summary>Shown</summary>\n\nvisible\n</details>\n\nafter\n"

func hint(open bool) string {
	if open {
		return "click: close"
	}
	return "click: open"
}

func TestDetailsClosedByDefault(t *testing.T) {
	doc := render(detailsSrc, 60, Opts{
		DetailsOpen: func(id int, def bool) bool { return def },
		DetailsHint: hint,
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	got := detailsText(doc)
	for _, want := range []string{"before", "▸ More info  click: open", "▾ Shown  click: close", "│ visible", "after"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in\n%s", want, got)
		}
	}
	for _, gone := range []string{"hidden", "Inner", "deep", "<details", "summary>"} {
		if strings.Contains(got, gone) {
			t.Fatalf("%q should be hidden in\n%s", gone, got)
		}
	}
	// the closed one is 0, the one inside it 1, so the open one after is 2
	if len(doc.Details) != 2 || doc.Details[0].ID != 0 || doc.Details[1].ID != 2 {
		t.Fatalf("details = %+v", doc.Details)
	}
	if !strings.HasPrefix(detailsText(Doc{
		Lines:   doc.Lines[doc.Details[1].Row:],
		Images:  nil,
		Copy:    nil,
		Details: nil,
	}), "▾ Shown") {
		t.Fatalf("row of Shown = %d in\n%s", doc.Details[1].Row, got)
	}
}

func TestDetailsOpenedShowsNested(t *testing.T) {
	doc := render(detailsSrc, 60, Opts{
		DetailsOpen: func(id int, def bool) bool { return id == 0 || def },
		DetailsHint: hint,
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	got := detailsText(doc)
	for _, want := range []string{"▾ More info", "│ hidden text", "│ ▾ Inner", "│ │ deep", "▾ Shown"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in\n%s", want, got)
		}
	}
	ids := []int{}
	for _, d := range doc.Details {
		ids = append(ids, d.ID)
	}
	if len(ids) != 3 || ids[0] != 0 || ids[1] != 1 || ids[2] != 2 {
		t.Fatalf("ids = %v", ids)
	}
}

func TestDetailsOpenWithoutChooser(t *testing.T) {
	// the agent panel passes no DetailsOpen: everything is shown, with no hint
	got := detailsText(render(detailsSrc, 60, Opts{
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
	}, uncolored))
	if !strings.Contains(got, "▾ More info\n") || !strings.Contains(got, "│ hidden text") || strings.Contains(got, "click") {
		t.Fatalf("got\n%s", got)
	}
}

func TestDetailsEmptySummary(t *testing.T) {
	got := detailsText(render("<details>\nbody\n</details>\n", 60, Opts{
		DetailsOpen: func(int, bool) bool { return false },
		DetailsName: "Details",
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsHint: nil,
		seq:         nil,
		lex:         nil,
	}, uncolored))
	if strings.TrimSpace(got) != "▸ Details" {
		t.Fatalf("got %q", got)
	}
}

func TestDetailsUnclosedTakesTheRest(t *testing.T) {
	got := detailsText(render("a\n\n<details><summary>S</summary>\nb\n\nc\n", 60, Opts{
		DetailsOpen: func(int, bool) bool { return false },
		Mermaid:     nil,
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored))
	if strings.Contains(got, "b") || strings.Contains(got, "c") || !strings.Contains(got, "▸ S") {
		t.Fatalf("got\n%s", got)
	}
}

// solid is blocks without the gaps.
func solid(blocks []Block) []Block {
	var out []Block
	for _, b := range blocks {
		if b.Kind != Gap {
			b.Inner = solid(b.Inner)
			out = append(out, b)
		}
	}
	return out
}

func TestDetailsSummaryIsItsOwn(t *testing.T) {
	b := solid(Parse("<details>\n<details><summary>Inner</summary>\nx\n</details>\n</details>\n", false))
	if len(b) != 1 || b[0].Text != "" || len(b[0].Inner) != 1 || b[0].Inner[0].Text != "Inner" {
		t.Fatalf("blocks = %+v", b)
	}
}

func TestDetailsTagsInCodeAreText(t *testing.T) {
	src := "<details><summary>S</summary>\n\n```html\n<details>\n</details>\n```\n\nuse `</details>` here\n</details>\n\nafter\n"
	b := solid(Parse(src, false))
	if len(b) != 2 || b[0].Kind != Details || b[len(b)-1].Text != "after" {
		t.Fatalf("blocks = %+v", b)
	}
	got := detailsText(render(src, 60, Opts{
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
	}, uncolored))
	for _, want := range []string{"<details>", "</details>", "after"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in\n%s", want, got)
		}
	}
}

func TestDetailsOpenOnlyAsAttribute(t *testing.T) {
	for src, want := range map[string]bool{
		"<details title=\"keep open please\">\nx\n</details>\n": false,
		"<details class='a' open>\nx\n</details>\n":             true,
		"<details open=\"\">\nx\n</details>\n":                  true,
	} {
		if b := solid(Parse(src, false)); len(b) != 1 || b[0].Open != want {
			t.Fatalf("%q: blocks = %+v", src, b)
		}
	}
}

func TestDetailsSummaryNotFromCode(t *testing.T) {
	for _, src := range []string{
		"<details>\n\n```html\n<summary>Example</summary>\n```\n</details>\n",
		"<details>\nuse `<summary>Example</summary>` here\n</details>\n",
	} {
		b := solid(Parse(src, false))
		if len(b) != 1 || b[0].Text != "" {
			t.Fatalf("%q: blocks = %+v", src, b)
		}
		if got := detailsText(render(src, 60, Opts{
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
		}, uncolored)); !strings.Contains(got, "<summary>Example</summary>") {
			t.Fatalf("%q: the example should stay in the body:\n%s", src, got)
		}
	}
}

func TestDetailsTextAfterTheEnd(t *testing.T) {
	b := solid(Parse("<details><summary>First</summary>one</details><details><summary>Second</summary>two</details>\n", false))
	if len(b) != 2 || b[0].Text != "First" || b[1].Text != "Second" {
		t.Fatalf("blocks = %+v", b)
	}
	b = solid(Parse("<details><summary>S</summary>x</details> tail\n", false))
	if len(b) != 2 || b[1].Kind != Para || b[1].Text != "tail" {
		t.Fatalf("blocks = %+v", b)
	}
}

func TestDetailsQuotedFenceEndsWithTheQuote(t *testing.T) {
	b := solid(Parse("<details>\n<summary>S</summary>\n> ```go\n> example\n\n</details>\n\nafter\n", false))
	if len(b) != 2 || b[0].Kind != Details || b[1].Text != "after" {
		t.Fatalf("blocks = %+v", b)
	}
}
