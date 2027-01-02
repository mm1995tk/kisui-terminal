package outscan

import "strings"

// Modes は出力の流れから、送り方に関わるモード（DECSET / DECRST の 1 と 2004）だけを拾う。画面は作らない。
// 引き継ぎのあとは、受け取った画面の状態の書き出し（モードを立てる列を含む）を読ませて戻す。
type Modes struct {
	state  int // 0 通常, 1 ESC の次, 2 CSI の中
	priv   bool
	bad    bool
	params []byte

	bracketedPaste bool // ?2004
	appCursor      bool // ?1（DECCKM）
}

// maxModeParams は CSI の引数として覚える長さ。これより長い列は見ない。
const maxModeParams = 64

// BracketedPaste は、プログラムが貼り付けを囲む列（?2004）を頼んでいるか。
func (s *Modes) BracketedPaste() bool { return s.bracketedPaste }

// AppCursor は、カーソルキーのアプリケーションモード（?1）か。
func (s *Modes) AppCursor() bool { return s.appCursor }

// Feed は、出力の続き b を読む。
func (s *Modes) Feed(b []byte) {
	for _, c := range b {
		switch s.state {
		case 0:
			if c == 0x1b {
				s.state = 1
			}
		case 1:
			switch c {
			case '[':
				s.state, s.priv, s.bad, s.params = 2, false, false, s.params[:0]
			case 'c': // RIS（全部を始めの状態に）
				s.bracketedPaste, s.appCursor = false, false
				s.state = 0
			case 0x1b:
			default:
				s.state = 0
			}
		case 2:
			switch {
			case c == '?' && len(s.params) == 0 && !s.priv && !s.bad:
				s.priv = true
			case c >= '0' && c <= '9' || c == ';':
				if len(s.params) < maxModeParams {
					s.params = append(s.params, c)
				} else {
					s.bad = true
				}
			case c >= 0x20 && c <= 0x3f: // ほかの引数・中間の文字（"\x1b[>1u" など）
				s.bad = true
			case c >= 0x40 && c <= 0x7e:
				if s.priv && !s.bad && (c == 'h' || c == 'l') {
					s.set(c == 'h')
				}
				s.state = 0
			case c == 0x1b:
				s.state = 1
			case c == 0x18 || c == 0x1a: // CAN・SUB は列を取り消す
				s.state = 0
			}
		}
	}
}

func (s *Modes) set(on bool) {
	for p := range strings.SplitSeq(string(s.params), ";") {
		switch p {
		case "1":
			s.appCursor = on
		case "2004":
			s.bracketedPaste = on
		}
	}
}
