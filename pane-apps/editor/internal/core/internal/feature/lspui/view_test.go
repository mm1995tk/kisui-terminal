package lspui_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
)

const goplsHover = "```go\nfunc Println(a ...any) (n int, err error)\n```\n\n---\n\nPrintln formats using the default formats for its operands and writes to standard output. See `fmt` for [details](https://pkg.go.dev/fmt).\n"

// minWidth is the width of the text of the narrowest popup.
const minWidth = 30

// laidOut is the rows of a popup whose text is at most w cells wide, all of them in view.
func laidOut(text string, w int) []lspui.HoverLine {
	_, lines := lspui.NewHoverView(text, nil, w+4, 100, false).InView(0)
	return lines
}

// rows is the text of each row of laidOut, without the headings of the sections and the
// rules between them.
func rows(text string, w int) []string {
	var out []string
	for _, l := range laidOut(text, w) {
		if l.Head != nil || l.Rule {
			continue
		}
		var sb strings.Builder
		for _, s := range l.Spans {
			sb.WriteString(s.Text)
		}
		out = append(out, sb.String())
	}
	return out
}

func TestHoverSeparatesSignatureAndDoc(t *testing.T) {
	parts := lspui.NewHoverView(goplsHover, nil, 64, 100, false).Parts()
	if len(parts) != 2 {
		t.Fatalf("%d sections: %+v", len(parts), parts)
	}
	signature, doc := parts[0].Blocks, parts[1].Blocks
	if len(signature) != 1 || !signature[0].Code || len(signature[0].Lines) != 1 {
		t.Errorf("signature: %+v", signature)
	}
	if len(doc) != 1 || doc[0].Code {
		t.Errorf("doc: %+v", doc)
	}
	got := rows(goplsHover, 60)
	if len(got) < 3 {
		t.Errorf("the doc is not wrapped: %q", got)
	}
	if text := strings.Join(got, "\n"); strings.Contains(text, "```") || strings.Contains(text, "](") {
		t.Errorf("markdown syntax leaked:\n%s", text)
	}
}

func TestHoverWrapNarrowWideRunes(t *testing.T) {
	done := make(chan struct{})
	go func() {
		laidOut("あい", 1)
		laidOut("```go\nあ\n```", 1)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the layout did not terminate")
	}
}

func TestHoverRuleDoesNotWidenBox(t *testing.T) {
	v := lspui.NewHoverView("```go\nvar x int\n```\n\n---\n\nshort", nil, 80, 10, false)
	if v.Width != minWidth {
		t.Fatalf("width=%d", v.Width)
	}
}

func TestHoverPlaintextFallback(t *testing.T) {
	const text = "func Println(a ...any)\n\nPrintln formats using the default formats."
	for _, p := range lspui.NewHoverView(text, nil, 64, 100, false).Parts() {
		for _, b := range p.Blocks {
			if b.Code {
				t.Errorf("plaintext rendered as code: %+v", b)
			}
		}
	}
	if slices.ContainsFunc(laidOut(text, 60), func(l lspui.HoverLine) bool { return l.Rule }) {
		t.Error("plaintext rendered with a rule")
	}
	if got, want := rows(text, 60), strings.Split(text, "\n"); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHoverSelTextKeepsCombiningMark(t *testing.T) {
	v := lspui.NewHoverView("xe\u0301y\n", nil, 40, 6, false)
	if got := v.SelText(lspui.HoverPt{Row: 1, Col: 0}, lspui.HoverPt{Row: 1, Col: 1}); got != "xe\u0301" {
		t.Fatalf("got %q", got)
	}
	if got := v.SelText(lspui.HoverPt{Row: 1, Col: 2}, lspui.HoverPt{Row: 1, Col: 2}); got != "y" {
		t.Fatalf("got %q", got)
	}
}

// A control character in a hover is a visible stand-in of width 1 from the
// start, so the box is sized and selected by the cells it draws.
func TestHoverControlCharsTakeACell(t *testing.T) {
	long := strings.Repeat("x", minWidth)
	v := lspui.NewHoverView("a\x07b"+long, nil, 60, 10, false)
	if v.Width != 3+minWidth {
		t.Fatalf("width = %d, want %d", v.Width, 3+minWidth)
	}
}

// A space in Japanese text is not where the row must end: the row is filled
// and breaks between Japanese characters.
func TestHoverWrapJapaneseFillsRow(t *testing.T) {
	got := rows("この関数は設定ファイルを読み込んで Config を返す。ファイルが見つからない場合は既定値を使う。", 40)
	want := []string{
		"この関数は設定ファイルを読み込んで",
		"Config を返す。ファイルが見つからない場",
		"合は既定値を使う。",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// 。 and a small kana do not start a row.
func TestHoverWrapKeepsKinsoku(t *testing.T) {
	got := rows("あいうえおかきくけこ。バッファ", 10)
	if len(got) < 3 {
		t.Errorf("not wrapped: %q", got)
	}
	for _, r := range got {
		if strings.HasPrefix(r, "。") || strings.HasPrefix(r, "ッ") || strings.HasPrefix(r, "ァ") {
			t.Fatalf("row starts with a character that must not: %q", r)
		}
	}
}

func TestHoverWrapEnglishAtSpaces(t *testing.T) {
	got := rows("Println formats using the default formats for its operands.", 20)
	want := []string{"Println formats", "using the default", "formats for its", "operands."}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestHoverWrapCutsLongWord(t *testing.T) {
	got := rows("see https://pkg.go.dev/net/http#ListenAndServe now", 12)
	for _, r := range got {
		if len(r) > 12 {
			t.Fatalf("row wider than 12: %q (all %q)", r, got)
		}
	}
	if !strings.Contains(strings.Join(got, ""), "https://pkg.go.dev/net/http#ListenAndServe") {
		t.Fatalf("text lost: %q", got)
	}
}

// gopls sends two blank lines before its rule; one is drawn for all of them. The blank
// lines inside code stay.
func TestHoverCollapsesBlankLines(t *testing.T) {
	for text, want := range map[string][]string{
		"doc\n\n\n---\n\nlink":             {"doc", "", "link"},
		"```go\na\n```\n\n\n```go\nb\n```": {"a", "", "b"},
		"```go\na\n\n\nb\n```":             {"a", "", "", "b"},
	} {
		if got := rows(text, 60); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// A Markdown escape shows the character without its backslash; a backslash
// that escapes nothing, or one in inline code, stays.
func TestHoverDropsMarkdownEscapes(t *testing.T) {
	for in, want := range map[string]string{
		`args is os.Args\[1:].`: `args is os.Args[1:].`,
		`a \*b\* \_c\_`:         `a *b* _c_`,
		`C:\path and \x`:        `C:\path and \x`,
		"`a\\[b` and \\`c":      `a\[b and ` + "`c",
		`ends with \`:           `ends with \`,
	} {
		if got := rows(in, 60); !slices.Equal(got, []string{want}) {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

func TestHoverViewSelText(t *testing.T) {
	v := lspui.NewHoverView("日本語 text\n\n---\n\nsecond line\n", nil, 40, 12, false)
	got := v.SelText(lspui.HoverPt{Row: 1, Col: 2}, lspui.HoverPt{Row: 1, Col: 5})
	if got != "本語" { // columns 2..5 cover the wide characters at 2-3 and 4-5
		t.Fatalf("got %q", got)
	}
	if v.SelText(lspui.HoverPt{Row: 4, Col: 2}, lspui.HoverPt{Row: 0, Col: 0}) == "" { // either order
		t.Fatal("reversed selection gave nothing")
	}
}
