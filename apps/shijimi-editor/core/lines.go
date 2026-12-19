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
	title := screen.Title{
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
	return &title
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
	mode, style, pending := a.statusMode()
	errs, warns := a.statusDiagnostics()
	cur := a.statusCursor()
	m, mErr := a.statusMsg()
	return screen.Status{
		Mode:       mode,
		Pending:    pending,
		Style:      style,
		Tour:       a.TourStatus(),
		Pane:       a.statusPane(),
		Restricted: a.statusRestricted(),
		Branch:     a.Branch,
		Errors:     errs,
		Warnings:   warns,
		Msg:        m,
		MsgErr:     mErr,
		Cursor:     cur.Cursor,
		Position:   cur.Position,
		Indent:     cur.Indent,
		Language:   cur.Language,
		Unsent:     a.statusUnsent(),
		Version:    a.build().Version,
	}
}

// statusMode is the mode the status line shows, its color and the keys of a
// command typed partly; all empty when the editor does not have the keys.
func (a *Core) statusMode() (mode string, style screen.Style, pending string) {
	if a.Focus != FocusEditor || a.CurText() == nil {
		return "", "", ""
	}
	pending = a.Helix.Pending
	if pending == " " {
		pending = "space"
	}
	return a.Helix.Mode.label(), modeStyleName(a.Helix.Mode), pending
}

// statusRestricted is the mark of restricted mode, or nothing.
func (a *Core) statusRestricted() msg.Msg {
	if a.Trust.Restricted {
		return msg.T("trust.status")
	}
	return msg.Msg{Key: "", Args: nil}
}

// statusPane is the name of the area other than the editor that has the keys.
func (a *Core) statusPane() msg.Msg {
	switch a.Focus {
	case FocusExplorer:
		return msg.T("app.pane.tree")
	case FocusChanges:
		return msg.T("app.pane.changes")
	case FocusTerminal:
		return msg.T("app.pane.terminal")
	case FocusEditor:
		// the editor names no pane
	}
	return msg.Msg{Key: "", Args: nil}
}

// statusDiagnostics counts the errors and warnings of the current file.
func (a *Core) statusDiagnostics() (errs, warns int) {
	t := a.CurText()
	if t == nil {
		return 0, 0
	}
	for _, d := range a.Lsp.diagnostics(t.Buf.Path) {
		if sevRank(d.Severity) == 1 {
			errs++
		} else if d.Severity == 2 {
			warns++
		}
	}
	return errs, warns
}

// statusCursorPart is the part of the status line about the file beside the
// cursor.
type statusCursorPart struct {
	Cursor   screen.Pos
	Position msg.Msg
	Indent   msg.Msg
	Language msg.Msg
}

// statusCursor is where the cursor is, the indentation and the language of
// the text file shown; zero when none is.
func (a *Core) statusCursor() statusCursorPart {
	t := a.sideTab()
	if t == nil || t.Kind != TabText {
		return statusCursorPart{
			Cursor:   screen.Pos{Line: 0, Col: 0},
			Position: msg.Msg{Key: "", Args: nil},
			Indent:   msg.Msg{Key: "", Args: nil},
			Language: msg.Msg{Key: "", Args: nil},
		}
	}
	b := t.Buf
	indent := msg.T("app.spaces", len(b.IndentUnit()))
	if b.IndentUnit() == "\t" {
		indent = msg.T("app.tab")
	}
	pos := msg.S(fmt.Sprintf("%d:%d", b.Cur.Row+1, buffer.VisualCol(b.Lines[b.Cur.Row], b.Cur.Col)+1))
	if b.HasExtra() {
		pos = msg.T("app.cursors", len(b.Extra())+1).Add(pos)
	}
	if sel := b.SelectedText(); sel != "" {
		pos = pos.Add(msg.T("app.selected", len([]rune(sel))))
	}
	lang := msg.S(t.Hl.Language())
	if st := a.lspStatus(); st != "" {
		lang = lang.Add(" [", st, "]")
	}
	return statusCursorPart{Cursor: ToScreenPos(b.Cur), Position: pos, Indent: indent, Language: lang}
}

// statusUnsent is the count of the review comments not sent yet, or nothing.
func (a *Core) statusUnsent() msg.Msg {
	if n := len(a.Gd.Rv.Pending); n > 0 && a.PrShown() {
		return msg.T("app.pendingcomments", n)
	}
	return msg.Msg{Key: "", Args: nil}
}

// statusMsg is the message of the status line and whether it is an error.
func (a *Core) statusMsg() (msg.Msg, bool) {
	switch {
	case a.ConfirmOverlay() != nil:
		// the confirmation is an Overlay, drawn over the status line
	case !a.Status.Msg.IsZero():
		return a.Status.Msg, a.Status.Err
	case a.PrShown() && !a.Gd.Rv.Sync.Text().IsZero():
		return a.Gd.Rv.Sync.Text(), false
	case !a.DiffMode():
		return a.MarkHint(), false // the keys of the marks; diff mode has them in its row of keys (DiffHelp)
	}
	return msg.Msg{Key: "", Args: nil}, false
}

// ConfirmOverlay is the confirmation now asked, as a screen.Overlay, or nil.
// The question is its Title (a message). A y/n question (confirm) has the two answers as Items; "press again to
// discard" (confirmQuit, confirmClose) has none, as the same key answers it.
// It has no place in a pane. It changes nothing. Drawing it is drawStatus's work.
func (a *Core) ConfirmOverlay() *screen.Overlay {
	var title msg.Msg
	var items []screen.Item
	switch {
	case a.Confirm != nil:
		title = a.Confirm.Prompt
		items = []screen.Item{{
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
		title = a.Status.Msg
	default:
		return nil
	}
	ov := screen.Overlay{
		Kind:      screen.OverlayConfirm,
		Pane:      "",
		At:        nil,
		Title:     title,
		Lines:     nil,
		Items:     items,
		Active:    0,
		Field:     nil,
		View:      nil,
		Hint:      msg.Msg{Key: "", Args: nil},
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
	return &ov
}

// CmdlineState is the line of a find ("/", "?"), a select ("s") or Go to
// line when it is open.
func (a *Core) CmdlineState() *screen.Cmdline {
	if !a.Cmd.Open {
		return nil
	}
	cmdline := screen.Cmdline{
		Prefix: a.cmdPrefix(),
		Text:   a.Cmd.input.Value(),
		Cursor: a.Cmd.input.Position(),
		Hint:   msg.Msg{Key: "", Args: nil},
	}
	return &cmdline
}

// FindState is the find bar when it is open.
func (a *Core) FindState() *screen.Cmdline {
	if !a.Find.Open {
		return nil
	}
	cmdline := screen.Cmdline{
		Prefix: FindLabel(), Text: a.Find.Input.Value(), Cursor: a.Find.Input.Position(),
		Hint: msg.T("app.findhint"),
	}
	return &cmdline
}
