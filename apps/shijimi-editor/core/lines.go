package core

import (
	"fmt"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
)

// The title row, the status line and the command line (and the find bar) are
// built as Title, Status and InputLine by the functions
// named ...Of / ...State below, which change nothing, and drawn as cells by
// drawTitle / drawStatus / drawCmdline, which read only what they are given
// (and the colors of the theme).

// Status は状態行。文言はキーと値の msg.Msg で持ち、訳すのは UI。左（モード・領域・ブランチ・診断・メッセージ）と
// 右（位置・字下げ・言語・版）に分かれる。右は Position が空なら（テキスト以外のとき）出さない。
type Status struct {
	Mode    string      // モードの表示（"NOR" など）。空ならモードの欄を出さない
	Pending string      // 途中まで押されたキー（"space" など）
	Style   style.Style // モードの色（StyleModeNormal など）
	Tour    msg.Msg     // ツアー（shj tour）の今の所（"TOUR 2/5"）。モードの右に StylePoint の地で出す。空ならツアーは無い

	Pane       msg.Msg // キーを受けているエディタ以外の領域の名前
	Restricted msg.Msg // 信頼していないフォルダを制限モードで開いているときの印
	Branch     string  // git のブランチ
	Errors     int     // 診断の数
	Warnings   int     // 診断の数

	Msg    msg.Msg // メッセージ（保存の結果、同期の状況など）
	MsgErr bool    // Msg がエラー

	Cursor   buffer.Pos // カーソルの位置
	Position msg.Msg    // 「行:桁」に複数カーソルと選択の文字数を足したもの
	Indent   msg.Msg    // 字下げの種類
	Language msg.Msg    // 言語と言語サーバーの状態
	Unsent   msg.Msg    // 未送信のレビューコメントの数
	Version  string     // shj の版
}

// InputLine は ":" と "/" の入力行。検索バー（Ctrl+F）も同じ形で、ラベルと案内が付く。
type InputLine struct {
	Prefix msg.Msg // ":" か "/" か "?"（検索バーはラベル）
	Text   string
	Cursor int     // rune の位置
	Hint   msg.Msg // 検索バーの右の案内
}

// TitleOf is the title row of the pane showing t: the path of the file being
// edited relative to the root (just the name in single-file mode), and ● when
// it is unsaved. It is nil when no file is open.
func (a *Core) TitleOf(t *Tab) *Title {
	if t == nil {
		return nil
	}
	name := t.Title()
	if !a.single && t.Path() != "" {
		name = a.Rel(t.Path())
	}
	title := Title{
		Text:     name,
		Dirty:    t.dirty(),
		Copy:     t.Path() != "",
		Copied:   a.copied.justCopied(t.Path()),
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
func modeStyleName(m EditMode) style.Style {
	switch m {
	case ModeInsert:
		return style.StyleModeInsert
	case ModeSelect:
		return style.StyleModeSelect
	case ModeNormal:
		// handled after the switch
	}
	return style.StyleModeNormal
}

// StatusOf is the status line as it is now.
func (a *Core) StatusOf() Status {
	mode, st, pending := a.statusMode()
	errs, warns := a.statusDiagnostics()
	cur := a.statusCursor()
	m, mErr := a.statusMsg()
	return Status{
		Mode:       mode,
		Pending:    pending,
		Style:      st,
		Tour:       a.TourStatus(),
		Pane:       a.statusPane(),
		Restricted: a.Trust.statusMark(),
		Branch:     a.Branch,
		Errors:     errs,
		Warnings:   warns,
		Msg:        m,
		MsgErr:     mErr,
		Cursor:     cur.Cursor,
		Position:   cur.Position,
		Indent:     cur.Indent,
		Language:   cur.Language,
		Unsent:     a.Gd.statusUnsent(),
		Version:    a.build().Version,
	}
}

// statusMode is the mode the status line shows, its color and the keys of a
// command typed partly; all empty when the editor does not have the keys.
func (a *Core) statusMode() (mode string, st style.Style, pending string) {
	if a.Focus != FocusEditor || a.CurText() == nil {
		return "", "", ""
	}
	pending = a.Helix.Pending
	if pending == " " {
		pending = "space"
	}
	return a.Helix.Mode.label(), modeStyleName(a.Helix.Mode), pending
}

// statusMark is the mark of restricted mode, or nothing.
func (ts *trustState) statusMark() msg.Msg {
	if ts.Restricted {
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
	Cursor   buffer.Pos
	Position msg.Msg
	Indent   msg.Msg
	Language msg.Msg
}

// statusCursor is where the cursor is, the indentation and the language of
// the text file shown; zero when none is.
func (a *Core) statusCursor() statusCursorPart {
	t := a.sideTab()
	if t == nil || t.Kind() != TabText {
		return statusCursorPart{
			Cursor:   buffer.Pos{Row: 0, Col: 0},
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
	return statusCursorPart{Cursor: b.Cur, Position: pos, Indent: indent, Language: lang}
}

// statusUnsent is the count of the review comments not sent yet, or nothing.
func (g *gitDiff) statusUnsent() msg.Msg {
	if n := len(g.Rv.Pending); n > 0 && g.PrShown() {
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
	case a.Gd.PrShown() && !a.Gd.Rv.Sync.Text().IsZero():
		return a.Gd.Rv.Sync.Text(), false
	case !a.Gd.On:
		return a.MarkHint(), false // the keys of the marks; diff mode has them in its row of keys (DiffHelp)
	}
	return msg.Msg{Key: "", Args: nil}, false
}

// ConfirmOverlay is the confirmation now asked, as a popup.Overlay, or nil.
// The question is its Title (a message). A y/n question (confirm) has the two answers as Items; "press again to
// discard" (confirmQuit, confirmClose) has none, as the same key answers it.
// It has no place in a pane. It changes nothing. Drawing it is drawStatus's work.
func (a *Core) ConfirmOverlay() *popup.Overlay {
	var title msg.Msg
	var items []popup.Item
	switch {
	case a.Confirm != nil:
		title = a.Confirm.Prompt
		items = []popup.Item{{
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
	ov := popup.Overlay{
		Kind:   popup.OverlayConfirm,
		Pane:   "",
		At:     nil,
		Title:  title,
		Lines:  nil,
		Items:  items,
		Active: 0,
		Field:  nil,
		View:   nil,
		Hint:   msg.Msg{Key: "", Args: nil},
	}
	return &ov
}

// State is the line of a find ("/", "?"), a select ("s") or Go to
// line when it is open.
func (cl *CmdLine) State() *InputLine {
	if !cl.Open {
		return nil
	}
	cmdline := InputLine{
		Prefix: cl.prefix(),
		Text:   cl.input.Value(),
		Cursor: cl.input.Position(),
		Hint:   msg.Msg{Key: "", Args: nil},
	}
	return &cmdline
}

// State is the find bar when it is open.
func (fb *FindBar) State() *InputLine {
	if !fb.Open {
		return nil
	}
	cmdline := InputLine{
		Prefix: FindLabel(), Text: fb.Input.Value(), Cursor: fb.Input.Position(),
		Hint: msg.T("app.findhint"),
	}
	return &cmdline
}
