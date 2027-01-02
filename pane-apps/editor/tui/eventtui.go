package tui

import (
	"context"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// effectCmd turns Effects into the tea.Cmd that carries them out. An Event
// that a timer delivers reaches Update as the tea.Msg itself.
func (a *App) effectCmd(effs ...core.Effect) tea.Cmd {
	var cmds []tea.Cmd
	for _, e := range effs {
		switch e := e.(type) {
		case core.StartTimer:
			fire := e.Fire
			cmds = append(cmds, tea.Tick(e.After, func(time.Time) tea.Msg { return fire }))
		case core.RunLSP:
			run := e.Run
			cmds = append(cmds, func() tea.Msg {
				ctx, cancel := context.WithTimeout(context.Background(), core.LspTimeout)
				defer cancel()
				if ev := run(ctx); ev != nil {
					return ev
				}
				return nil
			})
		case core.WaitLSP:
			from := e.From
			cmds = append(cmds, func() tea.Msg { return core.LspEventMsg(<-from) })
		case core.RunSearch:
			run := e.Run
			cmds = append(cmds, func() tea.Msg {
				if ev := run(); ev != nil {
					return ev
				}
				return nil
			})
		case core.ReplyCtl:
			e.To <- e.Resp
		case core.ReplyIDE:
			e.To <- e.Reply
		case core.Run:
			run := e.Run
			cmds = append(cmds, func() tea.Msg {
				if ev := run(); ev != nil {
					return ev
				}
				return nil
			})
		}
	}
	cmds = append(cmds, a.later...)
	a.later = nil
	return tea.Batch(cmds...)
}

// handleTermEvent is the shell of the terminal panel printing or ending.
func (a *App) handleTermEvent(ev tea.Msg) {
	a.term.Update(ev)
	a.later = append(a.later, a.termWait())
	// A program in the terminal panel (Claude Code, tmux, …) copies with
	// OSC 52; pass the text on to the clipboard. Any program there can do
	// this unasked, so every copy is shown.
	c, ok := a.term.TakeClipboard()
	switch {
	case !ok:
	case c.TooLarge:
		a.core.StatusLine().Fail(core.MsgErr(dict.Dict.TermCopyTooBig))
	default:
		a.core.Copies().Text(c.Text)
		a.core.StatusLine().Info(core.MsgT1(dict.Dict.TermCopied, utf8.RuneCountInString(c.Text)))
	}
	if !a.term.Running() && a.areas.showTerm {
		a.hideTermPanel()
		if a.core.Facts().Focus == core.FocusTerminal {
			a.core.SetFocus(core.FocusEditor)
		}
	}
}

// termFailed is no shell starting: say so and close the panel.
func (a *App) termFailed(err error) {
	a.core.StatusLine().Fail(err)
	if !a.term.Running() && a.areas.showTerm {
		a.hideTermPanel()
		if a.core.Facts().Focus == core.FocusTerminal {
			a.core.SetFocus(core.FocusEditor)
		}
	}
}

// termStarted takes the result of a terminal call that may start a shell: the
// wait for its output is started by the next effectCmd; a shell that cannot
// start is shown as a failure.
func (a *App) termStarted(err error) {
	if err != nil {
		a.termFailed(err)
		return
	}
	a.later = append(a.later, a.termWait())
}

// termWait is the command that waits for the next event of the terminal
// panel's shell, or nil when a wait is already outstanding.
func (a *App) termWait() tea.Cmd {
	wait := a.term.Wait()
	if wait == nil {
		return nil
	}
	return func() tea.Msg { return wait() }
}
