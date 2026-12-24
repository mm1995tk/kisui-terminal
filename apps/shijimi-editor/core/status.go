package core

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// StatusMsg is the message of the status line, and whether it is an error.
type StatusMsg struct {
	Msg msg.Msg
	Err bool
}

// Info shows a message on the status line.
func (sm *StatusMsg) Info(key string, args ...any) {
	sm.Msg, sm.Err = msg.T(key, args...), false
}

// InfoText shows a message that is already built (a Msg, or msg.S for text that
// is not translated) in the status line.
func (sm *StatusMsg) InfoText(s msg.Msg) {
	sm.Msg, sm.Err = s, false
}

// Fail shows err on the status line as an error.
func (sm *StatusMsg) Fail(err error) {
	sm.Msg, sm.Err = msg.Of(err), true
}

// Clear clears the message on the status line.
func (sm *StatusMsg) Clear() { sm.Msg = msg.Msg{Key: "", Args: nil} }

// warnConfig tells on the status line which keys of the configuration files
// were ignored because this version does not read them (they may be for a
// newer version), ws (config.Config.Warnings). The editor runs as usual.
func (sm *StatusMsg) warnConfig(ws []config.Problem) {
	if len(ws) > 0 {
		sm.Msg, sm.Err = msg.T("config.warn.ignored", config.Summary(ws)), true
	}
}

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
		Restricted: a.Trust.StatusMark(),
		Branch:     a.Repo.Branch,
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
	return a.Helix.Mode.Label(), modeStyleName(a.Helix.Mode), pending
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
	for _, d := range a.Lsp.Diagnostics(t.Buf.Path) {
		switch lspdata.SeverityOf(d.Severity) {
		case lspdata.SeverityError:
			errs++
		case lspdata.SeverityWarning:
			warns++
		case lspdata.SeverityInfo, lspdata.SeverityHint:
			// not counted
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

// statusMsg is the message of the status line and whether it is an error.
func (a *Core) statusMsg() (msg.Msg, bool) {
	switch {
	case a.ConfirmOverlay() != nil:
		// the confirmation is an Overlay, drawn over the status line
	case !a.Status.Msg.IsZero():
		return a.Status.Msg, a.Status.Err
	case a.Gd.PrShown() && !a.Review.Sync.Text().IsZero():
		return a.Review.Sync.Text(), false
	case !a.Gd.On:
		return a.MarkHint(), false // the keys of the marks; diff mode has them in its row of keys (DiffHelp)
	}
	return msg.Msg{Key: "", Args: nil}, false
}
