package core

import (
	"errors"
	"regexp"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// OpenURLResult is what a UI that tried to open a URL (the Port's OpenURL)
// tells the core afterwards. Err is nil when it opened.
type OpenURLResult struct {
	URL string
	Err error
}

// ErrRemoteSession is the Err of an OpenURLResult when the UI did not try: the
// editor runs over SSH, where a browser opened here would not appear on the
// user's screen.
var ErrRemoteSession = errors.New("remote session")

var urlFullRe = regexp.MustCompile(`^https?://\S+$`)

// openURL opens url, which a language server asked to show (window/showDocument).
func (a *Core) openURL(url string) []Effect {
	a.copyOnOpenFail = ""
	url = strings.TrimSpace(url)
	if !urlFullRe.MatchString(url) {
		a.Status.Fail(msg.Err("open.badurl", url))
		return nil
	}
	a.port.OpenURL(url)
	return nil
}

// copyPRURL copies the URL of the pull request being reviewed.
func (a *Core) copyPRURL() []Effect {
	a.CopyText(a.Gd.Pr.URL)
	a.Status.Info("rv.urlcopied", a.Gd.Pr.URL)
	return nil
}

// openPRURL opens the pull request in the browser. Over SSH, or when the
// opener fails, it copies the URL instead and says so.
func (a *Core) openPRURL() []Effect {
	url := a.Gd.Pr.URL
	a.copyOnOpenFail = url
	a.port.OpenURL(url)
	return nil
}

// handleOpenURLResult shows how opening a URL went. For the pull request's URL
// (openPRURL) a failure copies it instead, and says so.
func (a *Core) handleOpenURLResult(ev OpenURLResult) []Effect {
	copyOnFail := a.copyOnOpenFail == ev.URL
	a.copyOnOpenFail = ""
	switch {
	case ev.Err != nil && copyOnFail && errors.Is(ev.Err, ErrRemoteSession):
		a.CopyText(ev.URL)
		a.Status.Info("rv.sshcopied", ev.URL)
	case ev.Err != nil && copyOnFail:
		a.CopyText(ev.URL)
		a.Status.Info("rv.openfailedcopied", ev.URL)
	case errors.Is(ev.Err, ErrRemoteSession):
		a.Status.Fail(msg.Err("open.remote"))
	case ev.Err != nil:
		a.Status.Fail(ev.Err)
	default:
		a.Status.Info("app.opened", ev.URL)
	}
	return nil
}
