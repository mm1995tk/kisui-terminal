// Package popup は、画面に重ねて出すもの（補完の候補、パレット、メニュー、確認など）の共通の形を持つ。
// 描くのは UI。
package popup

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// OverlayKind は Overlay の種類。
type OverlayKind string

const (
	OverlayCompletion OverlayKind = "completion"
	OverlaySignature  OverlayKind = "signature"
	OverlayConfirm    OverlayKind = "confirm"
	OverlayPalette    OverlayKind = "palette"
	OverlayMenu       OverlayKind = "menu"
	OverlayReviewCard OverlayKind = "reviewCard"
	OverlayTrust      OverlayKind = "trust" // whether to trust the folder (Lines explain it, Items are the answers)
	OverlayPoint      OverlayKind = "point" // 指差しの吹き出し（Title は見出し、Lines は折り返した一言、Hint は下の枠の案内）
)

// Overlay はペインの上に重ねるもの。At はペインの中の位置（無ければ中央など描く側が決める）。
type Overlay struct {
	Kind   OverlayKind
	Pane   string // 重ねる先の Pane.ID
	At     *buffer.Pos
	Title  msg.Msg
	Lines  []style.Line
	Items  []Item
	Active int // Items の選択位置

	// パレットが使う。入力欄。Title は見出し（プロンプトの文言や選ぶものの名前）、Hint は候補が無いときの案内。
	Field *Field

	// レビューカードと指差しの吹き出しが使う。Lines には見えている行だけが入り、View がその位置を表す
	// （Top は先頭の行、Rows は窓の高さ、Cols は文字の幅、Total は全体の行数）。
	View *style.Viewport
	Hint msg.Msg // 枠の下の案内
}

// ScreenPt is a screen cell. What the pointer opened hangs from one.
type ScreenPt struct{ X, Y int }

// Item は一覧の 1 行（補完の候補、パレットの項目、メニューなど）。
type Item struct {
	Label   msg.Msg
	Detail  msg.Msg
	Kind    msg.Msg
	Matched []int // Label の中で検索に合った文字の位置（rune、小さい順）
	Group   bool  // メニューの行が、次のキーを待つグループ（Space の木の入れ子）であること
}

// Field は Overlay の 1 行の入力欄（パレット）。
type Field struct {
	Prefix      string // 見出しの後ろの印。":"（文言を聞く）か ">"（探す・選ぶ）
	Text        string
	Cursor      int     // rune の位置
	Placeholder msg.Msg // Text が空のときに見せる薄い文言
}
