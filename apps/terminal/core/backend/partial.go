package backend

import (
	"bytes"
	"slices"
)

// maxPartial は、途中のシーケンスとして覚えておく長さ。coneko-term が OSC・DCS・APC の中身として読む長さの上限と同じ。
const maxPartial = 2 << 20

// partialSeq は出力の流れから、始まったがまだ終わっていないエスケープシーケンスのバイト列を覚える。
//
// 画面の状態の書き出し（coneko-term の serialize）に、途中まで届いたシーケンスは入らない。書き出しだけを渡すと、受け取った側は
// 続きをふつうの字として読み、画像（APC）のデータなどが画面に字で出る。書き出しのあとに bytes を足すと、続きがつながる。
// シーケンスの区切り方は coneko-term の vt/parser.rs に合わせる。
type partialSeq struct {
	state partialState
	osc   bool   // string の中身が OSC（BEL でも終わる）
	buf   []byte // ESC からのバイト列。maxPartial を超えたら skipRest
}

type partialState int

const (
	partialNone     partialState = iota // シーケンスの外
	partialEscape                       // ESC のあと（CSI でも文字列でもないもの）
	partialCSI                          // CSI の中
	partialString                       // OSC・DCS・APC・SOS・PM の中
	partialTooLong                      // partialString のうち、maxPartial を超えたもの
	partialStringST                     // partialString・partialTooLong の中の ESC のあと
)

// skipRest は、覚えきれない長さの文字列の代わりに渡すもの（SOS）。受け取った側は、文字列の終わりまで読み捨てる。
const skipRest = "\x1bX"

func (s *partialSeq) feed(b []byte) {
	for len(b) > 0 {
		if s.state == partialNone {
			i := bytes.IndexByte(b, 0x1b)
			if i < 0 {
				return
			}
			s.begin()
			b = b[i+1:]
			continue
		}
		if s.state == partialString || s.state == partialTooLong {
			n := bytes.IndexFunc(b, s.endsString)
			if n < 0 {
				n = len(b)
			}
			s.keep(b[:n])
			if b = b[n:]; len(b) == 0 {
				return
			}
			if b[0] == 0x1b {
				s.state = partialStringST
			} else {
				s.end()
			}
			b = b[1:]
			continue
		}
		s.step(b[0])
		b = b[1:]
	}
}

// endsString は、文字列の中身がそこで終わる（かもしれない）文字か。
func (s *partialSeq) endsString(r rune) bool {
	return r == 0x1b || r == 0x18 || r == 0x1a || r == 0x07 && s.osc
}

// step は、シーケンスの中（長い文字列の中身のほか）の 1 バイトを読む。
func (s *partialSeq) step(c byte) {
	if s.state == partialStringST {
		// ESC で文字列は終わる。\ なら ST、ほかは新しいシーケンスの 1 文字目
		if c == '\\' {
			s.end()
			return
		}
		s.begin()
	}
	switch {
	case c == 0x1b:
		s.begin()
	case c == 0x18 || c == 0x1a || c >= 0x80: // CAN・SUB と、字の始まりは、シーケンスを取り消す
		s.end()
	case c < 0x20 || c == 0x7f: // 途中の制御文字は、その場で実行されている（書き出しに入っている）
	case s.state == partialCSI:
		s.buf = append(s.buf, c)
		if c >= 0x40 {
			s.end()
		}
	case len(s.buf) == 1 && (c == ']' || c == 'P' || c == '_' || c == 'X' || c == '^'):
		s.state, s.osc = partialString, c == ']'
		s.buf = append(s.buf, c)
	case len(s.buf) == 1 && c == '[':
		s.state = partialCSI
		s.buf = append(s.buf, c)
	case c < 0x30: // 中間の文字
		s.buf = append(s.buf, c)
	default:
		s.end()
	}
	// 引数がどれだけ長くても、覚える量は限る（coneko-term も、長すぎる引数は捨てる）
	if s.state != partialString && len(s.buf) > maxPartial {
		s.end()
	}
}

func (s *partialSeq) begin() { s.state, s.buf = partialEscape, append(s.buf[:0], 0x1b) }

func (s *partialSeq) end() {
	s.state, s.buf = partialNone, s.buf[:0]
	if cap(s.buf) > 64<<10 {
		s.buf = nil
	}
}

// keep は文字列の中身を覚える。
func (s *partialSeq) keep(b []byte) {
	if s.state == partialTooLong {
		return
	}
	if len(s.buf)+len(b) > maxPartial {
		s.state, s.buf = partialTooLong, []byte(skipRest)
		return
	}
	s.buf = append(s.buf, b...)
}

// bytes は、途中のシーケンスの、ここまでのバイト列。途中でなければ空。次の feed まで使える。
func (s *partialSeq) bytes() []byte {
	if s.state == partialStringST {
		return append(slices.Clip(s.buf), 0x1b)
	}
	return s.buf
}
