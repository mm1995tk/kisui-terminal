package lspui

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
)

// HoverLine はホバーの表示する 1 行。文字の行、水平線、セクションの見出しのどれか。
type HoverLine struct {
	No    int // レイアウトした全部の行の中の番号（0 始まり）。拡大したときに足す空の行は -1
	Spans []style.Span
	Rule  bool       // 水平線。Spans は空
	Head  *HoverHead // セクションの見出し。Spans は空
}

// HoverHead はホバーのセクションの見出し。
type HoverHead struct {
	Section  int // 何番目のセクションか
	Title    msg.Msg
	Severity msg.Msg // 診断の重さ。診断でなければ空
	SevStyle style.Style
}
