// Package screen は「画面に何を出すか」のデータ型だけを持つ（設計書 docs/design/gui-protocol.md の 1 章）。
//
// 中身（core）が作り、TUI の描画が読む。標準ライブラリと msg（キーと値）以外に依存しない。
// 色は RGB ではなくテーマ上の名前（Style）で持ち、名前 → 色の対応は Palette が表す。
// 位置は画面全体の座標ではなく「ペインの中の行と桁」で持つ。文言はキーと値の msg.Msg で持ち、訳すのは UI（TUI は描くとき）。
package screen

import "github.com/mm1995tk/shijimi-editor/core/msg"

// PaneKind は Pane の中身の種類。
type PaneKind string

const (
	KindText    PaneKind = "text"
	KindImage   PaneKind = "image"
	KindDiff    PaneKind = "diff"
	KindPreview PaneKind = "preview"
	KindWelcome PaneKind = "welcome"
)

// Pane はエディタの 1 つの区画。差分は左右の Pane を 2 つ返す。
type Pane struct {
	ID         string       `json:"id"`
	Title      Title        `json:"title"`
	Kind       PaneKind     `json:"kind"`
	Viewport   Viewport     `json:"viewport"`
	Lines      []Line       `json:"lines,omitempty"`      // 見えている行だけ
	CurLine    int          `json:"curLine"`              // カーソルのある行（バッファの行番号）。行の強調と相対行番号の基準。Cursors の描く位置とは別（選択が前向きのとき、描く位置は 1 つ前の文字になる）
	Cursors    []Pos        `json:"cursors,omitempty"`    // 描くカーソルの位置。先頭が主のカーソルで、残りが複数カーソルの追加分
	Selections []Range      `json:"selections,omitempty"` // Cursors と同じ並び。選択が無いカーソルは Start == End の空の範囲
	Image      *ImageRef    `json:"image,omitempty"`      // Kind が KindImage のとき。実体は ImageRef.Blob で引く（Core.BlobImage）。読めなかったときは nil
	Caption    msg.Msg      `json:"caption,omitzero"`     // Kind が KindImage のとき、画像の説明の行（形式・大きさ・容量。読めなかったときはその理由）
	Diff       *DiffInfo    `json:"diff,omitempty"`       // Kind が KindDiff のとき
	Preview    *PreviewInfo `json:"preview,omitempty"`    // Kind が KindPreview のとき
	Dim        bool         `json:"dim,omitempty"`        // Kind が KindDiff のとき、HEAD が remote とずれていて、この Pane が HEAD 側。Pane 全体（見出しと変更の帯も）を灰色に落として描く
}

// DiffInfo は差分の Pane (Kind が KindDiff) の追加の項目。
//
// 差分は、変更の前（SideOld）と後（SideNew）の Pane を左右に 2 つ返す。統合表示のときと、相手が無い
// （新しいファイル）ときは、前後を行ごとに並べた Pane（SideUnified）を 1 つ返す。
// どの Pane も、Lines は見えている「表示行」を上から並べたもので、左右の Pane は同じ表示行を同じ
// 並びで持つ（相手側にだけ行がある表示行は Line.Blank）。統合表示で消えた行は Marks に MarkDeleted を
// 持ち、No は変更前のファイルの行番号になる。変更後の行は、変更の一部なら MarkAdded か MarkModified
// を持つ。表示行は変更前と後の両方の行を数えるので、バッファの行番号とは数えが違う。
// 差分モードのカーソルは左右のどちらか片方にあり、変更前の側（SideOld）に移せる（読み取り専用）。そのとき SideOld の Pane が CurLine・Cursors・Selections を持ち、CurLine は変更前のファイルの行番号になる。
type DiffInfo struct {
	Side  DiffSide `json:"side"`
	Top   int      `json:"top"`   // Lines[0] の表示行
	Rows  int      `json:"rows"`  // 表示行の全部の数
	Hunks []Hunk   `json:"hunks"` // 変更のある表示行の範囲。Start の小さい順で、重ならない
}

// DiffSide は差分の Pane がどちら側か。
type DiffSide string

const (
	SideOld     DiffSide = "old"
	SideNew     DiffSide = "new"
	SideUnified DiffSide = "unified"
)

// Hunk は変更のある表示行の範囲 [Start, End)。Kind は MarkAdded（追加だけ）、MarkDeleted（削除だけ）、
// MarkModified（両方）のどれか。
type Hunk struct {
	Start int      `json:"start"`
	End   int      `json:"end"`
	Kind  MarkKind `json:"kind"`
}

// PreviewInfo は Markdown プレビューの Pane (Kind が KindPreview) の追加の項目。
//
// プレビューは文書を Pane の幅（Viewport.Cols）で折り返して作った「表示行」を上から並べたもので、Lines は
// そのうち見えている分（Top から Viewport.Rows 行まで）だけ。Line.No は文書の中の表示行の番号で、バッファの
// 行番号ではない。画像（ローカルの画像と mermaid の図）は Lines に埋め込まず、場所だけ Images で指す。
// 実体は ImageRef.Blob で引く（Core.BlobImage）。
type PreviewInfo struct {
	Top    int            `json:"top"`    // Lines[0] の表示行
	Rows   int            `json:"rows"`   // 表示行の全部の数
	Images []PreviewImage `json:"images"` // 画像の場所。Row の小さい順で、重ならない
}

// PreviewImage はプレビューの中の画像 1 つ。表示行 [Row, Row+Rows) を使う。この範囲の Lines は空の行。
// 画像を作れていないとき（読み込み中・失敗）は画像ではなく説明の文字の行になり、ここには入らない。
type PreviewImage struct {
	Row   int      `json:"row"`
	Rows  int      `json:"rows"`
	Col   int      `json:"col,omitempty"` // 左に空ける桁（引用の中の画像）。この桁の分は Lines の文字が見える
	Image ImageRef `json:"image"`
}

// Title はペインのタイトル行。
type Title struct {
	Text     string `json:"text"` // ファイル名など
	Dirty    bool   `json:"dirty,omitempty"`
	ReadOnly bool   `json:"readOnly,omitempty"`
	Peer     string `json:"peer,omitempty"`   // 差分の相手など
	Copy     bool   `json:"copy,omitempty"`   // 相対パスをコピーするアイコンをパスの先頭に出す（ファイルのパスがあるとき）
	Copied   bool   `json:"copied,omitempty"` // パスをコピーした直後で、アイコンがコピーできたことを示す

	// 差分の Pane（変更後の側）のタイトル。
	Added    int     `json:"added,omitempty"`    // 足した行の数
	Deleted  int     `json:"deleted,omitempty"`  // 消した行の数
	Note     msg.Msg `json:"note,omitzero"`      // レビューの注記
	NoteWarn bool    `json:"noteWarn,omitempty"` // 注記が警告（PR の先頭と作業ツリーが食い違っている）
}

// Viewport は見えている範囲。行数と桁数は GUI が送り、スクロールは shj が決める。
type Viewport struct {
	Top   int `json:"top"`   // 先頭の行（バッファの行番号）
	Rows  int `json:"rows"`  // 見える行数
	Cols  int `json:"cols"`  // 見える桁数
	Left  int `json:"left"`  // 横スクロール量（桁）
	Total int `json:"total"` // バッファの全行数
}

// ImageRef は画像の参照。
type ImageRef struct {
	Blob   string `json:"blob"`
	Width  int    `json:"width"`
	Height int    `json:"height"`

	Format string `json:"format,omitempty"` // 画像の形式（png など）。Pane.Kind が KindImage のとき
	Size   int64  `json:"size,omitempty"`   // ファイルの大きさ（バイト）。同上
}

// Pos はバッファの行番号 + その行の中の rune の位置（どちらも 0 始まり）。
type Pos struct {
	Line int `json:"line"`
	Col  int `json:"col"`
}

// Range は [Start, End) の範囲。
type Range struct {
	Start Pos `json:"start"`
	End   Pos `json:"end"`
}

// Line は表示する 1 行。
type Line struct {
	No     int          `json:"no"` // バッファの行番号（0 始まり）
	Spans  []Span       `json:"spans"`
	Marks  []Mark       `json:"marks,omitempty"` // 行番号の横の印
	Diag   []Diagnostic `json:"diag,omitempty"`
	Guides []int        `json:"guides,omitempty"` // インデントガイドを引く桁（表示上の桁、小さい順）。文字の上でも、空行の行末より右でも引く
	Bright []int        `json:"bright,omitempty"` // Guides のうち、カーソルのあるブロック（括弧の対）の線の桁。ほかより明るい StyleIndentCur で引く
	Blank  bool         `json:"blank,omitempty"`  // 行の無い表示行の空き（差分で相手側にだけ行がある所と、指差しの吹き出しが入る所）。No は -1
	Words  []Cols       `json:"words,omitempty"`  // 差分で、行の中の変わった部分（rune の位置）
	Indent int          `json:"indent,omitempty"` // ガイドが及ぶ幅（桁）。空行は前後の行の深いほうから決まる。ガイドを引かないときは 0
	Band   Style        `json:"band,omitempty"`   // 行の背景の色（ホバーのコードブロック）。空は標準
	Dim    bool         `json:"dim,omitempty"`    // 差分で、HEAD が remote とずれているときの HEAD 側の行。文字も差分の色も灰色に落として描く
	Rule   bool         `json:"rule,omitempty"`   // 水平線（ホバー）。幅いっぱいに引く。Spans は空
	Point  bool         `json:"point,omitempty"`  // 指差し（shj point）の行。地を StylePointBg にし（差分の色より先）、行番号の左に StylePoint の帯を出す
	Note   string       `json:"note,omitempty"`   // 後で見ての印（shj mark）の一言をはさむ行。No は印のある行で、Spans は空。地を StyleMarkBg、文字を StyleMark にして行の幅いっぱいに描き、行番号は出さない
	Head   *HoverHead   `json:"head,omitempty"`   // ホバーのセクションの見出しの行。Spans は空
}

// HoverHead はホバーのセクションの見出し。左に印（今のセクションは塗った丸、ほかは白丸）と見出し、右端にコピーの印を描く。
type HoverHead struct {
	Title    msg.Msg `json:"title"`
	Severity msg.Msg `json:"severity,omitzero"` // 診断の重さ。見出しの横に SevStyle の色で出す
	SevStyle Style   `json:"sevStyle,omitempty"`
	Focus    bool    `json:"focus,omitempty"`  // 今のセクション（y がコピーする）
	Copied   bool    `json:"copied,omitempty"` // コピーした。コピーの印をコピーした印に変える
}

// Cols は行の中の rune の範囲 [Start, End)。
type Cols struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Span は同じスタイルで描く文字列の区間。
type Span struct {
	Text      string `json:"text"`
	Style     Style  `json:"style,omitempty"` // 文字の色。空はテーマの標準の文字色
	Bg        Style  `json:"bg,omitempty"`    // 背景の色（Style の色をそのまま背景に使う）。空は行の背景
	Bold      bool   `json:"bold,omitempty"`
	Italic    bool   `json:"italic,omitempty"`
	Underline bool   `json:"underline,omitempty"`
	Strike    bool   `json:"strike,omitempty"`
	Link      string `json:"link,omitempty"` // リンク（ホバー）。クリックで開く URL
}

// Mark は行番号の横の印。
type Mark struct {
	Kind  MarkKind `json:"kind"`
	Style Style    `json:"style,omitempty"`
}

// MarkKind は印の種類。
type MarkKind string

const (
	MarkNone     MarkKind = "" // 印が無い
	MarkAdded    MarkKind = "added"
	MarkModified MarkKind = "modified"
	MarkDeleted  MarkKind = "deleted"
	MarkDiag     MarkKind = "diag"
	MarkNote     MarkKind = "note" // 後で見ての印（shj mark）。行番号の左に StyleMark の ◆ を出す
)

// Severity は診断の重さ（LSP の DiagnosticSeverity と同じ数）。
type Severity int

const (
	SeverityError Severity = iota + 1
	SeverityWarning
	SeverityInfo
	SeverityHint
)

// Diagnostic は 1 つの診断。範囲は行の中の rune の位置。
type Diagnostic struct {
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Cont     bool     `json:"cont,omitempty"` // 前の行から続く診断。下線だけ引き、行末の文言と行番号の横の印には使わない
}

// Status は状態行。文言はキーと値の msg.Msg で持ち、訳すのは UI（TUI は描くとき、server は送る直前）。左（モード・領域・ブランチ・診断・メッセージ）と
// 右（位置・字下げ・言語・版）に分かれる。右は Position が空なら（テキスト以外のとき）出さない。
type Status struct {
	Mode    string  `json:"mode"`              // モードの表示（"NOR" など）。空ならモードの欄を出さない
	Pending string  `json:"pending,omitempty"` // 途中まで押されたキー（"space" など）
	Style   Style   `json:"style"`             // モードの色（StyleModeNormal など）
	Tour    msg.Msg `json:"tour,omitzero"`     // ツアー（shj tour）の今の所（"TOUR 2/5"）。モードの右に StylePoint の地で出す。空ならツアーは無い

	Pane       msg.Msg `json:"pane,omitzero"`       // キーを受けているエディタ以外の領域の名前
	Restricted msg.Msg `json:"restricted,omitzero"` // 信頼していないフォルダを制限モードで開いているときの印
	Branch     string  `json:"branch,omitempty"`    // git のブランチ
	Errors     int     `json:"errors,omitempty"`    // 診断の数
	Warnings   int     `json:"warnings,omitempty"`  // 診断の数

	Msg    msg.Msg `json:"msg,omitzero"`     // メッセージ（保存の結果、同期の状況など）
	MsgErr bool    `json:"msgErr,omitempty"` // Msg がエラー

	Cursor   Pos     `json:"cursor"`            // カーソルの位置
	Position msg.Msg `json:"position,omitzero"` // 「行:桁」に複数カーソルと選択の文字数を足したもの
	Indent   msg.Msg `json:"indent,omitzero"`   // 字下げの種類
	Language msg.Msg `json:"language,omitzero"` // 言語と言語サーバーの状態
	Unsent   msg.Msg `json:"unsent,omitzero"`   // 未送信のレビューコメントの数
	Version  string  `json:"version,omitempty"` // shj の版
}

// OverlayKind は Overlay の種類。
type OverlayKind string

const (
	OverlayCompletion OverlayKind = "completion"
	OverlayHover      OverlayKind = "hover"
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
	Kind   OverlayKind `json:"kind"`
	Pane   string      `json:"pane,omitempty"` // 重ねる先の Pane.ID
	At     *Pos        `json:"at,omitempty"`
	Title  msg.Msg     `json:"title,omitzero"`
	Lines  []Line      `json:"lines,omitempty"`
	Items  []Item      `json:"items,omitempty"`
	Active int         `json:"active"` // Items の選択位置

	// パレットが使う。入力欄。Title は見出し（プロンプトの文言や選ぶものの名前）、Hint は候補が無いときの案内。
	Field *Field `json:"field,omitempty"`

	// ホバーとレビューカードと指差しの吹き出しが使う。Lines には見えている行だけが入り、View がその位置を表す
	// （Top は先頭の行、Rows は窓の高さ、Cols は文字の幅、Total は全体の行数）。
	View      *Viewport `json:"view,omitempty"`
	Hint      msg.Msg   `json:"hint,omitzero"`      // 枠の下の案内
	CopyLabel msg.Msg   `json:"copyLabel,omitzero"` // 枠の上の右端の「コピー」の押すところ

	// レビューカードが使う。Images は Lines の中の画像。Row は Line.No と同じ表示行の番号（Lines のインデックスではない）で、見える範囲に掛かるものだけ入る。Compose は返信・コメントの編集のときだけ。このとき View.Rows はラベルを含むプレビューの高さ（Lines は最大 Rows-1 行）で、Total は使わない。
	Images  []PreviewImage `json:"images,omitempty"`
	Compose *Compose       `json:"compose,omitempty"`
}

// Compose はレビューカードの編集（返信・コメント・レビューの本文）の入力欄。Overlay の Lines は、その本文を
// Markdown として描いたもの（プレビュー）になる。
type Compose struct {
	Text         string  `json:"text"`
	Cursor       Pos     `json:"cursor"`                // 入力欄の中の行と桁（rune）
	PreviewLabel msg.Msg `json:"previewLabel,omitzero"` // プレビューの見出し。置き場所が無いときは空
}

// Item は一覧の 1 行（補完の候補、パレットの項目、メニューなど）。
type Item struct {
	Label   msg.Msg `json:"label"`
	Detail  msg.Msg `json:"detail,omitzero"`
	Kind    msg.Msg `json:"kind,omitzero"`
	Matched []int   `json:"matched,omitempty"` // Label の中で検索に合った文字の位置（rune、小さい順）
	Group   bool    `json:"group,omitempty"`   // メニューの行が、次のキーを待つグループ（Space の木の入れ子）であること
}

// Field は Overlay の 1 行の入力欄（パレット）。
type Field struct {
	Prefix      string  `json:"prefix"` // 見出しの後ろの印。":"（文言を聞く）か ">"（探す・選ぶ）
	Text        string  `json:"text"`
	Cursor      int     `json:"cursor"`               // rune の位置
	Placeholder msg.Msg `json:"placeholder,omitzero"` // Text が空のときに見せる薄い文言
}

// Cmdline は ":" と "/" の入力行。検索バー（Ctrl+F）も同じ形で、ラベルと案内が付く。
type Cmdline struct {
	Prefix msg.Msg `json:"prefix"` // ":" か "/" か "?"（検索バーはラベル）
	Text   string  `json:"text"`
	Cursor int     `json:"cursor"`        // rune の位置
	Hint   msg.Msg `json:"hint,omitzero"` // 検索バーの右の案内
}

// HasMark は行が種類 k の印を持つかを返す。
func (l Line) HasMark(k MarkKind) bool {
	for _, m := range l.Marks {
		if m.Kind == k {
			return true
		}
	}
	return false
}
