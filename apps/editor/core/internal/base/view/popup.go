package view

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/textline"
)

// PopupName は Popup の種類。UI は枠・余白・置き方をこれで選んでよい。中身は Body の形だけで描ける。
type PopupName string

const (
	PopupFind       PopupName = "find"       // ファイル内の検索の箱（/・?・Ctrl+F）
	PopupPoint      PopupName = "point"      // 指差し（shj point）とツアーの吹き出し
	PopupCompletion PopupName = "completion" // 補完の候補
	PopupHover      PopupName = "hover"      // ホバー
	PopupSignature  PopupName = "signature"  // 引数の案内
	PopupCard       PopupName = "card"       // レビューのコメント
	PopupComposer   PopupName = "composer"   // レビューのコメントの入力
	PopupMenu       PopupName = "menu"       // Space の木の案内
	PopupPalette    PopupName = "palette"    // パレット
	PopupSearch     PopupName = "search"     // フォルダの検索と置換
	PopupContext    PopupName = "context"    // エージェントに渡す文章の確認
	PopupProposal   PopupName = "proposal"   // エージェントの変更の提案
	PopupKeys       PopupName = "keys"       // 場所ごとのキーの一覧（?）
	PopupTrust      PopupName = "trust"      // フォルダを信頼するか
	PopupCmdline    PopupName = "cmdline"    // 下の入力行（"s" と行番号）
	PopupConfirm    PopupName = "confirm"    // 状態行での確認。問いの文は状態行（Screen.Foot）が出し、答えの並びをここに持つ
)

// Popup は画面に重ねて出すもの。Title・Fields・Body・Hint の順に、上から並べる。
type Popup struct {
	Name   PopupName
	At     Anchor
	Title  string
	Fields []Field // 入力欄
	Body   []View
	Hint   string // 下の案内（使えるキーなど）
}

// Anchor は Popup を出す場所。
//
//sumtype:decl
type Anchor interface{ isAnchor() }

func (AtText) isAnchor()  {}
func (AtPlace) isAnchor() {}

// AtText は文章の中の場所：Text.ID が ID の文章の、表示行 Row から Rows 行。
type AtText struct {
	ID    string
	Row   int  // 最初の行。Text.View.Top と同じ数え方
	Rows  int  // 行の数。1 文字を指すときは 1
	Col   int  // 文字の左端の桁（行番号を除き、横スクロールの前）
	Above bool // 上に出す（入らなければ下）。そうでなければ下に出す（入らなければ上）
}

// AtPlace は画面の決まった場所。
type AtPlace struct{ Place Place }

// Place は画面の決まった場所の名前。
type Place string

const (
	PlaceTop    Place = "top"    // 画面の上の方の中央
	PlaceFull   Place = "full"   // 画面いっぱい
	PlaceHead   Place = "head"   // 編集の区画の上端
	PlaceMiddle Place = "middle" // 編集の区画の中央
	PlaceBottom Place = "bottom" // 編集の区画の下端
	PlaceCorner Place = "corner" // 編集の区画の右下の角
	PlaceFoot   Place = "foot"   // 状態行の所
)

// Field は入力欄。
type Field struct {
	Label       string
	Text        string
	Cursor      int             // Text の中の位置（rune）
	Placeholder string          // Text が空のときに見せる薄い文言
	Focused     bool            // キーを受けている
	Rows        int             // 高さ（行）。1 行だけの欄は 1
	Cols        int             // 幅（桁）。決まっていなければ 0
	Shown       []textline.Cols // 見えている行ごとの、Text の中の範囲。文章が短ければ Rows より少ない
}
