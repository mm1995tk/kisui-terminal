package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	uicfg "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// The App is the TUI's core.Port: the core calls these directly, in the same
// process. Work that ends in a message for the program is queued in later and
// handed out by the next effectCmd.

// WriteClipboard puts s on the clipboard: through the helper tool of this
// machine when there is one, and through the terminal the program runs in (an
// OSC 52 write outside the frame), which also reaches the user's own machine
// over SSH.
func (a *App) WriteClipboard(s string) {
	core.WriteSystemClipboard(s)
	if a.caret != nil {
		_ = a.caret.Send([]byte(ansi.SetSystemClipboard(s)))
	}
}

// openExternal opens a URL in the browser of this machine, and isRemoteSession
// says whether that would be seen. The tests replace them.
var (
	openExternal    = core.OpenExternal
	isRemoteSession = core.IsRemoteSession
)

// OpenURL opens u and tells the core how it went (core.OpenURLResult). In the
// primary terminal of a GUI workspace it asks the GUI, which opens the URL in the
// browser of the machine it runs on (the editor may run on another machine, over
// SSH, where a browser opened here would not appear on the user's screen).
// Elsewhere it uses the opener of this machine, and over SSH it does not try.
func (a *App) OpenURL(u core.URLToOpen) {
	if g := a.mux.gui; g != nil {
		a.later = append(a.later, func() tea.Msg {
			return core.OpenURLResult{Asked: u, Err: g.OpenBrowser(u.URL)}
		})
		return
	}
	a.later = append(a.later, func() tea.Msg {
		if isRemoteSession() {
			return core.OpenURLResult{Asked: u, Err: core.ErrRemoteSession}
		}
		return core.OpenURLResult{Asked: u, Err: openExternal(u.URL)}
	})
}

// Exit ends the program. From here on the View keeps asking the terminal for
// the same keyboard enhancements: when they change, Bubble Tea queries the
// terminal, and the reply (CSI ? flags u) can arrive after input is no longer
// read, so the shell would get it as typed text such as "3u".
func (a *App) Exit() {
	a.quitting = true
	a.later = append(a.later, tea.Quit)
}

// ShowSide shows or hides the sidebar.
func (a *App) ShowSide(on bool) { a.areas.showSide = on; a.pushLayout() }

// ShowTerm shows or hides the terminal panel. Inside a multiplexer it shows the
// pane and gives it the keys, or hides it (mux.go).
func (a *App) ShowTerm(on bool) {
	if a.muxOn() {
		if on {
			a.muxResult(a.muxOpen())
		} else {
			a.muxResult(a.muxHide())
		}
		return
	}
	a.areas.showTerm = on
	a.pushLayout()
}

// DragBorder starts a drag of the border r with the pointer.
func (a *App) DragBorder(r core.ResizeTarget) { a.areas.resizing = r }

// pushLayout hands the core the regions shown and the shares dragged to now
// (core.Layout). It runs whenever one changes, and after every message.
func (a *App) pushLayout() {
	if a.core == nil {
		return
	}
	a.core.SetLayout(core.Layout{
		SideShown: a.areas.showSide, TermShown: a.areas.showTerm, ExplorerShare: a.areas.explorerPct,
		ResizeMode: a.areas.resizeMode, TermInPane: a.muxOn(),
	})
}

// TermFocus gives the keys to the terminal panel, or takes them away. The
// panel is never empty once it has the keys: a shell starts if it has none.
func (a *App) TermFocus(on bool) {
	if on && !a.muxOn() {
		a.termStarted(a.term.Focus())
	}
}

// TermKey sends k to the terminal panel's shell.
func (a *App) TermKey(k core.Key) { a.term.Key(k) }

// TermRun runs line in the terminal panel.
func (a *App) TermRun(line string) {
	if a.muxOn() {
		a.muxSend(line, true)
		return
	}
	a.termStarted(a.term.Run(line))
}

// TermPaste pastes s into the terminal panel.
func (a *App) TermPaste(s string) {
	if a.muxOn() {
		a.muxSend(s, false)
		return
	}
	a.termStarted(a.term.Paste(s))
}

// TermToggle is the toggle of Ctrl+`, Space t and :sh for the multiplexer pane
// (the core asks only when Layout.TermInPane is set).
func (a *App) TermToggle() {
	if a.muxOn() {
		a.muxToggle()
	}
}

// TermClose closes the shell of the terminal panel.
func (a *App) TermClose() {
	a.term.Close()
	a.muxClose()
}

// hideTermPanel closes the built-in terminal panel (its shell is gone), which
// is never the multiplexer pane.
func (a *App) hideTermPanel() {
	a.areas.showTerm = false
	a.pushLayout()
}

// SetPalette makes t the colors the terminal draws with (theme.Apply
// rewrites the palette variables and the styles built from them). Core keeps which theme is chosen; how it looks is the UI's.
func (a *App) SetPalette(t *core.Theme) { theme.Apply(t) }

// Text is m in the language the terminal shows. The TUI translates where it
// draws; the core asks it for text only where it has to lay words out.
func (a *App) Text(m core.Msg) string { return i18n.Text(m) }

// ConfigRead takes the UI language from the settings and selects it for the
// tables the TUI translates with.
func (a *App) ConfigRead(cfg *core.Config) { i18n.SetLang(uicfg.Of(cfg).UILanguage) }

// tr is m in the selected language, for the drawing code.
func tr(m core.Msg) string { return i18n.Text(m) }
