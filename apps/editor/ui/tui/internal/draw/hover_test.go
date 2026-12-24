package draw

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// goplsHover is a hover as gopls sends it for fmt.Println.
const goplsHover = "```go\nfunc Println(a ...any) (n int, err error)\n```\n\n---\n\nPrintln formats using the default formats for its operands and writes to standard output. See `fmt` for [details](https://pkg.go.dev/fmt).\n"

// Every row of the box is as wide as the box, whatever is scrolled into view,
// with or without the copy icons as glyphs: the right border stays straight.
func TestHoverBoxShapeAndScroll(t *testing.T) {
	v := core.NewHoverView(goplsHover, nil, 38, 8, false)
	if v.MaxScroll() == 0 {
		t.Fatal("expected scrollable content")
	}
	for _, icons := range []bool{false, true} {
		for _, s := range []int{0, 2, 99} {
			for _, copied := range []int{-1, 0, 1} {
				box := Hover(v.Overlay(s, 0, copied), nil, icons)
				if len(box) != v.Height+4 {
					t.Fatalf("scroll %d: %d rows", s, len(box))
				}
				w := ansi.StringWidth(box[0])
				for i, row := range box {
					if ansi.StringWidth(row) != w {
						t.Fatalf("icons %v scroll %d copied %d: row %d is %d wide, want %d\n%s", icons, s, copied, i, ansi.StringWidth(row), w, ansi.Strip(strings.Join(box, "\n")))
					}
				}
			}
		}
	}
	box := Hover(v.Overlay(0, 0, -1), nil, false)
	if keys := ansi.Strip(box[len(box)-2]); !strings.Contains(keys, "next: tab") || !strings.Contains(keys, "↓") {
		t.Fatalf("keys row: %q", keys)
	}
}

// The borders carry no text: the headings and the keys are rows inside the box.
func TestHoverLayoutHeadingsRulesAndKeys(t *testing.T) {
	v := core.NewHoverView(goplsHover, []core.HoverDiag{{
		Severity: 1,
		Message:  "boom",
		Label:    "",
		Href:     "",
	}}, 80, 30, false)
	box := Hover(v.Overlay(0, 1, -1), nil, false)
	var plain []string
	for _, r := range box {
		plain = append(plain, ansi.Strip(r))
	}
	top, bottom := plain[0], plain[len(plain)-1]
	if strings.Trim(top, "╭─╮") != "" || strings.Trim(bottom, "╰─╯") != "" {
		t.Fatalf("text on a border:\n%s", strings.Join(plain, "\n"))
	}
	var heads []string
	rules := 0
	for _, r := range plain[1 : len(plain)-1] {
		if strings.HasPrefix(r, "├") {
			rules++
		}
		if strings.Contains(r, "●") || strings.Contains(r, "○") {
			heads = append(heads, r)
		}
	}
	if len(heads) != 3 || rules != 3 { // 3 sections: 2 rules between them and 1 above the keys
		t.Fatalf("heads %d rules %d:\n%s", len(heads), rules, strings.Join(plain, "\n"))
	}
	if !strings.Contains(heads[0], "○ Diagnostic") || !strings.Contains(heads[0], "error") || !strings.Contains(heads[1], "● Signature") || !strings.Contains(heads[2], "○ Doc") {
		t.Fatalf("heads:\n%s", strings.Join(heads, "\n"))
	}
	if !strings.Contains(plain[len(plain)-2], "next: tab  copy: y") {
		t.Fatalf("keys: %q", plain[len(plain)-2])
	}
}
