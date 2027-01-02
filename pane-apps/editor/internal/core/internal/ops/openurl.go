package ops

import (
	"errors"
	"regexp"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

var urlFullRe = regexp.MustCompile(`^https?://\S+$`)

// WebPages opens web pages in the user's browser.
type WebPages struct {
	ui     event.SystemPort
	status *statusline.State
	copy   Copies
}

// NewWebPages is what opens web pages with the browser of ui.
func NewWebPages(ui event.SystemPort, status *statusline.State, copies Copies) WebPages {
	return WebPages{ui: ui, status: status, copy: copies}
}

// Open opens url, which a language server asked to show (window/showDocument).
func (w WebPages) Open(url string) []event.Effect {
	url = strings.TrimSpace(url)
	if !urlFullRe.MatchString(url) {
		w.status.Fail(msg.Err1(dict.Dict.OpenBadURL, url))
		return nil
	}
	w.ui.OpenURL(event.URLToOpen{URL: url, CopyIfNot: false})
	return nil
}

// CopyPR copies url, that of the pull request being reviewed.
func (w WebPages) CopyPR(url string) {
	w.copy.Text(url)
	w.status.Info(msg.T1(dict.Dict.ReviewURLCopied, url))
}

// OpenPR opens url, that of the pull request being reviewed, in the browser. Over SSH, or
// when the opener fails, it copies the URL instead and says so (Tried).
func (w WebPages) OpenPR(url string) { w.ui.OpenURL(event.URLToOpen{URL: url, CopyIfNot: true}) }

// Tried shows how opening a URL went. For the pull request's URL
// (OpenPR) a failure copies it instead, and says so.
func (w WebPages) Tried(ev event.OpenURLResult) {
	url := ev.Asked.URL
	switch {
	case ev.Err != nil && ev.Asked.CopyIfNot && errors.Is(ev.Err, event.RemoteSessionError{}):
		w.copy.Text(url)
		w.status.Info(msg.T1(dict.Dict.ReviewSSHCopied, url))
	case ev.Err != nil && ev.Asked.CopyIfNot:
		w.copy.Text(url)
		w.status.Info(msg.T1(dict.Dict.ReviewOpenFailedCopied, url))
	case errors.Is(ev.Err, event.RemoteSessionError{}):
		w.status.Fail(msg.Err(dict.Dict.OpenRemote))
	case ev.Err != nil:
		w.status.Fail(ev.Err)
	default:
		w.status.Info(msg.T1(dict.Dict.Opened, url))
	}
}
