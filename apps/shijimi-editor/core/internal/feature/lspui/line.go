package lspui

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// HoverLine はホバーの表示する 1 行。文字の行、水平線、セクションの見出しのどれか。
type HoverLine struct {
	No    int // レイアウトした全部の行の中の番号（0 始まり）。拡大したときに足す空の行は -1
	Spans []style.Span
	Rule  bool       // 水平線。幅いっぱいに引く。Spans は空
	Head  *HoverHead // セクションの見出し。Spans は空
}

// HoverOverlay はホバーのポップアップの、見えている分。At はペイン Pane の中の位置で、置く側が決める。
// View は Lines の位置を表す（Top は先頭の行、Rows は窓の高さ、Cols は文字の幅、Total は全体の行数）。
type HoverOverlay struct {
	Pane  string
	At    *buffer.Pos
	Lines []HoverLine
	View  style.Viewport
	Hint  msg.Msg // 下の枠の上の、キーの案内
}

// HoverHead はホバーのセクションの見出し。左に印（今のセクションは塗った丸、ほかは白丸）と見出し、右端にコピーの印を描く。
type HoverHead struct {
	Title    msg.Msg
	Severity msg.Msg // 診断の重さ。見出しの横に SevStyle の色で出す
	SevStyle style.Style
	Focus    bool // 今のセクション（y がコピーする）
	Copied   bool // コピーした。コピーの印をコピーした印に変える
}
