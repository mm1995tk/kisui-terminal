// Package view は、画面に出すものの形を持つ。
//
// 画面のデータは、機能ごとではなく形ごとに分ける。形は 4 つ：行の並び（Text）、入れ子の項目（Tree）、項目の並び
// （List）、2 つに分けた場所（Split）。上下に付く 1 行の帯（見出し・状態行）は Bar、画面に重ねて出すものは、中身を
// これらの形で持つ Popup。
// UI（tui と、GUI に渡す口）は形を描くだけで、何の機能かは知らなくてよい。形を足すと、View で場合を分けて
// いる所の全部が golangci-lint（gochecksumtype）で止まる。
//
// 決まりは次の 3 つ。
//
//   - 文言は訳した後の文字列で、制御文字は見える印に替えてある（本文の Text の行だけは元の文字のまま。位置を
//     rune で数えるため）。UI はそのまま出してよい。
//   - 色はテーマの上の名前（style.Style）。
//   - Span.Link が ActionPrefix で始まるものは、押せる印。その後ろは操作の名前（core の Press で始まる定数）で、
//     UI は押されたら、その名前の操作を呼ぶ。
package view

import (
	"sort"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// ActionPrefix は、押せる印の Span.Link の始まり。
const ActionPrefix = "shj:"

// View は画面の 1 つの部分。
//
//sumtype:decl
type View interface{ isView() }

func (Text) isView()  {}
func (Tree) isView()  {}
func (List) isView()  {}
func (Split) isView() {}

// Text は行の並び：エディタの本文、差分の片側、Markdown のプレビュー、画像、最初の画面、ポップアップの文章。
type Text struct {
	ID    string          // 何の文章か（ファイルのパスなど）。UI がスクロールの位置を覚えるのに使う
	Head  Bar             // 上の見出しの行
	View  style.Viewport  // 見えている範囲。Total は全部の行の数、Top は一番上に見えている行
	From  int             // Lines の先頭の行。見えている分だけのときは View.Top と同じ
	Lines []textline.Line // From からの行

	Edit   *Edit   // 本文（行番号・カーソル・選択がある）のとき。読むだけの文章では nil
	Side   Side    // 差分のどちら側か
	Dim    bool    // 全体を灰色に落とす（差分で、HEAD が remote とずれているときの HEAD 側）
	Images []Image // 行の上に置く画像。Row の小さい順で、重ならない
	Bar    *Scroll // 右端のスクロールバー。nil なら出さない
	Start  *Start  // ファイルを開く前の画面のとき、その中身。Lines は、これを行に並べたもの
}

// Start は、ファイルを開く前の画面：名前と、始めるときに使うキー。
type Start struct {
	Title string
	Keys  []Hint
}

// Edit は、本文の Text が文字のほかに持つもの。
type Edit struct {
	CurLine    int          // カーソルのある行（バッファの行番号）。行の強調と相対行番号の基準
	Lit        bool         // CurLine を明るくする（差分で、カーソルの無い側は明るくしない）
	Cursors    []buffer.Pos // 描くカーソル。先頭が主のカーソル
	Selections []Range      // Cursors と同じ並び。選択が無いカーソルは空の範囲
	Cursor     style.Style  // カーソルの色（モードで変わる）
	Focused    bool         // キーを受けている。カーソルはこのときだけ描く
	Relative   bool         // 行番号を CurLine からの差で出す
	Numbers    int          // 行番号の一番大きい数（行番号の幅を決める）
	TabWidth   int          // タブの幅（桁）
	Found      []Found      // 検索に合った所。上から、左からの順
}

// Range は [Start, End) の範囲。
type Range struct {
	Start buffer.Pos
	End   buffer.Pos
}

// Found は検索に合った所：行 Row の、rune の範囲 Cols。Now は、今いる一致（ほかと別の色にする）。
type Found struct {
	Row  int
	Cols textline.Cols
	Now  bool
}

// Style は f の地の色。
func (f Found) Style() style.Style {
	if f.Now {
		return style.StyleMatchNow
	}
	return style.StyleMatch
}

// FoundOn は、差分の側 side の文章の行 l にある、検索に合った所を返す。1 つにまとめた差分の消えた行は、
// 検索している文章の行ではないので、何も無い。
func (e *Edit) FoundOn(l textline.Line, side Side) []Found {
	if l.Blank || l.Note != "" || side == SideUnified && l.HasMark(style.MarkDeleted) {
		return nil
	}
	from := sort.Search(len(e.Found), func(i int) bool { return e.Found[i].Row >= l.No })
	to := sort.Search(len(e.Found), func(i int) bool { return e.Found[i].Row > l.No })
	return e.Found[from:to]
}

// SpansOn は、差分の側 side の文章の行 l の文字を、検索に合った所だけ、その地の上で読める色にして返す。
func (e *Edit) SpansOn(l textline.Line, side Side) []style.Span {
	found := e.FoundOn(l, side)
	if len(found) == 0 {
		return l.Spans
	}
	var out []style.Span
	at := 0
	for _, s := range l.Spans {
		rest := []rune(s.Text)
		for len(rest) > 0 {
			for len(found) > 0 && found[0].Cols.End <= at {
				found = found[1:]
			}
			part, n := s, len(rest)
			switch {
			case len(found) == 0:
			case at < found[0].Cols.Start:
				n = min(n, found[0].Cols.Start-at)
			default:
				n = min(n, found[0].Cols.End-at)
				part.Style = style.StyleStrong
			}
			part.Text = string(rest[:n])
			out = append(out, part)
			at, rest = at+n, rest[n:]
		}
	}
	return out
}

// Side は差分の側。
type Side string

const (
	SideNone    Side = ""        // 差分ではない
	SideOld     Side = "old"     // 左右に分けた差分の左（変更前）
	SideNew     Side = "new"     // 左右に分けた差分の右（変更後）
	SideUnified Side = "unified" // 1 つにまとめた差分
)

// Image は行の上に置く画像。表示行 [Row, Row+Rows) を使う。
type Image struct {
	Row  int
	Rows int
	Col  int    // 左に空ける桁
	Blob string // 画像の実体の名前（scene.Images.Named）
	W, H int    // 画像の大きさ（px）
}

// Scroll は右端のスクロールバー。
type Scroll struct {
	Total int // 全部の表示行の数
	Top   int // 見えている先頭の表示行
	Rows  int // 見えている行数
	Marks []Stripe
	Dim   bool // 変更の印を灰色にする
}

// Stripe は変更のある表示行の範囲 [Start, End)。Kind は MarkAdded（追加だけ）、MarkDeleted（削除だけ）、
// MarkModified（両方）のどれか。
type Stripe struct {
	Start int
	End   int
	Kind  style.MarkKind
}

// Tree は入れ子の項目：ファイルツリー、変更したファイルの一覧。
type Tree struct {
	ID      string
	Head    Bar
	Nodes   []Node // 見えている分（全部を頼まれたときは全部）
	Top     int    // Nodes の先頭が、開いている項目の全部の中の何番目か
	Total   int    // 開いている項目の全部の数
	Focused bool   // キーを受けている
	Guides  bool   // 入れ子の線を引き、開閉の無い項目も、開閉の印の幅を空ける
	Glyphs  bool   // 開閉の印に、アイコンのフォント（Nerd Font）の字を使う
	Give    Give   // 名前を縮めても入りきらない行で、右端のもの（Node.Right）をどうするか
	Empty   string // 項目が無いときの文言
}

// Fold は Node の開閉。
type Fold string

const (
	FoldNone   Fold = "" // 中に入れるものが無い
	FoldOpen   Fold = "open"
	FoldClosed Fold = "closed"
)

// Node は Tree の 1 項目。
type Node struct {
	Depth    int
	Fold     Fold
	Mark     style.Span   // 一番左の印（見たファイルの ✓）
	Icon     style.Span   // 名前の前のアイコンか、状態の字。後ろの空白も含む
	Label    style.Span   // 名前。色が無ければ、行の状態（Selected・Current）で決まる
	Right    []style.Span // 右端に寄せるもの（git の状態、増減の行数）
	Selected bool
	Current  bool // エディタで開いている
	// ID は、メニューを開ける木（ファイルツリー）で、項目を見分ける名前（根からのパス。JSON で行き来しても変わらない）。
	// 上の項目が増減して行の番号が変わっても、同じ項目なら同じ。メニューの無い木では空。
	ID string
}

// Border は Split の境目の名前。UI はこの名前ごとに、利用者が動かした位置を覚える。
type Border string

const (
	BorderSide    Border = "side"    // サイドバーと編集の場所の間（左右）
	BorderTree    Border = "tree"    // ファイルツリーと変更の一覧の間（上下）
	BorderPanes   Border = "panes"   // 2 つに分けた編集の区画の間（左右）
	BorderPreview Border = "preview" // 本文とプレビューの間（左右）
	BorderDiff    Border = "diff"    // 差分の左右の間（左右）
	BorderSearch  Border = "search"  // 検索に合った行と、そのファイルの間（左右）。動かせない
)

// Down reports whether b は上下に分ける境目か（そうでなければ左右）。
func (b Border) Down() bool { return b == BorderTree }

// Split は 2 つに分けた場所。
type Split struct {
	Head   Bar
	Border Border
	First  View // 左か上
	Second View // 右か下
	Active int  // 今いる側（0 が First、1 が Second）
}

// Bar は 1 行の帯：見出し、状態行、差分モードの上と下の行。
//
// 幅が足りないときは、次の順に減らす。Give のとおりに Right を減らす。Left の先頭が押せる印で、隣に 8 桁残らないなら、
// その印を出さない。Short があれば、Left の代わりに Short を出す。Tail を切る。Shrink が指すものを「…」を付けて縮める。
// 最後に Left を後ろから切る。
type Bar struct {
	Left   []style.Span
	Short  []style.Span // Left と Right が入りきらないときに、Left の代わりに出すもの。無ければ空
	Tail   []style.Span // Left の後に続けるもの
	Right  []style.Span // 右端に寄せるもの
	Bg     style.Style  // 地の色
	Shrink int          // 先に縮める Left の位置。-1 なら無い
	Give   Give         // 入りきらないときの Right の減らし方
	Keys   []Hint       // Right がキーの案内なら、それと同じもの
	Choice *Choice      // Right が切り替えのボタンなら、それと同じもの
}

// Choice は、名前を並べて 1 つを選ぶボタン（差分の split と unified）。
type Choice struct {
	Names []string
	On    int    // 選んでいるもの
	Press string // 押すと、次のものに替わる操作の名前
}

// Give は、入りきらないときの、右端のもの（Right）の減らし方。
type Give string

const (
	GiveNone Give = ""     // 減らさない（Left だけを減らす）
	GiveCut  Give = "cut"  // Left の Shrink のほかが入るように、後ろから切る
	GiveHide Give = "hide" // 出さない
)

// Empty は、出すものの無い帯か。
func (b Bar) Empty() bool { return b.Bg == "" }

// NoBar は出すものの無い帯。
func NoBar() Bar { return Row("") }

// Caption は、色 bg の帯に s だけを出すもの。入りきらなければ「…」を付けて縮める。
func Caption(bg style.Style, s style.Span) Bar {
	b := Row(bg, s)
	b.Shrink = 0
	return b
}

// Row は、色 bg の帯に left を並べたもの。
func Row(bg style.Style, left ...style.Span) Bar {
	return Bar{Left: left, Short: nil, Tail: nil, Right: nil, Bg: bg, Shrink: -1, Give: GiveNone, Keys: nil, Choice: nil}
}

// Screen は画面の全体。重ねて出すもの（Popup）と、下のターミナルのパネルは入らない。
type Screen struct {
	Head []Bar // 上の帯（差分モードの、比べているもの）
	Side View  // サイドバー。無ければ nil
	Main View  // 編集の場所
	Foot []Bar // 下の帯。最後が状態行
}

// Say は、色 st の文字列。
func Say(text string, st style.Style) style.Span {
	return style.Span{
		Text:      text,
		Style:     st,
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}
}

// Loud は、色 st の太字の文字列。
func Loud(text string, st style.Style) style.Span {
	s := Say(text, st)
	s.Bold = true
	return s
}

// On は s を地の色 bg にしたもの。
func On(s style.Span, bg style.Style) style.Span {
	s.Bg = bg
	return s
}

// Button は、押すと action の操作をする s。
func Button(s style.Span, action string) style.Span {
	s.Link = ActionPrefix + action
	return s
}
