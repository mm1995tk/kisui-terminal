package core

import (
	"fmt"

	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// The title row, the status line and the command line (and the find bar) are
// built as screen.Title, screen.Status and screen.Cmdline by the functions
// named ...Of / ...State below, which change nothing, and drawn as cells by
// drawTitle / drawStatus / drawCmdline, which read only what they are given
// (and the colors of the theme).

// TitleOf is the title row of the pane showing t: the path of the file being
// edited relative to the root (just the name in single-file mode), and ● when
// it is unsaved. It is nil when no file is open.
func (a *Core) TitleOf(t *Tab) *screen.Title {
	if t == nil {
		return nil
	}
	name := t.Title()
	if !a.single && t.Path() != "" {
		name = a.Rel(t.Path())
	}
	return &screen.Title{
		Text:     name,
		Dirty:    t.dirty(),
		Copy:     t.Path() != "",
		Copied:   a.justCopied(t.Path()),
		ReadOnly: false,
		Peer:     "",
		Added:    0,
		Deleted:  0,
		Note:     msg.Msg{Key: "", Args: nil},
		NoteWarn: false,
	}
}

// modeStyleName is the name of the color of the mode m in the status line.
func modeStyleName(m EditMode) screen.Style {
	switch m {
	case ModeInsert:
		return screen.StyleModeInsert
	case ModeSelect:
		return screen.StyleModeSelect
	case ModeNormal:
		// handled after the switch
	}
	return screen.StyleModeNormal
}

// StatusOf is the status line as it is now.
func (a *Core) StatusOf() screen.Status {
	var s screen.Status
	if a.Focus == FocusEditor && a.CurText() != nil {
		s.Mode, s.Style = a.Helix.Mode.label(), modeStyleName(a.Helix.Mode)
		if p := a.Helix.Pending; p != "" {
			if p == " " {
				p = "space"
			}
			s.Pending = p
		}
	}
	s.Tour = a.TourStatus()
	if a.Trust.Restricted {
		s.Restricted = msg.T("trust.status")
	}
	s.Branch = a.Branch
	switch a.Focus {
	case FocusExplorer:
		s.Pane = msg.T("app.pane.tree")
	case FocusChanges:
		s.Pane = msg.T("app.pane.changes")
	case FocusTerminal:
		s.Pane = msg.T("app.pane.terminal")
	case FocusEditor:
		// the editor names no pane
	}
	if t := a.CurText(); t != nil {
		for _, d := range a.Lsp.diagnostics(t.Buf.Path) {
			if sevRank(d.Severity) == 1 {
				s.Errors++
			} else if d.Severity == 2 {
				s.Warnings++
			}
		}
	}
	if t := a.sideTab(); t != nil && t.Kind == TabText {
		b := t.Buf
		s.Cursor = ToScreenPos(b.Cur)
		s.Indent = msg.T("app.spaces", len(b.IndentUnit()))
		if b.IndentUnit() == "\t" {
			s.Indent = msg.T("app.tab")
		}
		s.Position = msg.S(fmt.Sprintf("%d:%d", b.Cur.Row+1, buffer.VisualCol(b.Lines[b.Cur.Row], b.Cur.Col)+1))
		if b.HasExtra() {
			s.Position = msg.T("app.cursors", len(b.Extra())+1).Add(s.Position)
		}
		if sel := b.SelectedText(); sel != "" {
			s.Position = s.Position.Add(msg.T("app.selected", len([]rune(sel))))
		}
		s.Language = msg.S(t.Hl.Language())
		if st := a.lspStatus(); st != "" {
			s.Language = s.Language.Add(" [", st, "]")
		}
	}
	if n := len(a.Gd.Rv.Pending); n > 0 && a.PrShown() {
		s.Unsent = msg.T("app.pendingcomments", n)
	}
	s.Version = a.build().Version
	switch {
	case a.ConfirmOverlay() != nil:
		// the confirmation is an Overlay, drawn over the status line
	case !a.Status.Msg.IsZero():
		s.Msg, s.MsgErr = a.Status.Msg, a.Status.Err
	case a.PrShown() && !a.Gd.Rv.Sync.Text().IsZero():
		s.Msg = a.Gd.Rv.Sync.Text()
	case !a.DiffMode():
		s.Msg = a.MarkHint() // the keys of the marks; diff mode has them in its row of keys (DiffHelp)
	}
	return s
}

// ConfirmOverlay is the confirmation now asked, as a screen.Overlay, or nil.
// The question is its Title (a message). A y/n question (confirm) has the two answers as Items; "press again to
// discard" (confirmQuit, confirmClose) has none, as the same key answers it.
// It has no place in a pane. It changes nothing. Drawing it is drawStatus's work.
func (a *Core) ConfirmOverlay() *screen.Overlay {
	ov := screen.Overlay{
		Kind:      screen.OverlayConfirm,
		Pane:      "",
		At:        nil,
		Title:     msg.Msg{Key: "", Args: nil},
		Lines:     nil,
		Items:     nil,
		Active:    0,
		Field:     nil,
		View:      nil,
		Hint:      msg.Msg{Key: "", Args: nil},
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
	switch {
	case a.Confirm != nil:
		ov.Title = a.Confirm.Prompt
		ov.Items = []screen.Item{{
			Label:   msg.S("y"),
			Detail:  msg.Msg{Key: "", Args: nil},
			Kind:    msg.Msg{Key: "", Args: nil},
			Matched: nil,
			Group:   false,
		}, {
			Label:   msg.S("n"),
			Detail:  msg.Msg{Key: "", Args: nil},
			Kind:    msg.Msg{Key: "", Args: nil},
			Matched: nil,
			Group:   false,
		}}
	case (a.closing.quit || a.closing.tab) && !a.Status.Msg.IsZero():
		ov.Title = a.Status.Msg
	default:
		return nil
	}
	return &ov
}

// CmdlineState is the line of a find ("/", "?"), a select ("s") or Go to
// line when it is open.
func (a *Core) CmdlineState() *screen.Cmdline {
	if !a.Cmd.Open {
		return nil
	}
	return &screen.Cmdline{
		Prefix: a.cmdPrefix(),
		Text:   a.Cmd.input.Value(),
		Cursor: a.Cmd.input.Position(),
		Hint:   msg.Msg{Key: "", Args: nil},
	}
}

// FindState is the find bar when it is open.
func (a *Core) FindState() *screen.Cmdline {
	if !a.Find.Open {
		return nil
	}
	return &screen.Cmdline{
		Prefix: FindLabel(), Text: a.Find.Input.Value(), Cursor: a.Find.Input.Position(),
		Hint: msg.T("app.findhint"),
	}
}
