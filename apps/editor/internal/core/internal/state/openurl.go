package state

import (
	"errors"
	"regexp"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// URLToOpen is a URL the core asks the UI to open (the Port's OpenURL).
// CopyIfNot says that it is copied when it does not open.
type URLToOpen struct {
	URL       string
	CopyIfNot bool
}

// OpenURLResult is what a UI that tried to open a URL (the Port's OpenURL)
// tells the core afterwards: the URL as it was asked, and how it went. Err is
// nil when it opened.
type OpenURLResult struct {
	Asked URLToOpen
	Err   error
}

// RemoteSessionError is the Err of an OpenURLResult when the UI did not try: the
// editor runs over SSH, where a browser opened here would not appear on the
// user's screen.
type RemoteSessionError struct{}

func (RemoteSessionError) Error() string { return "remote session" }

var urlFullRe = regexp.MustCompile(`^https?://\S+$`)

// openURL opens url, which a language server asked to show (window/showDocument).
func (a *State) openURL(url string) []Effect {
	url = strings.TrimSpace(url)
	if !urlFullRe.MatchString(url) {
		a.status.Fail(msg.Err1(dict.Dict.OpenBadURL, url))
		return nil
	}
	a.out.ui.OpenURL(URLToOpen{URL: url, CopyIfNot: false})
	return nil
}

// copyPRURL copies the URL of the pull request being reviewed.
func (a *State) copyPRURL() []Effect {
	a.Copies().Text(a.desk.Diff().Pr().URL)
	a.status.Info(msg.T1(dict.Dict.ReviewURLCopied, a.desk.Diff().Pr().URL))
	return nil
}

// openPRURL opens the pull request in the browser. Over SSH, or when the
// opener fails, it copies the URL instead and says so.
func (a *State) openPRURL() []Effect {
	a.out.ui.OpenURL(URLToOpen{URL: a.desk.Diff().Pr().URL, CopyIfNot: true})
	return nil
}

// handleOpenURLResult shows how opening a URL went. For the pull request's URL
// (openPRURL) a failure copies it instead, and says so.
func (a *State) handleOpenURLResult(ev OpenURLResult) []Effect {
	url := ev.Asked.URL
	switch {
	case ev.Err != nil && ev.Asked.CopyIfNot && errors.Is(ev.Err, RemoteSessionError{}):
		a.Copies().Text(url)
		a.status.Info(msg.T1(dict.Dict.ReviewSSHCopied, url))
	case ev.Err != nil && ev.Asked.CopyIfNot:
		a.Copies().Text(url)
		a.status.Info(msg.T1(dict.Dict.ReviewOpenFailedCopied, url))
	case errors.Is(ev.Err, RemoteSessionError{}):
		a.status.Fail(msg.Err(dict.Dict.OpenRemote))
	case ev.Err != nil:
		a.status.Fail(ev.Err)
	default:
		a.status.Info(msg.T1(dict.Dict.Opened, url))
	}
	return nil
}
