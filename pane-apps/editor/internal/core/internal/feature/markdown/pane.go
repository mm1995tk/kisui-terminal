package markdown

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"

// PreviewInfo は Markdown プレビューの Pane（core.Pane。Kind が KindPreview）の中身。
//
// プレビューは文書を Pane の幅（Viewport.Cols）で折り返して作った「表示行」を上から並べたもので、Lines は
// そのうち見えている分（Top から Viewport.Rows 行まで）だけ。Lines の No は文書の中の表示行の番号で、バッファの
// 行番号ではない。画像（ローカルの画像と mermaid の図）は Lines に埋め込まず、場所だけ Images で指す。
// 実体は ImageRef.Blob で引く（scene.Images.Named）。
type PreviewInfo struct {
	Top    int            // Lines[0] の表示行
	Rows   int            // 表示行の全部の数
	Lines  []style.Line   // 見えている行だけ
	Images []PreviewImage // 画像の場所。Row の小さい順で、重ならない
}

// PreviewImage はプレビューの中の画像 1 つ。表示行 [Row, Row+Rows) を使う。この範囲の Lines は空の行。
// 画像を作れていないとき（読み込み中・失敗）は画像ではなく説明の文字の行になり、ここには入らない。
type PreviewImage struct {
	Row   int
	Rows  int
	Col   int // 左に空ける桁（引用の中の画像）。この桁の分は Lines の文字が見える
	Image ImageRef
}

// ImageRef はプレビューの中の画像の参照。
type ImageRef struct {
	Blob   string
	Width  int
	Height int
}
