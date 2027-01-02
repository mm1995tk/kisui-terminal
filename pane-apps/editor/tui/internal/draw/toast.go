package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// CopiedToast is the notice that a selection was copied, as a small box.
func CopiedToast() []string {
	text := " " + strings.TrimSpace(dict.Current().ToastCopied()) + " "
	w := ansi.StringWidth(text)
	bd := theme.BgFg(theme.CHoverBg, theme.CHoverBorder)
	return []string{
		bd.Render("╭" + strings.Repeat("─", w) + "╮"),
		bd.Render("│") + theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(text) + bd.Render("│"),
		bd.Render("╰" + strings.Repeat("─", w) + "╯"),
	}
}
