package diff_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

func TestInline(t *testing.T) {
	tests := []struct {
		name     string
		old, cur string
		wantOld  []diff.Span
		wantCur  []diff.Span
		wantOK   bool
	}{
		{name: "inserted", old: "func Load(root string) *Config {", cur: "func Load(root string, poipoi int) *Config {",
			wantOld: nil, wantCur: []diff.Span{{Start: 21, End: 33}}, wantOK: true},
		{name: "replaced", old: `ListenHost: "127.0.0.1"`, cur: `ListenHost: "0.0.0.0"`,
			wantOld: []diff.Span{{Start: 13, End: 16}, {Start: 21, End: 22}}, wantCur: []diff.Span{{Start: 13, End: 14}, {Start: 19, End: 20}}, wantOK: true},
		{name: "deleted", old: "a, b, c", cur: "a, c",
			wantOld: []diff.Span{{Start: 3, End: 6}}, wantCur: nil, wantOK: true},
		{name: "same", old: "abc", cur: "abc", wantOld: nil, wantCur: nil, wantOK: true},
		{name: "unrelated", old: "return nil", cur: "x := 42 // ok", wantOld: nil, wantCur: nil, wantOK: false},
		{name: "one side empty", old: "", cur: "abc", wantOld: nil, wantCur: nil, wantOK: false},
		{name: "multibyte", old: "名前を変える", cur: "名前を直す",
			wantOld: []diff.Span{{Start: 3, End: 6}}, wantCur: []diff.Span{{Start: 3, End: 5}}, wantOK: true},
		// the same runes in another order, and one rune that the other line repeats
		{name: "moved", old: "aabc", cur: "abca", wantOld: []diff.Span{{Start: 1, End: 4}}, wantCur: []diff.Span{{Start: 1, End: 4}}, wantOK: true},
		{name: "repeated", old: "aaaa", cur: "abcd", wantOld: nil, wantCur: nil, wantOK: false},
		// two changes 1 rune apart are drawn as one
		{name: "joined", old: "abcdef", cur: "aXcYef", wantOld: []diff.Span{{Start: 1, End: 4}}, wantCur: []diff.Span{{Start: 1, End: 4}}, wantOK: true},
		// changes far apart stay separate
		{name: "apart", old: "a long line here", cur: "A long line herE", wantOld: []diff.Span{{Start: 0, End: 1}, {Start: 15, End: 16}}, wantCur: []diff.Span{{Start: 0, End: 1}, {Start: 15, End: 16}}, wantOK: true},
	}
	for _, tt := range tests {
		o, c, ok := diff.Inline(tt.old, tt.cur)
		if ok != tt.wantOK || !reflect.DeepEqual(o, tt.wantOld) || !reflect.DeepEqual(c, tt.wantCur) {
			t.Errorf("%s: Inline(%q, %q) = %v, %v, %v; want %v, %v, %v", tt.name, tt.old, tt.cur, o, c, ok, tt.wantOld, tt.wantCur, tt.wantOK)
		}
	}
}

func TestInlineLongLines(t *testing.T) {
	long := strings.Repeat("x", diff.MaxInlineRunes+1)
	if _, _, ok := diff.Inline(long, long+"y"); ok {
		t.Errorf("lines over MaxInlineRunes were compared")
	}
	ok := strings.Repeat("x", diff.MaxInlineRunes)
	if _, c, found := diff.Inline(ok[1:], ok); !found || len(c) != 1 {
		t.Errorf("a line of MaxInlineRunes runes was not compared: %v %v", c, found)
	}
}

func TestInlineHalfCommon(t *testing.T) {
	// 4 of 8 runes common: related
	if _, _, ok := diff.Inline("abcd", "abcdWXYZ"); !ok {
		t.Errorf("half common was treated as unrelated")
	}
	// 3 of 8 runes common: unrelated
	if _, _, ok := diff.Inline("abc", "abcVWXYZ"); ok {
		t.Errorf("less than half common was treated as related")
	}
}
