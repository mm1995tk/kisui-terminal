// Package input は、ターミナルに打ち込むもの（文字・キー・cd）を、PTY に書くバイト列にする。
package input

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// 断る理由（errors.Is で見分けられる）。
var (
	ErrControl     = errors.New("the text has a control character (send keys such as esc or ctrl+c with kisui pane keys)")
	ErrTooLong     = errors.New("the text is too long")
	ErrInvalid     = errors.New("the text is not valid UTF-8")
	ErrNoKeys      = errors.New("no key to send")
	ErrTooManyKeys = errors.New("too many keys")
	ErrUnknownKey  = errors.New("unknown key")
)

// MaxText は、1 度に打てる文字の長さ（バイト）。
const MaxText = 64 << 10

// MaxKeys は、1 度に押せるキーの数。キーの間に Gap を置いても、全部を押し終えるのが
// kisui の待ち時間（panecmd.Timeout）より十分に短くなる数にする（64 個で約 3 秒）。待ち時間が先に切れると、
// kisui は失敗を返すのに serve は押し続けるため。
const MaxKeys = 64

// Gap は、続けて書くものの間に置く時間。Esc のあとにすぐ文字が来ると Alt を押した文字と取られ、
// 貼り付けた文字のすぐあとの Enter を貼り付けの一部と取るプログラムもあるので、少し空ける。
const Gap = 50 * time.Millisecond

// Text は、打ってよいと確かめた文字。
type Text struct{ s string }

// NewText は、text を打ってよいか確かめる。改行は Enter（CR）にする（貼り付けと同じ）。
func NewText(text string) (Text, error) {
	if !utf8.ValidString(text) {
		return Text{}, ErrInvalid
	}
	if len(text) > MaxText {
		return Text{}, fmt.Errorf("%w (at most %d bytes)", ErrTooLong, MaxText)
	}
	text = strings.ReplaceAll(text, "\r\n", "\n") // CRLF の改行（Windows で作ったファイルなど）も改行として受ける
	if HasControlChar(strings.NewReplacer("\n", "", "\t", "").Replace(text)) {
		return Text{}, ErrControl
	}
	return Text{s: strings.ReplaceAll(text, "\n", "\r")}, nil
}

// Chunks は、文字を打って Enter を押すバイト列を、順に返す（間に Gap を置いて書く）。paste なら、貼り付けとして囲む
// （相手のプログラムが bracketed paste を有効にしているとき。改行を含む文字が途中で実行されないように）。
func (t Text) Chunks(paste bool) [][]byte {
	enter := []byte{'\r'}
	switch {
	case t.s == "":
		return [][]byte{enter}
	case paste:
		return [][]byte{[]byte("\x1b[200~" + t.s + "\x1b[201~"), enter}
	default:
		return [][]byte{[]byte(t.s), enter}
	}
}
