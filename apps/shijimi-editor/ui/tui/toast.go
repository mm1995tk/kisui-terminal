package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// copiedToastFor is how long the "Copied" notice stays.
const copiedToastFor = 1500 * time.Millisecond

// copiedToast is the "Copied" notice at the bottom middle of the screen, shown
// for a moment after text selected with the mouse was copied (the status line
// alone is easy to miss).
type copiedToast struct {
	seq int // bumped on every copy; the fade of an older one is dropped
	on  bool
}

// copiedToastShow asks for the notice: the GUI of a workspace could not show
// its own.
type copiedToastShow struct{}

// copiedToastFade takes the notice of copy seq away when it is still the one
// shown.
type copiedToastFade struct{ seq int }

// SelectionCopied is core.Port's: text selected with the mouse was copied.
// In the primary terminal of a GUI workspace the GUI shows its own notice, the
// same as for a copy in the GUI; a GUI that does not know the request (an
// older kisui-terminal) leaves it to this one.
func (a *App) SelectionCopied() {
	if g := a.mux.gui; g != nil {
		a.later = append(a.later, func() tea.Msg {
			if _, err := g.Do(ctl.PaneRequest{
				Op:     "copied",
				TermID: "",
				PID:    0,
				ID:     "",
				Cwd:    "",
				Kind:   "",
				Path:   "",
				URL:    "",
				Env:    nil,
				Text:   "",
				Enter:  false,
				N:      0,
			}); err != nil {
				return copiedToastShow{}
			}
			return nil
		})
		return
	}
	a.showCopiedToast()
}

func (a *App) showCopiedToast() {
	a.toast.seq++
	a.toast.on = true
	seq := a.toast.seq
	a.later = append(a.later, tea.Tick(copiedToastFor, func(time.Time) tea.Msg { return copiedToastFade{seq: seq} }))
}

// toastEvent handles the notice's own messages; it reports whether m was one.
func (a *App) toastEvent(m tea.Msg) bool {
	switch m := m.(type) {
	case copiedToastShow:
		a.showCopiedToast()
	case copiedToastFade:
		if m.seq == a.toast.seq {
			a.toast.on = false
		}
	default:
		return false
	}
	return true
}

// drawCopiedToast is the notice as a small box.
func drawCopiedToast() []string {
	text := " " + strings.TrimSpace(tr(msg.T("toast.copied"))) + " "
	w := ansi.StringWidth(text)
	bd := theme.BgFg(theme.CHoverBg, theme.CHoverBorder)
	return []string{
		bd.Render("╭" + strings.Repeat("─", w) + "╮"),
		bd.Render("│") + theme.BgFg(theme.CHoverBg, theme.CHoverFg).Render(text) + bd.Render("│"),
		bd.Render("╰" + strings.Repeat("─", w) + "╯"),
	}
}
