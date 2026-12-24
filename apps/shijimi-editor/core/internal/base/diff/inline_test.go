package diff

import (
	"reflect"
	"strings"
	"testing"
)

func TestInline(t *testing.T) {
	tests := []struct {
		name     string
		old, cur string
		wantOld  []Span
		wantCur  []Span
		wantOK   bool
	}{
		{name: "inserted", old: "func Load(root string) *Config {", cur: "func Load(root string, poipoi int) *Config {",
			wantOld: nil, wantCur: []Span{{Start: 21, End: 33}}, wantOK: true},
		{name: "replaced", old: `ListenHost: "127.0.0.1"`, cur: `ListenHost: "0.0.0.0"`,
			wantOld: []Span{{Start: 13, End: 16}, {Start: 21, End: 22}}, wantCur: []Span{{Start: 13, End: 14}, {Start: 19, End: 20}}, wantOK: true},
		{name: "deleted", old: "a, b, c", cur: "a, c",
			wantOld: []Span{{Start: 3, End: 6}}, wantCur: nil, wantOK: true},
		{name: "same", old: "abc", cur: "abc", wantOld: nil, wantCur: nil, wantOK: true},
		{name: "unrelated", old: "return nil", cur: "x := 42 // ok", wantOld: nil, wantCur: nil, wantOK: false},
		{name: "one side empty", old: "", cur: "abc", wantOld: nil, wantCur: nil, wantOK: false},
		{name: "multibyte", old: "名前を変える", cur: "名前を直す",
			wantOld: []Span{{Start: 3, End: 6}}, wantCur: []Span{{Start: 3, End: 5}}, wantOK: true},
		// two changes 1 rune apart are drawn as one
		{name: "joined", old: "abcdef", cur: "aXcYef", wantOld: []Span{{Start: 1, End: 4}}, wantCur: []Span{{Start: 1, End: 4}}, wantOK: true},
		// changes far apart stay separate
		{name: "apart", old: "a long line here", cur: "A long line herE", wantOld: []Span{{Start: 0, End: 1}, {Start: 15, End: 16}}, wantCur: []Span{{Start: 0, End: 1}, {Start: 15, End: 16}}, wantOK: true},
	}
	for _, tt := range tests {
		o, c, ok := Inline(tt.old, tt.cur)
		if ok != tt.wantOK || !reflect.DeepEqual(o, tt.wantOld) || !reflect.DeepEqual(c, tt.wantCur) {
			t.Errorf("%s: Inline(%q, %q) = %v, %v, %v; want %v, %v, %v", tt.name, tt.old, tt.cur, o, c, ok, tt.wantOld, tt.wantCur, tt.wantOK)
		}
	}
}

func TestInlineLongLines(t *testing.T) {
	long := strings.Repeat("x", MaxInlineRunes+1)
	if _, _, ok := Inline(long, long+"y"); ok {
		t.Errorf("lines over MaxInlineRunes were compared")
	}
	ok := strings.Repeat("x", MaxInlineRunes)
	if _, c, found := Inline(ok[1:], ok); !found || len(c) != 1 {
		t.Errorf("a line of MaxInlineRunes runes was not compared: %v %v", c, found)
	}
}

func TestInlineHalfCommon(t *testing.T) {
	// 4 of 8 runes common: related
	if _, _, ok := Inline("abcd", "abcdWXYZ"); !ok {
		t.Errorf("half common was treated as unrelated")
	}
	// 3 of 8 runes common: unrelated
	if _, _, ok := Inline("abc", "abcVWXYZ"); ok {
		t.Errorf("less than half common was treated as related")
	}
}

func TestSharedRunes(t *testing.T) {
	if got := sharedRunes([]rune("aabc"), []rune("abca")); got != 4 {
		t.Errorf("same runes: %d", got)
	}
	if got := sharedRunes([]rune("aaa"), []rune("ab")); got != 1 {
		t.Errorf("repeats: %d", got)
	}
}
