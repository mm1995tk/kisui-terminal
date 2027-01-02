package view

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"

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
	About  *About // 項目が何を指すか。ファイルや操作を指すものでなければ nil
}

// About は、項目の指すもの。Label と Detail は、これを 1 行の文にしたもの。
type About struct {
	Path  string // ファイル
	Line  int    // その行（1 から）。無ければ 0
	Kind  string // 記号の種類の短い名前（補完の Item.Kind と同じ）
	Grave Grave  // 診断の重さ
	Lead  int    // Label の先頭の、場所（フォルダか、ファイルと行）を言う文字の数（rune）
	In    string // 名前に添える所：フォルダ、囲んでいる型、行の中身
	Keys  bool   // Detail が、その操作のキー
	Code  bool   // Label がコード（ヤンクした文章）。Path と Line は、それを取った所
	When  string // いつのものか
}

// Grave は診断の重さ。
type Grave string

const (
	GraveNone    Grave = "" // 診断ではない
	GraveError   Grave = "error"
	GraveWarning Grave = "warning"
	GraveInfo    Grave = "info"
	GraveHint    Grave = "hint"
)

// AboutFile は、フォルダ in の中のファイル path を指す項目のもの。
func AboutFile(path, in string) *About {
	a := About{Path: path, Line: 0, Kind: "", Grave: GraveNone, Lead: 0, In: in, Keys: false, Code: false, When: ""}
	return &a
}

// AboutKeys は、Detail がキーの、操作の項目のもの。
func AboutKeys() *About {
	a := About{Path: "", Line: 0, Kind: "", Grave: GraveNone, Lead: 0, In: "", Keys: true, Code: false, When: ""}
	return &a
}

// Toggle は、切り替える項目の状態。
type Toggle string

const (
	ToggleNone Toggle = "" // 切り替える項目ではない
	ToggleOn   Toggle = "on"
	ToggleOff  Toggle = "off"
)
