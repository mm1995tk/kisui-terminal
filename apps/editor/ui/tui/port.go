package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/launch"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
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

// ReadClipboard is answered by readClipboard as soon as the core is done with the message
// that asked.
func (a *App) ReadClipboard(n int) { a.clipAsked = n }

// readClipboard answers the reads of the clipboard that the core asked for, through the
// helper tool of this machine. What was typed while the core waited can ask again.
func (a *App) readClipboard() []core.Effect {
	var effs []core.Effect
	for a.clipAsked != 0 {
		read := core.ClipboardRead{N: a.clipAsked, Text: "", Err: nil}
		a.clipAsked = 0
		text, ok := core.ReadSystemClipboard()
		if read.Text = text; !ok {
			read.Err = core.NoClipboardError{}
		}
		effs = append(effs, a.core.Update(read)...)
	}
	return effs
}

// openExternal opens a URL in the browser of this machine, and isRemoteSession
// says whether that would be seen. The tests replace them.
var (
	openExternal    = core.OpenExternal
	isRemoteSession = core.IsRemoteSession
)

// OpenURL opens u with the opener of this machine and tells the core how it went
// (core.OpenURLResult). Over SSH a browser opened here would not appear on the
// user's screen, so it does not try.
func (a *App) OpenURL(u core.URLToOpen) {
	a.later = append(a.later, func() tea.Msg {
		if isRemoteSession() {
			return core.OpenURLResult{Asked: u, Err: core.RemoteSessionError{}}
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

// Restart does nothing: the TUI does not offer it (core.RestartReported). Who
// runs shj in a terminal quits it and runs it again.
func (a *App) Restart([]byte) {}

// ShowSide shows or hides the sidebar.
func (a *App) ShowSide(on bool) { a.areas.showSide = on; a.pushLayout() }

// ShowTerm shows or hides the terminal panel.
func (a *App) ShowTerm(on bool) {
	a.areas.showTerm = on
	a.pushLayout()
}

// pushLayout hands the core the regions shown and the shares dragged to now
// (core.Layout). It runs whenever one changes, and after every message.
func (a *App) pushLayout() {
	if a.core == nil {
		return
	}
	a.core.Regions().SetLayout(core.Layout{
		SideShown: a.areas.showSide, TermShown: a.areas.showTerm, ExplorerShare: a.areas.explorerPct,
		ResizeMode: a.areas.resizeMode, TermInPane: false,
	})
}

// TermFocus gives the keys to the terminal panel, or takes them away. The
// panel is never empty once it has the keys: a shell starts if it has none.
func (a *App) TermFocus(on bool) {
	if on {
		a.termStarted(a.term.Focus())
	}
}

// TermKey sends k to the terminal panel's shell.
func (a *App) TermKey(k core.Key) { a.term.Key(k) }

// TermRun runs line in the terminal panel.
func (a *App) TermRun(line string) {
	a.termStarted(a.term.Run(line))
}

// TermPaste pastes s into the terminal panel.
func (a *App) TermPaste(s string) {
	a.termStarted(a.term.Paste(s))
}

// TermCd does nothing: only the menu of the file tree asks for it (core.NodeCd),
// which a terminal does not have.
func (a *App) TermCd(string) {}

// TermToggle does nothing: the core asks for it only when the terminal is a pane
// outside the UI (Layout.TermInPane), and here it is always the terminal panel.
func (a *App) TermToggle() {}

// TermClose closes the shell of the terminal panel.
func (a *App) TermClose() { a.term.Close() }

// hideTermPanel closes the terminal panel (its shell is gone).
func (a *App) hideTermPanel() {
	a.areas.showTerm = false
	a.pushLayout()
}

// SetPalette makes t the colors the terminal draws with (theme.Apply
// rewrites the palette variables and the styles built from them). State keeps which theme is chosen; how it looks is the UI's.
func (a *App) SetPalette(t *core.Theme) { theme.Apply(t) }

// ConfigRead takes the UI language from the settings and selects it.
func (a *App) ConfigRead(cfg *core.Config) { dict.SetLang(launch.Of(cfg).UILanguage) }
