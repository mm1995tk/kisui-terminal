package editor

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
)

// Port is the one interface the core knows its UI by (docs/design/core-and-ui.md,
// 「core が知る相手は Port だけ」). The TUI meets it.
// Its methods mean the same in every UI and return nothing: the core goes on
// when it has called one, and an answer that matters comes back later as an
// Event (OpenURLResult).
//
// It is made of one interface per role, so that a part of the core can take
// only the role it uses.
type Port interface {
	SystemPort
	PanesPort
	TerminalPort
	DisplayPort
}

// SystemPort is what the UI does in the user's system: the clipboard, the
// browser, the end of the program.
type SystemPort interface {
	// WriteClipboard puts text on the user's OS clipboard.
	WriteClipboard(text string)
	// OpenURL opens u in the user's browser. A UI that can tell whether it
	// worked answers with an OpenURLResult.
	OpenURL(u URLToOpen)
	// Exit says the program may end.
	Exit()
	// Restart is told before Exit when the program is to start again, in the
	// version that is installed by then: left is what the core of the new one is
	// to go on from (State.Resume). Only a UI that said it can (RestartReported) is
	// asked.
	Restart(left []byte)
}

// PanesPort opens, closes and resizes the regions of the screen.
type PanesPort interface {
	// ShowSide and ShowTerm open or close the sidebar and the terminal panel.
	// The UI answers with a Layout.
	ShowSide(on bool)
	ShowTerm(on bool)
	// DragBorder starts a drag of the border r with the pointer.
	DragBorder(r ResizeTarget)
	// StartResize starts moving the borders with the keys; ResizeKey takes the
	// keys while Layout.ResizeMode is on; ResetPanes puts the borders back.
	// The UI answers with a Layout.
	StartResize()
	ResizeKey(key string)
	ResetPanes()
}

// TerminalPort is the terminal panel and its shell.
type TerminalPort interface {
	// TermFocus gives the keys to the terminal panel (on) or takes them
	// away. A UI that has a shell starts it when it has none; one that cannot
	// start it shows why and closes the panel.
	TermFocus(on bool)
	// TermKey sends a key press to the shell of the terminal panel.
	TermKey(k keys.Key)
	// TermToggle shows the terminal and gives it the keys, or hides it when it
	// is shown. The core calls it only for a UI whose terminal is a pane outside
	// its own panels (Layout.TermInPane), which keeps that state itself; for the
	// others the core shows and hides the panel with ShowTerm and TermFocus.
	TermToggle()
	// TermRun types line into the shell, as if the user entered it.
	TermRun(line string)
	// TermPaste sends s to the shell without a trailing Enter.
	TermPaste(s string)
	// TermCd takes the shell to the folder dir. Unlike TermRun, whose line the
	// person chose, it types nothing into a program that is running there, which
	// it tells the person instead, and drops a line typed halfway.
	TermCd(dir string)
	// TermClose ends the shell of the terminal panel, and the pane a UI made for
	// it.
	TermClose()
}

// DisplayPort is how the UI shows things: the colors, the images, the
// language, the notices.
type DisplayPort interface {
	// SetPalette makes t the colors the UI draws with (the user picked a theme,
	// or the config names one). The core keeps which theme is chosen.
	SetPalette(t *theme.Theme)
	// ImageClosed says the image Id is not shown any more, so that a UI frees
	// what it holds for it (the TUI's terminal graphics).
	ImageClosed(id uint32)
	// Text returns m in the language the UI shows. The core builds every message
	// as a msg.Msg and leaves it to the UI to translate; it asks only where it has to
	// lay text out or match it (wrapping, the palette's search), which needs the
	// words themselves.
	Text(m msg.Msg) string
	// ConfigRead says the core read its configuration: at start (also when it
	// had mistakes, so that they are reported in the user's language) and at
	// :config-reload. The UI takes its own settings from cfg, such as the UI
	// language, and applies them.
	ConfigRead(cfg *config.Config)
	// SelectionCopied says text selected with the mouse (in the hover popup, a
	// Markdown preview or the terminal panel) was copied,
	// so that the UI shows a notice the person sees.
	SelectionCopied()
}

// nopPort is the Port of a core whose UI has not set one: it does nothing.
type nopPort struct{}

func (nopPort) WriteClipboard(string)     {}
func (nopPort) OpenURL(URLToOpen)         {}
func (nopPort) Exit()                     {}
func (nopPort) Restart([]byte)            {}
func (nopPort) ShowSide(bool)             {}
func (nopPort) ShowTerm(bool)             {}
func (nopPort) DragBorder(ResizeTarget)   {}
func (nopPort) StartResize()              {}
func (nopPort) ResizeKey(string)          {}
func (nopPort) ResetPanes()               {}
func (nopPort) TermFocus(bool)            {}
func (nopPort) TermToggle()               {}
func (nopPort) TermKey(keys.Key)          {}
func (nopPort) TermRun(string)            {}
func (nopPort) TermPaste(string)          {}
func (nopPort) TermCd(string)             {}
func (nopPort) TermClose()                {}
func (nopPort) ImageClosed(uint32)        {}
func (nopPort) SetPalette(*theme.Theme)   {}
func (nopPort) Text(m msg.Msg) string     { return m.String() }
func (nopPort) ConfigRead(*config.Config) {}
func (nopPort) SelectionCopied()          {}

// portOrNop is p, or a Port that does nothing when p is nil.
func portOrNop(p Port) Port {
	if p == nil {
		return nopPort{}
	}
	return p
}

// SetPort sets the Port of a core made by hand: a test helper (New takes the Port already). A nil
// Port is one that does nothing.
func (a *State) SetPort(p Port) { a.out.ui = portOrNop(p) }
