package backend

// ほかのペインに文字・キーを送り、閉じる（kisui pane send / keys / close。#341）。設計は docs/design/gui-protocol.md の
// 「ペインの中のコマンド」。
//
// 相手は名前か id で指す（app/core/server の Server.reachable。このマシンのどのワークスペース・タブのペインでもよい）。フォーカスは移さない。
// 送る文字とキーは、相手のプログラムが今どのモードか（bracketed paste・カーソルキーのアプリケーションモード）に合わせて
// バイト列にする。モードは PTY の出力から拾う（outscan.Modes）。

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/input"
)

var errPaneEnded = errors.New("the program of the pane has ended")

// SendText は kisui pane send。text を打ち、Enter を押す。相手のプログラムが bracketed paste を有効にしていれば、
// 貼り付けとして送る。打てない文字があれば、何も送らずに断る。
func (t *terminal) SendText(text string) error {
	typed, err := input.NewText(text)
	if err != nil {
		return err
	}
	t.inputMu.Lock()
	defer t.inputMu.Unlock()
	t.mu.Lock()
	paste := t.modes.BracketedPaste()
	t.mu.Unlock()
	return t.typeIn(typed.Chunks(paste))
}

// SendKeys は kisui pane keys。keys（キーの名前）を順に押す。1 つでも知らない名前があれば、何も送らずに断る。
func (t *terminal) SendKeys(keys []string) error {
	pressed, err := input.NewKeys(keys)
	if err != nil {
		return err
	}
	t.inputMu.Lock()
	defer t.inputMu.Unlock()
	t.mu.Lock()
	app := t.modes.AppCursor()
	t.mu.Unlock()
	return t.typeIn(pressed.Chunks(app))
}

// typeIn は chunks を順に PTY に書く（間に input.Gap を置く）。inputMu を持って呼ぶ。
func (t *terminal) typeIn(chunks [][]byte) error {
	if !t.isAlive() {
		return fmt.Errorf("%w: %s", errPaneEnded, t.id)
	}
	ptmx, _ := t.proc()
	for i, b := range chunks {
		if i > 0 {
			time.Sleep(input.Gap)
		}
		// 期限は *os.File に付くので、同じ PTY への GUI の書き（term.input）にも当たる。GUI の側は writeInput で書き直す
		_ = ptmx.SetWriteDeadline(time.Now().Add(t.mgr.waits.SendWrite)) // 読まれない PTY で止まり続けないように（できなければそのまま）
		_, err := ptmx.Write(b)
		_ = ptmx.SetWriteDeadline(time.Time{})
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return fmt.Errorf("the program of the pane does not read its input: %s", t.id)
		}
		if err != nil {
			return fmt.Errorf("%w: %s", errPaneEnded, t.id)
		}
	}
	return nil
}
