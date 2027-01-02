package shape

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Status は状態行。文言は言語を決めていない msg.Msg で持つ。左（モード・領域・ブランチ・診断・メッセージ）と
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
	Keys   bool    // Msg がキーの一覧（「キー:名前」の並び）

	Cursor   buffer.Pos // カーソルの位置
	Position msg.Msg    // 「行:桁」に複数カーソルと選択の文字数を足したもの
	Indent   msg.Msg    // 字下げの種類
	Language msg.Msg    // 言語と言語サーバーの状態
	Unsent   msg.Msg    // 未送信のレビューコメントの数
	Version  string     // shj の版
}

// StatusShown is the status line as a UI with parts of its own for it shows it:
// Status in words of the language of the person.
type StatusShown struct {
	Mode     string      // "" while the editor does not have the keys
	Style    style.Style // the color of the mode
	Pending  string      // the keys typed so far
	Tour     string
	Marks    []string // what is so of the folder and the pane: restricted, the name of the area with the keys
	Branch   string
	Errors   int
	Warnings int
	Msg      string
	MsgErr   bool
	Keys     []view.Hint // in place of Msg
	Facts    []string    // at the right end: the unsent comments, the place, the indentation, the language, the version
}

// Shown is s in words.
func (s Status) Shown() StatusShown {
	said := func(ms ...msg.Msg) []string {
		var out []string
		for _, m := range ms {
			if text := strings.TrimSpace(Say(m)); text != "" {
				out = append(out, text)
			}
		}
		return out
	}
	var keys []view.Hint
	text := strings.TrimSpace(Say(s.Msg))
	if s.Keys {
		keys, text = HintsIn(s.Msg), ""
	}
	pending := s.Pending
	if rest, ok := strings.CutPrefix(pending, "space"); ok {
		pending = KeyName("space") + rest
	}
	return StatusShown{
		Mode: s.Mode, Style: s.Style, Pending: pending, Tour: Say(s.Tour), Marks: said(s.Restricted, s.Pane),
		Branch: cells.Visible(s.Branch), Errors: s.Errors, Warnings: s.Warnings, Msg: text, MsgErr: s.MsgErr, Keys: keys,
		Facts: said(s.Unsent, s.Position, s.Indent, s.Language, msg.S(s.Version)),
	}
}

// modeStyleName is the name of the color of the mode m in the status line.
func modeStyleName(m editkeys.Mode) style.Style {
	switch m {
	case editkeys.Insert:
		return style.StyleModeInsert
	case editkeys.Select:
		return style.StyleModeSelect
	case editkeys.Normal:
		// handled after the switch
	}
	return style.StyleModeNormal
}

// ModeStatus is the mode the status line shows while the editor has the keys, its
// color and the keys of a command typed partly.
func ModeStatus(ks *editkeys.State) (mode string, st style.Style, pending string) {
	return ks.Mode().Label(), modeStyleName(ks.Mode()), ks.Pending()
}

// FocusName is the name of the area other than the editor that has the keys.
func FocusName(f regions.Focus) msg.Msg {
	switch f {
	case regions.FocusExplorer:
		return msg.T(dict.Dict.PaneTree)
	case regions.FocusChanges:
		return msg.T(dict.Dict.PaneChanges)
	case regions.FocusTerminal:
		return msg.T(dict.Dict.PaneTerminal)
	case regions.FocusEditor:
		// the editor names no pane
	}
	return msg.S("")
}

// CountProblems counts the errors and warnings among ds.
func CountProblems(ds []lspdata.Diagnostic) (errs, warns int) {
	for _, d := range ds {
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

// CursorStatus is what the status line says of the text b: where its cursors are and
// how much is selected, and how it is indented.
func CursorStatus(b *buffer.Buffer) (position, indent msg.Msg) {
	indent = msg.T1(dict.Dict.IndentSpaces, b.IndentWidth())
	if b.IndentUnit() == "\t" {
		indent = msg.T(dict.Dict.IndentTab)
	}
	position = msg.S(fmt.Sprintf("%d:%d", b.Cur.Row+1, b.VisualCol(b.Cur)+1))
	if b.HasExtra() {
		position = msg.T1(dict.Dict.Cursors, len(b.Extra())+1).Add(position)
	}
	if sel := b.SelectedText(); sel != "" {
		position = position.Add(msg.T1(dict.Dict.Selected, len([]rune(sel))))
	}
	return position, indent
}
