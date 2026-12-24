package style

// Line は表示する 1 行。ほかの欄が要る行（エディタの行、ホバーの行）は、使う側が自分の型を持つ。
type Line struct {
	No    int // 行の番号（0 始まり）。何の番号かは、行を作る側が決める
	Spans []Span
}

// Span は同じスタイルで描く文字列の区間。
type Span struct {
	Text      string
	Style     Style // 文字の色。空はテーマの標準の文字色
	Bg        Style // 背景の色（Style の色をそのまま背景に使う）。空は行の背景
	Bold      bool
	Italic    bool
	Underline bool
	Strike    bool
	Link      string // リンク（ホバー）。クリックで開く URL
}

// Mark は行番号の横の印。
type Mark struct {
	Kind  MarkKind
	Style Style
}

// MarkKind は印の種類。
type MarkKind string

const (
	MarkNone     MarkKind = "" // 印が無い
	MarkAdded    MarkKind = "added"
	MarkModified MarkKind = "modified"
	MarkDeleted  MarkKind = "deleted"
	MarkDiag     MarkKind = "diag"
	MarkThread   MarkKind = "thread" // レビューのコメントが付いている。行番号の左に ● を出す
	MarkNote     MarkKind = "note"   // 後で見ての印（shj mark）。行番号の左に StyleMark の ◆ を出す
)

// Viewport は見えている範囲。
type Viewport struct {
	Top   int // 先頭の行
	Rows  int // 見える行数
	Cols  int // 見える桁数
	Left  int // 横スクロール量（桁）
	Total int // 全部の行の数
}
