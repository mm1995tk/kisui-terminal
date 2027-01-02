package kittyproto_test

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/kittyproto"
)

// placeholder is the character of a cell that an image shows on; the marks after it say
// which row and column of the image the cell is.
const placeholder = "\U0010EEEE"

// marks is the marks of the numbers 0 to MaxCells-1, read from the cells of an image of one
// row.
func marks(t *testing.T) []rune {
	t.Helper()
	row := strings.TrimSuffix(strings.TrimPrefix(kittyproto.Placeholders(0, kittyproto.MaxCells, 1)[0], "\x1b[38;2;0;0;0m"), "\x1b[39m")
	var out []rune
	for i, cell := range strings.Split(row, placeholder)[1:] {
		rs := []rune(cell)
		if len(rs) != 2 || i > 0 && rs[0] != out[0] {
			t.Fatalf("cell %d = %q, want the marks of row 0 and of the column", i, cell)
		}
		out = append(out, rs[1])
	}
	return out
}

func TestMarksOfTheCells(t *testing.T) {
	m := marks(t)
	if len(m) != 297 || kittyproto.MaxCells != 297 {
		t.Fatalf("%d marks for %d cells, want 297", len(m), kittyproto.MaxCells)
	}
	if m[0] != 0x305 || m[1] != 0x30d {
		t.Errorf("unexpected first marks %U %U", m[0], m[1])
	}
	for i := 1; i < len(m); i++ {
		if m[i] <= m[i-1] {
			t.Fatalf("the marks are not ascending at %d", i)
		}
	}
}

func TestPlaceholders(t *testing.T) {
	m, lines := marks(t), kittyproto.Placeholders(0x010203, 3, 2)
	if len(lines) != 2 {
		t.Fatalf("got %d lines", len(lines))
	}
	if !strings.HasPrefix(lines[0], "\x1b[38;2;1;2;3m") {
		t.Errorf("image id missing from foreground colour: %q", lines[0])
	}
	if n := strings.Count(lines[1], placeholder); n != 3 {
		t.Errorf("line 1 has %d placeholders, want 3", n)
	}
	if !strings.Contains(lines[1], placeholder+string(m[1])+string(m[2])) {
		t.Errorf("row 1 / column 2 cell not found: %q", lines[1])
	}
	// the TUI measures lines with this; it must be exactly the column count
	for i, l := range lines {
		if w := ansi.StringWidth(l); w != 3 {
			t.Errorf("line %d width = %d, want 3", i, w)
		}
	}
	if got := kittyproto.Placeholders(1, kittyproto.MaxCells+50, 1); ansi.StringWidth(got[0]) != kittyproto.MaxCells {
		t.Errorf("columns are not clamped to %d", kittyproto.MaxCells)
	}
}

func TestTransmitChunks(t *testing.T) {
	data := bytes.Repeat([]byte{0xab}, 10000)
	s := kittyproto.Transmit(7, data, 40, 10)
	if !strings.HasPrefix(s, "\x1b_Ga=T,U=1,f=100,i=7,c=40,r=10,C=1,q=2,m=1;") {
		t.Errorf("bad first chunk header: %q", s[:60])
	}
	chunks := strings.Split(strings.TrimSuffix(s, "\x1b\\"), "\x1b\\")
	if len(chunks) != 4 { // 10000 bytes = 13336 base64 chars = 4 chunks
		t.Fatalf("got %d chunks, want 4", len(chunks))
	}
	for i, c := range chunks {
		_, payload, _ := strings.Cut(c, ";")
		if len(payload) > 4096 {
			t.Errorf("chunk %d payload is %d bytes", i, len(payload))
		}
		last := i == len(chunks)-1
		if last != strings.Contains(c[:20], "m=0") {
			t.Errorf("chunk %d: wrong m= flag in %q", i, c[:20])
		}
		if !utf8.ValidString(c) {
			t.Errorf("chunk %d is not valid UTF-8", i)
		}
	}
	if s := kittyproto.Transmit(7, []byte("x"), 1, 1); !strings.Contains(s, "m=0;") {
		t.Errorf("single chunk must end with m=0: %q", s)
	}
}

func TestDelete(t *testing.T) {
	if got := kittyproto.Delete(9); got != "\x1b_Ga=d,d=I,i=9,q=2\x1b\\" {
		t.Errorf("Delete = %q", got)
	}
}
