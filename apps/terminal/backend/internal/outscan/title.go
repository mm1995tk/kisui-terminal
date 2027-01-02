package outscan

import (
	"strings"
	"unicode/utf8"
)

// maxTitle は、タイトルの長さ（バイト）の上限。
const maxTitle = 256

// Title は出力の流れから OSC 0 / 2（タイトル）だけを拾う。画面は作らない。
type Title struct {
	state int // 0 通常, 1 ESC の次, 2 OSC の中, 3 OSC の中で ESC
	buf   []byte
}

// Feed は b を読み、タイトルが決まったら (title, true) を返す（1 度の呼びで最後のもの）。
func (o *Title) Feed(b []byte) (title string, changed bool) {
	for _, c := range b {
		switch o.state {
		case 0:
			if c == 0x1b {
				o.state = 1
			}
		case 1:
			if c == ']' {
				o.state, o.buf = 2, o.buf[:0]
			} else if c != 0x1b {
				o.state = 0
			}
		case 2:
			switch c {
			case 0x07:
				title, changed = o.end(title, changed)
			case 0x1b:
				o.state = 3
			default:
				if len(o.buf) < 4*maxTitle {
					o.buf = append(o.buf, c)
				}
			}
		case 3:
			if c == '\\' {
				title, changed = o.end(title, changed)
			} else {
				o.state = 0
			}
		}
	}
	return
}

func (o *Title) end(title string, changed bool) (string, bool) {
	o.state = 0
	s := string(o.buf)
	if rest, ok := strings.CutPrefix(s, "0;"); ok {
		s = rest
	} else if rest, ok := strings.CutPrefix(s, "2;"); ok {
		s = rest
	} else {
		return title, changed
	}
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
	for len(s) > maxTitle {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s, true
}
