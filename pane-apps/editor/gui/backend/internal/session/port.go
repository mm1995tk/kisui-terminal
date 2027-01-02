package session

import (
	"context"
	"errors"
	"maps"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
)

// port.go is what the core asks of its UI: the Session as the core's Port, and
// the Effects it carries out.

var _ core.Port = (*Session)(nil)

// ---- the user's system ----

// WriteClipboard puts text on the clipboard of the machine the window is on.
func (s *Session) WriteClipboard(text string) { s.tell(schema.TextMsg{T: "copy", Text: text}) }

// ReadClipboard asks the window for the clipboard of the machine it is on, which answers
// with "clipboard". The window decides whether this editor may have it.
func (s *Session) ReadClipboard(n int) {
	s.tell(schema.ReadClipboardMsg{T: "readClipboard", N: n})
}

// clipboard gives the core what the window answered.
func (s *Session) clipboard(m schema.Request) {
	var err error
	if m.Error != "" {
		err = errors.New(m.Error)
	}
	s.Update(core.ClipboardRead{N: m.N, Text: m.Text, Err: err})
}

// OpenURL has the window open u, which answers with "opened".
func (s *Session) OpenURL(u core.URLToOpen) {
	s.opening = append(s.opening, u)
	s.tell(schema.TextMsg{T: "openUrl", Text: u.URL})
}

// opened tells the core how the first of the URLs being opened went.
func (s *Session) opened(problem string) {
	if len(s.opening) == 0 {
		return
	}
	asked := s.opening[0]
	s.opening = s.opening[1:]
	var err error
	if problem != "" {
		err = errors.New(problem)
	}
	s.Update(core.OpenURLResult{Asked: asked, Err: err})
}

// Exit ends the session once what was said before it is written.
func (s *Session) Exit() { s.leaving = true }

// Restart has the program started again once it has ended.
func (s *Session) Restart(left []byte) { s.again = left }

// ---- the regions ----

// ShowSide shows or hides the side bar.
func (s *Session) ShowSide(on bool) {
	s.layout.SideShown = on
	s.sideAsked = on
	s.pushLayout()
}

func (s *Session) pushLayout() {
	if s.core != nil {
		s.core.Regions().SetLayout(s.layout)
	}
}

// StartResize starts moving the borders with the keys.
func (s *Session) StartResize() {
	s.layout.ResizeMode = true
	s.pushLayout()
}

// ResetPanes has the window put the borders where it does by itself.
func (s *Session) ResetPanes() {
	clear(s.size.Borders)
	s.tell(schema.BordersMsg{T: "borders", Borders: map[core.Border]float64{
		core.BorderSide: 0, core.BorderTree: 0, core.BorderPanes: 0, core.BorderPreview: 0, core.BorderDiff: 0,
	}})
}

// resizeStep is how many cells a key moves a border by.
const resizeStep = 2

// ResizeKey moves the border beside what has the keys, or leaves the mode.
func (s *Session) ResizeKey(key string) {
	switch key {
	case "left", "h":
		s.moveBorder(s.borderAcross(), -resizeStep)
	case "right", "l":
		s.moveBorder(s.borderAcross(), resizeStep)
	case "up", "k":
		s.moveBorder(s.borderDown(), -resizeStep)
	case "down", "j":
		s.moveBorder(s.borderDown(), resizeStep)
	case "=":
		s.ResetPanes()
	}
	if core.ResizeExitKey(key) {
		s.layout.ResizeMode = false
		s.pushLayout()
	}
}

// borderAcross is the border that ← and → move.
func (s *Session) borderAcross() core.Border {
	switch s.core.Facts().BorderAcross {
	case core.ResizeDiff:
		return core.BorderDiff
	case core.ResizePreview:
		return core.BorderPreview
	case core.ResizeNone, core.ResizeSide, core.ResizeTerm, core.ResizeExplorer:
		// handled after the switch
	}
	return core.BorderSide
}

// borderDown is the border that ↑ and ↓ move, "" when there is none.
func (s *Session) borderDown() core.Border {
	if s.core.Facts().DiffOn {
		return core.BorderTree
	}
	return ""
}

// moveBorder asks the window to move b by d cells.
func (s *Session) moveBorder(b core.Border, d int) {
	var whole int
	share := s.share(b)
	switch b {
	case core.BorderSide:
		whole = s.size.Cols
		if share == 0 && whole > 0 {
			share = float64(s.size.Side.Cols) / float64(whole)
		}
	case core.BorderTree:
		whole = s.size.Side.Rows
	case core.BorderPanes, core.BorderPreview, core.BorderDiff:
		whole = s.size.Main.Cols
	case core.BorderSearch:
		// does not move
	}
	if whole <= 0 {
		return
	}
	if s.size.Borders == nil {
		s.size.Borders = map[core.Border]float64{}
	}
	s.size.Borders[b] = min(0.95, max(0.05, share+float64(d)/float64(whole)))
	s.tell(schema.BordersMsg{T: "borders", Borders: maps.Clone(s.size.Borders)})
}

// defaultShares is where the borders are when the window has not said.
var defaultShares = map[core.Border]float64{core.BorderTree: 0.7, core.BorderPanes: 0.5, core.BorderPreview: 0.5, core.BorderDiff: 0.5}

// share is the part of the first side of b.
func (s *Session) share(b core.Border) float64 {
	if v := s.size.Borders[b]; v > 0 {
		return v
	}
	return defaultShares[b]
}

// ---- the terminal ----

// The terminal is another pane of the window, with a life of its own: it is not
// closed with the editor, and its keys do not come here.

func (s *Session) terminal(do, text string) {
	s.tell(schema.TerminalMsg{T: "terminal", Do: do, Text: text, Env: core.ReachEnv()})
}

// ShowTerm shows the terminal, or hides it.
func (s *Session) ShowTerm(on bool) {
	if on {
		s.terminal("show", "")
	} else {
		s.terminal("hide", "")
	}
}

// TermToggle shows the terminal and gives it the keys, or hides it.
func (s *Session) TermToggle() { s.terminal("toggle", "") }

// TermRun types line into the terminal and runs it.
func (s *Session) TermRun(line string) { s.terminal("run", line) }

// TermPaste types text into the terminal.
func (s *Session) TermPaste(text string) { s.terminal("paste", text) }

// TermCd takes the shell to dir. The window answers with "terminalFailed" when it
// cannot.
func (s *Session) TermCd(dir string) { s.terminal("cd", dir) }

// TermFocus does nothing: ShowTerm and TermToggle give the terminal the keys.
func (s *Session) TermFocus(bool) {}

// TermKey does nothing: the terminal takes its own keys.
func (s *Session) TermKey(core.Key) {}

// TermClose does nothing.
func (s *Session) TermClose() {}

// ---- how things look ----

// SetPalette makes t the colors; the frame tells the window.
func (s *Session) SetPalette(t *core.Theme) { core.ActivateTheme(t) }

// ImageClosed does nothing: the window drops an image that nothing shows.
func (s *Session) ImageClosed(uint32) {}

// ConfigRead takes the language from the settings.
func (s *Session) ConfigRead(cfg *core.Config) { dict.SetLang(launch.Of(cfg).UILanguage) }

// SelectionCopied has the window show a notice.
func (s *Session) SelectionCopied() { s.tell(schema.CopiedMsg{T: "copied"}) }

// ---- the effects ----

// run carries out effs. What takes time runs beside the loop, and its Event comes
// back as an update.
func (s *Session) run(effs []core.Effect) {
	for _, e := range effs {
		switch e := e.(type) {
		case core.StartTimer:
			time.AfterFunc(e.After, func() { s.later(e.Fire) })
		case core.RunLSP:
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), core.LspTimeout)
				defer cancel()
				s.later(e.Run(ctx))
			}()
		case core.WaitLSP:
			go func() {
				select {
				case ev := <-e.From:
					s.later(core.LspEventMsg(ev))
				case <-s.over:
				}
			}()
		case core.RunSearch:
			go func() { s.later(e.Run()) }()
		case core.Run:
			go func() { s.later(e.Run()) }()
		case core.ReplyCtl:
			e.To <- e.Resp
		case core.ReplyIDE:
			e.To <- e.Reply
		}
	}
}

// later gives ev, what came of an effect, to the core on the loop. nil is
// nothing.
func (s *Session) later(ev core.Event) {
	if ev != nil {
		s.Post(func() { s.Update(ev) })
	}
}
