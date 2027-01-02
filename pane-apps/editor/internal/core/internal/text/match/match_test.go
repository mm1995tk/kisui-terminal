package match_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
)

func cond(text string) match.Cond {
	return match.Cond{Text: text, Case: false, Word: false, Regex: false}
}

func text(s string) *buffer.Buffer {
	b := buffer.New()
	b.Insert(s)
	b.SetCursor(0, 0, false)
	return b
}

// A text is found rune by rune where its regular expression finds it.
func TestATextIsFoundWhereItsRegularExpressionIs(t *testing.T) {
	lines := []string{
		"", "retry", "Retry retries reTRY_1 xretry", "aaaa", "a.b a+b", "設定を読み、設定ファイルを開く", "ＡＢＣ ａｂｃ", "Straße STRASSE ſtop Stop",
		"K k \u212a", "é É e\u0301", "か\u3099が", "🦐shijimi🦐", "tab\tand  spaces ",
	}
	for _, q := range []string{"retry", "a", "aa", "A.B", "+", "設定", "ａ", "s", "ST", "k", "É", "か", "\u3099", "🦐", "\t", " ", "x"} {
		for i := range 4 {
			c := match.Cond{Text: q, Case: i&1 != 0, Word: i&2 != 0, Regex: false}
			re, err := c.Compile()
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range lines {
				var got, want []string
				for _, h := range match.New(c).Hits(text(line)) {
					got = append(got, fmt.Sprint(h.Start, h.End))
				}
				for _, at := range re.FindAllStringIndex(line, -1) {
					if !c.Word || match.Bounded(line, at[0], at[1]) {
						start := utf8.RuneCountInString(line[:at[0]])
						want = append(want, fmt.Sprint(start, start+utf8.RuneCountInString(line[at[0]:at[1]])))
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%+v in %q: %v, its regular expression %v", c, line, got, want)
				}
			}
		}
	}
}

func TestHits(t *testing.T) {
	b := text("one two\n\nTwo 日本 two\n")
	hit := func(row, start, end int) match.Hit { return match.Hit{Row: row, Start: start, End: end} }
	for _, c := range []struct {
		what string
		cond match.Cond
		want []match.Hit
	}{
		{what: "a text", cond: cond("two"), want: []match.Hit{hit(0, 4, 7), hit(2, 0, 3), hit(2, 7, 10)}},
		{what: "its case", cond: match.Cond{Text: "two", Case: true, Word: false, Regex: false}, want: []match.Hit{hit(0, 4, 7), hit(2, 7, 10)}},
		{what: "a regular expression", cond: match.Cond{Text: "t.o$", Case: false, Word: false, Regex: true}, want: []match.Hit{hit(0, 4, 7), hit(2, 7, 10)}},
		{what: "one after wide characters", cond: match.Cond{Text: "本 .", Case: false, Word: false, Regex: true}, want: []match.Hit{hit(2, 5, 8)}},
		{what: "one that matches nothing too", cond: match.Cond{Text: "x*", Case: false, Word: false, Regex: true}, want: nil},
		{what: "nothing typed", cond: cond(""), want: nil},
	} {
		if got := match.New(c.cond).Hits(b); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
	if s := match.New(match.Cond{Text: "(", Case: false, Word: false, Regex: true}); s.Err == nil || s.Hits(b) != nil {
		t.Errorf("a bad regular expression: %v, %v", s.Err, s.Hits(b))
	}
}

func TestNextGoesRound(t *testing.T) {
	b := text("ab\nab\nab")
	s := match.New(cond("ab"))
	for _, c := range []struct {
		row, col int
		backward bool
		want     int
	}{
		{row: 0, col: 0, backward: false, want: 0},
		{row: 0, col: 1, backward: false, want: 1},
		{row: 2, col: 1, backward: false, want: 0},
		{row: 1, col: 0, backward: true, want: 0},
		{row: 0, col: 0, backward: true, want: 2},
	} {
		if got := s.Next(b, buffer.Pos{Row: c.row, Col: c.col}, c.backward); got != c.want {
			t.Errorf("from %d:%d, backward %v: match %d, want %d", c.row, c.col, c.backward, got, c.want)
		}
	}
	if got := match.New(cond("x")).Next(b, b.Cur, false); got != -1 {
		t.Errorf("nothing matches: %d", got)
	}
	if got := s.On(b, 1, 2); len(got) != 1 || got[0].Row != 1 {
		t.Errorf("on the second line: %v", got)
	}
}

// What was found is of the text as it is now, also when another one is shown.
func TestHitsFollowTheText(t *testing.T) {
	b, other := text("ab ab"), text("ab")
	s := match.New(cond("ab"))
	count := func() string { return fmt.Sprint(len(s.Hits(b)), len(s.Hits(other))) }
	if got := count(); got != "2 1" {
		t.Errorf("at first %s", got)
	}
	b.Insert("ab ")
	if got := count(); got != "3 1" {
		t.Errorf("after an edit %s", got)
	}
}

func TestSelected(t *testing.T) {
	b := text("ab ab")
	s := match.New(cond("ab"))
	if got := s.Selected(b); got != -1 {
		t.Errorf("nothing is selected: %d", got)
	}
	for i, h := range s.Hits(b) {
		b.SelectRange(h.From(), h.To())
		if got := s.Selected(b); got != i {
			t.Errorf("match %d is selected: %d", i, got)
		}
	}
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 4})
	if got := s.Selected(b); got != -1 {
		t.Errorf("a part of a match is selected: %d", got)
	}
}

// A search looks through the largest file at each key.
func BenchmarkHits(b *testing.B) {
	buf := text(strings.Repeat("func load(path string, retry int) (Config, error) { // 設定を読む\n", 100_000))
	for _, c := range []match.Cond{cond("retry"), cond("設定"), {Text: "ret.y", Case: false, Word: false, Regex: true}} {
		b.Run(c.Text, func(b *testing.B) {
			for b.Loop() {
				if n := len(match.New(c).Hits(buf)); n != 100_000 {
					b.Fatal(n)
				}
			}
		})
	}
}

// A file of one line (a minified script) is looked through once, however many matches it
// has: counting each from the start of the line took minutes here.
func TestRegexInALongLineIsQuick(t *testing.T) {
	const n = 300_000
	b := text(strings.Repeat("あb", n/2))
	start := time.Now()
	hits := match.New(match.Cond{Text: ".", Case: false, Word: false, Regex: true}).Hits(b)
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if last := (match.Hit{Row: 0, Start: n - 1, End: n}); len(hits) != n || hits[n-1] != last {
		t.Errorf("%d matches, the last %+v", len(hits), hits[len(hits)-1])
	}
}
