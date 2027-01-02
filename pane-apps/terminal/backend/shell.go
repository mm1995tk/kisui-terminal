package backend

// どのシェルで始めるか（#485）。Window が渡したシェル（実行できるファイルのパス。~/x も書ける。引数は書けない）か、このマシンの既定。
//
// このマシンの既定は、[server] shell（このマシンの設定ファイル。apphost.TerminalHost.ConfiguredShell）、無ければ・実行できなければ
// $SHELL、それも無ければ /bin/sh。どれも、始めるたびに確かめる（ファイルは、設定を読んだあとにも消える・できる）。

import (
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/pty"
)

// defaultShell は、このマシンの既定のシェル。[server] shell が実行できるファイルでなければ（無い、実行の許可が無い）、
// ログに警告を出して $SHELL で始める（設定の間違い 1 つで、ターミナルを 1 つも開けなくしないため）。
func (m *manager) defaultShell() string {
	sh := m.host.ConfiguredShell()
	if sh == "" {
		return pty.DefaultShell()
	}
	path, err := settings.ShellPath(sh)
	m.mu.Lock()
	defer m.mu.Unlock()
	if err == nil {
		m.warnedShell = ""
		return path
	}
	if m.warnedShell != path { // 同じ間違いは 1 度だけ書く（ターミナルを始めるたびに書かない）
		m.warnedShell = path
		m.log.Warn("[server] shell cannot be run; starting $SHELL instead", "shell", path, "instead", pty.DefaultShell())
	}
	return pty.DefaultShell()
}

// AskedShell は、Window が渡したシェル asked で始めるシェル。使えなければ断る（Window で選んだ値なので、Window に理由を出せる）。
// ただし、このマシンの [server] shell と同じファイルなら、断らずにこのマシンの既定にする。手元のマシンでは、Window が [server] shell を
// そのまま渡すので、ここで断ると「[server] shell が使えなくても始める」にならない。
func (m *manager) AskedShell(asked string) (string, error) {
	if asked == "" {
		return m.defaultShell(), nil
	}
	path, err := settings.ShellPath(asked)
	if err == nil {
		return path, nil
	}
	if sh := m.host.ConfiguredShell(); sh != "" {
		if own, _ := settings.ShellPath(sh); own == path {
			return m.defaultShell(), nil
		}
	}
	return "", shellError(path)
}

// shellError は、Window が渡したシェルが使えないときの返事。path は確かめたパス。
func shellError(path string) *apphost.Error {
	e := apphost.Errorf(apphost.CodeInvalidParams, "the shell is not a file that can be run: %s", path)
	e.Data, _ = json.Marshal(map[string]any{"reason": "shell", "shell": path})
	return e
}

// RememberedShell は、覚えていたシェル v（空なら無し）で始めるシェル。使えなければ、このマシンの既定。
func (m *manager) RememberedShell(v string) string {
	if v == "" {
		return m.defaultShell()
	}
	path, err := settings.ShellPath(v)
	if err != nil {
		m.log.Warn("the shell of the workspace cannot be run; starting the default shell", "shell", path)
		return m.defaultShell()
	}
	return path
}
