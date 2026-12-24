package gitdiff

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"

// DiffInfo は差分の Pane（core.Pane。Kind が KindDiff）の追加の項目。
//
// 差分は、変更の前（SideOld）と後（SideNew）の Pane を左右に 2 つ返す。統合表示のときと、相手が無い
// （新しいファイル）ときは、前後を行ごとに並べた Pane（SideUnified）を 1 つ返す。
// どの Pane も、Lines は見えている「表示行」を上から並べたもので、左右の Pane は同じ表示行を同じ
// 並びで持つ（相手側にだけ行がある表示行は core.PaneLine.Blank）。統合表示で消えた行は Marks に MarkDeleted を
// 持ち、No は変更前のファイルの行番号になる。変更後の行は、変更の一部なら MarkAdded か MarkModified
// を持つ。表示行は変更前と後の両方の行を数えるので、バッファの行番号とは数えが違う。
// 差分モードのカーソルは左右のどちらか片方にあり、変更前の側（SideOld）に移せる（読み取り専用）。そのとき SideOld の Pane が CurLine・Cursors・Selections を持ち、CurLine は変更前のファイルの行番号になる。
type DiffInfo struct {
	Side  DiffSide
	Top   int    // Lines[0] の表示行
	Rows  int    // 表示行の全部の数
	Hunks []Hunk // 変更のある表示行の範囲。Start の小さい順で、重ならない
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
	Start int
	End   int
	Kind  style.MarkKind
}
