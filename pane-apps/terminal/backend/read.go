package backend

// ほかのペインの画面を字で読む（kisui pane read。#342）。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// 相手は名前か id で指す（app/core/server の Server.reachable。このマシンのどのワークスペース・タブのペインでもよい）。字は、serve が
// ペインごとに持つ画面の状態（internal/screen の coneko-term）から作る。色や装飾は入らない。

import (
	"errors"
	"fmt"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/screen"
)

// maxReadLines は kisui pane read --lines で遡れる scrollback の行数。serve の coneko-term が持つ scrollback
// （coneko-term の既定。GUI と同じ）がこれだけなので、多く頼まれても、あるだけを返す。
const maxReadLines = snapshotScrollback

var errBadLines = errors.New("the number of lines must not be negative")

// ReadScreen は kisui pane read。ペインの、見えている画面に、その上の scrollback を
// 新しいほうから lines 行まで足した字を返す（screen.Feed.Text）。
func (t *terminal) ReadScreen(lines int) (string, error) {
	if lines < 0 {
		return "", fmt.Errorf("%w: %d", errBadLines, lines)
	}
	s, err := t.feed.Text(min(lines, maxReadLines), t.mgr.waits.ReadScreen)
	if errors.Is(err, screen.ErrNotReady) {
		return "", fmt.Errorf("the screen of %s is not ready (much output is still being read; try again)", t.id)
	}
	if err != nil {
		return "", fmt.Errorf("cannot read the screen of %s: %w", t.id, err)
	}
	return s, nil
}
