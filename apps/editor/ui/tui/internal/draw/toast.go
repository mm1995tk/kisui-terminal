package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// CopiedToast is the notice that a selection was copied, as a small box.
func CopiedToast() []string {
	text := " " + strings.TrimSpace(i18n.Text(core.MsgT("toast.copied"))) + " "
	w := ansi.StringWidth(text)
	bd := theme.BgFg(theme.CHoverBg, theme.CHoverBorder)
	return []string{
		bd.Render("╭" + strings.Repeat("─", w) + "╮"),
		bd.Render("│") + theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(text) + bd.Render("│"),
		bd.Render("╰" + strings.Repeat("─", w) + "╯"),
	}
}
