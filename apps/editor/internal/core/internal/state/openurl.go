package state

import (
	"errors"
	"regexp"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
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

// WebPages opens web pages in the user's browser.
type WebPages struct {
	UI     SystemPort
	Status *statusline.State
	Copy   Copies
}

// webPages is what opens web pages.
func (a *State) webPages() WebPages {
	return WebPages{UI: a.out.ui, Status: &a.status, Copy: a.Copies()}
}

// open opens url, which a language server asked to show (window/showDocument).
func (w WebPages) open(url string) []Effect {
	url = strings.TrimSpace(url)
	if !urlFullRe.MatchString(url) {
		w.Status.Fail(msg.Err1(dict.Dict.OpenBadURL, url))
		return nil
	}
	w.UI.OpenURL(URLToOpen{URL: url, CopyIfNot: false})
	return nil
}

// copyPR copies url, that of the pull request being reviewed.
func (w WebPages) copyPR(url string) {
	w.Copy.Text(url)
	w.Status.Info(msg.T1(dict.Dict.ReviewURLCopied, url))
}

// openPR opens url, that of the pull request being reviewed, in the browser. Over SSH, or
// when the opener fails, it copies the URL instead and says so (tried).
func (w WebPages) openPR(url string) { w.UI.OpenURL(URLToOpen{URL: url, CopyIfNot: true}) }

// tried shows how opening a URL went. For the pull request's URL
// (openPR) a failure copies it instead, and says so.
func (w WebPages) tried(ev OpenURLResult) {
	url := ev.Asked.URL
	switch {
	case ev.Err != nil && ev.Asked.CopyIfNot && errors.Is(ev.Err, RemoteSessionError{}):
		w.Copy.Text(url)
		w.Status.Info(msg.T1(dict.Dict.ReviewSSHCopied, url))
	case ev.Err != nil && ev.Asked.CopyIfNot:
		w.Copy.Text(url)
		w.Status.Info(msg.T1(dict.Dict.ReviewOpenFailedCopied, url))
	case errors.Is(ev.Err, RemoteSessionError{}):
		w.Status.Fail(msg.Err(dict.Dict.OpenRemote))
	case ev.Err != nil:
		w.Status.Fail(ev.Err)
	default:
		w.Status.Info(msg.T1(dict.Dict.Opened, url))
	}
}
