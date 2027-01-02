package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/browser"

// OpenExternal opens url in the browser of this machine.
func OpenExternal(url string) error { return browser.Open(url) }

// IsRemoteSession reports whether the editor runs over SSH. The TUI does not
// open a browser then (RemoteSessionError).
func IsRemoteSession() bool { return browser.Remote() }
