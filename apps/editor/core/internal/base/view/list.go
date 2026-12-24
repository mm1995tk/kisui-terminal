package view

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/style"

// List は項目の並び：補完の候補、パレット、キーの一覧、検索に合った行など。
type List struct {
	Items  []Item // 見えている分
	Active int    // 選んでいる項目の、Items の中の位置。無ければ -1
	Top    int    // Items の先頭が、全部の中の何番目か
	Total  int    // 全部の項目の数
	Flow   Flow
	Empty  string // 項目が無いときの文言
}

// Flow は List の項目の並べ方。
type Flow string

const (
	FlowRows Flow = ""     // 縦に、1 行に 1 つ
	FlowGrid Flow = "grid" // 縦に、入りきらなければ横にも
	FlowLine Flow = "line" // 1 行に横へ。入りきらない項目は出さない（切り替える項目は、途中で切ってでも出す）
)

// Item は List の 1 項目。Label と Detail で色の無いところは、項目の状態（選んでいるか）で決まる色になる。
// 地の色が StyleMatch の区間は、検索に合った文字（文字の無い区間なら、合った位置）。
type Item struct {
	Key    string       // この項目を選ぶキー
	Mark   string       // 先頭の印
	Label  []style.Span // 名前
	Detail []style.Span // 名前の後の説明
	Kind   string       // 種類の短い名前
	Group  bool         // 次のキーを待つグループ（Space の木の入れ子）
	Toggle Toggle
}

// Toggle は、切り替える項目の状態。
type Toggle string

const (
	ToggleNone Toggle = "" // 切り替える項目ではない
	ToggleOn   Toggle = "on"
	ToggleOff  Toggle = "off"
)
