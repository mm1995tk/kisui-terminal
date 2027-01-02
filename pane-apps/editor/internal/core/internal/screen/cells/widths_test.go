package cells_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
)

var update = flag.Bool("update", false, "write widths.json again")

// widths is how wide the window draws characters (widths.json): gui/frontend/features/cells.ts
// counts with it. What is in neither list is one cell.
type widths struct {
	// The runes of no cell and of two, as ranges in hexadecimal: "300-36f", "ad".
	Zero []string `json:"zero"`
	Wide []string `json:"wide"`
	// Texts with their cells, for the test of the window: characters of more than
	// one rune are as wide as their first one, and two with U+FE0F after it.
	Texts map[string]int `json:"texts"`
}

// cellsOf is how many cells s is drawn in.
func cellsOf(s string) int {
	n := 0
	for _, w := range cells.Graphemes(s) {
		n += w
	}
	return n
}

var measured = []string{
	"→ … ● ─ ① ※ “ ”", "‥ ― ‑ ° ± × α Я", "日本語。「ｶﾅ」｛｝", "か\u3099", "e\u0301", "✅ ⚠ ⚠\ufe0f ❤\ufe0f", "1\ufe0f\u20e3", "🇯🇵", "👍🏽", "👨\u200d👩\u200d👧", "a\u200bb",
	"한글", "\u1112\u1161\u11ab", "\U000f0137 \ue0a0", "☰ ䷀ 𠮷",
}

// widths.json says what Graphemes counts, so that the two sides do not drift. Write
// it again with go test ./pane-apps/editor/internal/core/internal/screen/cells -run TestWidths -update.
func TestWidths(t *testing.T) {
	var zero, wide []string
	add := func(list []string, from, to rune) []string {
		if from == to {
			return append(list, fmt.Sprintf("%x", from))
		}
		return append(list, fmt.Sprintf("%x-%x", from, to))
	}
	const first, last = 0x80, 0x10ffff
	from, of := rune(first), cellsOf(string(rune(first)))
	for r := from; r <= last+1; r++ {
		w := -1
		if r <= last {
			w = cellsOf(string(r))
		}
		if r >= 0xd800 && r <= 0xdfff { // no characters
			w = 1
		}
		if w == of {
			continue
		}
		switch of {
		case 0:
			zero = add(zero, from, r-1)
		case 2:
			wide = add(wide, from, r-1)
		}
		from, of = r, w
	}
	texts := map[string]int{}
	for _, s := range measured {
		texts[s] = cellsOf(s)
	}
	b, err := json.MarshalIndent(widths{Zero: zero, Wide: wide, Texts: texts}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b = append(b, '\n')
	if *update {
		if err := os.WriteFile("widths.json", b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := os.ReadFile("widths.json"); err != nil || !bytes.Equal(got, b) {
		t.Errorf("widths.json is not what Graphemes counts (%v): write it again with -update", err)
	}
}
