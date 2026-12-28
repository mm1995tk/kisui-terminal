package lspui

import (
	"strings"
	"testing"
	"time"
)

const goplsHover = "```go\nfunc Println(a ...any) (n int, err error)\n```\n\n---\n\nPrintln formats using the default formats for its operands and writes to standard output. See `fmt` for [details](https://pkg.go.dev/fmt).\n"

func TestHoverSeparatesSignatureAndDoc(t *testing.T) {
	lines := hoverLines(goplsHover, 60)
	var code, text int
	for _, l := range lines {
		if l.code {
			code++
		} else {
			text++
		}
	}
	if code != 1 || text < 3 {
		t.Fatalf("code=%d text=%d", code, text)
	}
	if strings.Contains(plain(lines), "```") || strings.Contains(plain(lines), "](") {
		t.Fatalf("markdown syntax leaked:\n%s", plain(lines))
	}
}

// hoverLines converts hover markdown into wrapped lines at most w cells wide.
func hoverLines(text string, w int) []hoverLine { return wrapHover(parseHover(text, false), w) }

func plain(ls []hoverLine) string {
	var sb strings.Builder
	for _, l := range ls {
		for _, c := range l.cells {
			sb.WriteRune(c.R)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestHoverWrapNarrowWideRunes(t *testing.T) {
	done := make(chan struct{})
	go func() {
		hoverLines("あい", 1)
		hoverLines("```go\nあ\n```", 1)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("wrapCells did not terminate")
	}
}

func TestHoverRuleDoesNotWidenBox(t *testing.T) {
	v := NewHoverView("```go\nvar x int\n```\n\n---\n\nshort", nil, 80, 10, false)
	if v.Width != hoverMinWidth {
		t.Fatalf("width=%d", v.Width)
	}
}

func TestHoverPlaintextFallback(t *testing.T) {
	lines := hoverLines("func Println(a ...any)\n\nPrintln formats using the default formats.", 60)
	for _, l := range lines {
		if l.code || l.rule {
			t.Fatalf("plaintext rendered as code/rule: %+v", l)
		}
	}
	if !strings.Contains(plain(lines), "func Println(a ...any)") {
		t.Fatalf("text lost:\n%s", plain(lines))
	}
}

func TestHoverSelTextKeepsCombiningMark(t *testing.T) {
	v := NewHoverView("xéy\n", nil, 40, 6, false)
	if got := v.SelText(HoverPt{Row: 1, Col: 0}, HoverPt{Row: 1, Col: 1}); got != "xé" {
		t.Fatalf("got %q", got)
	}
	if got := v.SelText(HoverPt{Row: 1, Col: 2}, HoverPt{Row: 1, Col: 2}); got != "y" {
		t.Fatalf("got %q", got)
	}
}

// A control character in a hover is a visible stand-in of width 1 from the
// start, so the box is sized and selected by the cells it draws.
func TestHoverControlCharsTakeACell(t *testing.T) {
	long := strings.Repeat("x", hoverMinWidth)
	v := NewHoverView("a\x07b"+long, nil, 60, 10, false)
	if v.Width != 3+hoverMinWidth {
		t.Fatalf("width = %d, want %d", v.Width, 3+hoverMinWidth)
	}
}

func rows(ls []hoverLine) []string {
	return strings.Split(strings.TrimSuffix(plain(ls), "\n"), "\n")
}

// A space in Japanese text is not where the row must end: the row is filled
// and breaks between Japanese characters.
func TestHoverWrapJapaneseFillsRow(t *testing.T) {
	got := rows(hoverLines("この関数は設定ファイルを読み込んで Config を返す。ファイルが見つからない場合は既定値を使う。", 40))
	want := []string{
		"この関数は設定ファイルを読み込んで",
		"Config を返す。ファイルが見つからない場",
		"合は既定値を使う。",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// 。 and a small kana do not start a row.
func TestHoverWrapKeepsKinsoku(t *testing.T) {
	for _, r := range rows(hoverLines("あいうえおかきくけこ。バッファ", 10)) {
		if strings.HasPrefix(r, "。") || strings.HasPrefix(r, "ッ") || strings.HasPrefix(r, "ァ") {
			t.Fatalf("row starts with a character that must not: %q", r)
		}
	}
}

func TestHoverWrapEnglishAtSpaces(t *testing.T) {
	got := rows(hoverLines("Println formats using the default formats for its operands.", 20))
	want := []string{"Println formats", "using the default", "formats for its", "operands."}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q", got)
	}
}

func TestHoverWrapCutsLongWord(t *testing.T) {
	got := rows(hoverLines("see https://pkg.go.dev/net/http#ListenAndServe now", 12))
	for _, r := range got {
		if len(r) > 12 {
			t.Fatalf("row wider than 12: %q (all %q)", r, got)
		}
	}
	if !strings.Contains(strings.Join(got, ""), "https://pkg.go.dev/net/http#ListenAndServe") {
		t.Fatalf("text lost: %q", got)
	}
}

// gopls sends two blank lines before its rule; one is drawn.
func TestHoverCollapsesBlankLines(t *testing.T) {
	ls := parseHover("doc\n\n\n---\n\nlink", false)
	var blank int
	for _, l := range ls {
		if isBlank(l) {
			blank++
		}
	}
	if blank != 2 || len(ls) != 5 {
		t.Fatalf("lines=%d blank=%d", len(ls), blank)
	}
	code := parseHover("```go\na\n\n\nb\n```", false)
	if len(code) != 4 {
		t.Fatalf("blank lines in code changed: %d", len(code))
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
		if got := strings.TrimSuffix(plain(parseHover(in, false)), "\n"); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

func TestHoverViewSelText(t *testing.T) {
	v := NewHoverView("日本語 text\n\n---\n\nsecond line\n", nil, 40, 12, false)
	got := v.SelText(HoverPt{Row: 1, Col: 2}, HoverPt{Row: 1, Col: 5})
	if got != "本語" { // columns 2..5 cover the wide characters at 2-3 and 4-5
		t.Fatalf("got %q", got)
	}
	if v.SelText(HoverPt{Row: 4, Col: 2}, HoverPt{Row: 0, Col: 0}) == "" { // either order
		t.Fatal("reversed selection gave nothing")
	}
}
