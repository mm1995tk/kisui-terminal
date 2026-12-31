// Package prhost reads and writes pull requests and their reviews on the
// server the repository is on: GitHub (github.go), GitLab (gitlab.go), and
// Forgejo and Gitea (forgejo.go). It runs their commands (gh, glab, tea)
// through trust, so a folder that is not trusted is restricted.
package prhost

import (
	"maps"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The host is behind prHost, and the rest of the editor reaches it only
// through the exported functions of this file.

// prHost is the place the pull requests of one repository are kept, and what
// the editor asks of it. A prHost is for one folder (prHostOf): its commands
// run there. Every method talks to the host, so it is called off the event
// loop (in an async effect).
//
// The values that cross it mean the same on every host: the State of a
// Info is OPEN, CLOSED or MERGED, the Side of a Thread is RIGHT (the
// pull request's head commit) or LEFT (its base), and the event of a review
// is APPROVE, REQUEST_CHANGES or COMMENT. The ID of a pull request and of a
// thread is the host's own, and only its host reads what is in it.
type prHost interface {
	// listPRs returns the open pull requests of the repository.
	listPRs() ([]prdata.Summary, error)
	// branchPRs returns the open pull requests whose head is branch.
	branchPRs(branch string) ([]prdata.Summary, error)
	// viewPR returns pull request num, or the current branch's when num is 0.
	viewPR(num int) (*prdata.Info, error)
	// checkoutPR switches the folder to the branch of pr.
	checkoutPR(pr *prdata.Info) error
	// fetchPR brings the head commit of pr and its base branch into the
	// local repository. Failures are ignored.
	fetchPR(pr *prdata.Info)
	// loadReview reads the review threads and the viewed files of pr.
	loadReview(pr *prdata.Info) (prdata.Review, error)
	// replyThread adds a reply to review thread id of pr.
	replyThread(pr *prdata.Info, id, body string) error
	// resolveThread resolves review thread id of pr, or reopens it when
	// resolve is false.
	resolveThread(pr *prdata.Info, id string, resolve bool) error
	// setViewed marks path of pr as viewed, or not viewed.
	setViewed(pr *prdata.Info, path string, viewed bool) error
	// submitReview sends a review of pr with the pending threads. Nothing
	// half-sent stays on the host when it fails. A review that went out
	// whole, but not as event asked, gives a SentBut.
	submitReview(pr *prdata.Info, event, body string, threads []*prdata.Thread) error
}

// SentBut is the error of a review that was sent whole, but not as it
// was asked for (GitLab can take the comments of a request for changes and
// not the request). The review is on the host and is not to be sent again:
// Msg is what to tell the user in place of the usual words.
type SentBut struct{ msg.Msg }

func (e *SentBut) Error() string { return e.Msg.String() }

// prHostOf is the host of the pull requests of the repository root is in:
// the kind of server its remote is on (prHostKindOf), GitHub when that is
// not clear.
func prHostOf(root string) prHost {
	switch prHostKindOf(root) {
	case prdata.GitLab:
		return gitlabHost{root: root}
	case prdata.Forgejo, hostGitea:
		return forgejoHost{root: root}
	}
	return githubHost{root: root}
}

// The kinds of server pull requests are kept on (settings.PRHostKinds).
// Those a pull request tells (prdata.Info.Host) are prdata's. Forgejo and
// Gitea are one host to the editor (forgejoHost): the two names are for the
// user's settings.
const (
	hostGitHub = "github"
	hostGitea  = "gitea"
)

// knownPRHosts are the hosts whose kind is known by their name.
var knownPRHosts = map[string]string{
	"github.com":   hostGitHub,
	"gitlab.com":   prdata.GitLab,
	"codeberg.org": prdata.Forgejo,
	"gitea.com":    hostGitea,
}

// prSettings is what the user's settings and the build say about pull
// requests: the kind of the hosts the user named ([pr.hosts]) and the folder
// the editor keeps its own notes of pull requests in. They are the same for
// every folder (the setting is read only from the user's own directory), so
// they are kept here and not handed to every call of prHostOf.
var prSettings struct {
	sync.Mutex
	hosts    map[string]string
	stateDir string
}

// UseSettings takes the settings of pull requests from cfg and o. It is
// called whenever the settings are read.
func UseSettings(cfg *settings.Config, o settings.Options) {
	dir, ok := paths.StateDir(o)
	if !ok {
		dir = ""
	}
	prSettings.Lock()
	defer prSettings.Unlock()
	prSettings.hosts, prSettings.stateDir = maps.Clone(cfg.PR.Hosts), dir
}

// prHostKindOf is the kind of server the remote origin of the repository in
// root is on. It is GitHub unless the host of the URL says otherwise, so a
// URL the editor cannot read, a host it does not know (GitHub Enterprise, the
// alias of an SSH host) and a folder without the remote stay with GitHub.
func prHostKindOf(root string) string {
	prSettings.Lock()
	hosts := prSettings.hosts
	prSettings.Unlock()
	return prHostKind(remoteHost(originURL(root)), hosts)
}

// prHostKind is the kind of the server at host, with named the hosts the
// user named: what the user says first, then the hosts known by name. Any
// other is GitHub. A name that only looks like GitLab (gitlab.example.com) or
// Forgejo (forgejo.example.com) is not taken as one: the URL is the
// repository's, not the user's, and the kind chooses the command that is run
// there with the user's token.
func prHostKind(host string, named map[string]string) string {
	if host == "" {
		return hostGitHub
	}
	if k, ok := named[host]; ok && slices.Contains(settings.PRHostKinds, k) {
		return k
	}
	if k, ok := knownPRHosts[host]; ok {
		return k
	}
	return hostGitHub
}

// originURL is the URL of the remote origin of the repository in root, as
// git would use it (with url.<base>.insteadOf applied), or "". `git remote
// get-url` only reads the config: it runs none of the repository's commands
// and talks to no remote, so it runs in a folder that is not trusted too.
func originURL(root string) string {
	cmd := extcmd.GitCommand("remote", "get-url", "origin")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// remoteHost is the host of the URL of a remote, in lower case and without
// the port, or "" when the URL has none (a path) or cannot be read.
func remoteHost(remote string) string {
	host := ""
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil || u.Scheme == "file" {
			return ""
		}
		host = u.Hostname()
	} else if at, _, ok := strings.Cut(remote, ":"); ok && !strings.ContainsAny(at, `/\`) {
		// the scp form, user@host:path. A path with a colon after a slash is
		// a path, as git reads it.
		host = at[strings.LastIndex(at, "@")+1:]
	}
	host = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
	for _, c := range host {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune(".-_:", c)) {
			return ""
		}
	}
	return host
}

// View returns pull request num, or the current branch's when num is 0.
// One whose base branch or head commit git would misread is an error, on
// every host.
func View(root string, num int) (*prdata.Info, error) {
	pr, err := prHostOf(root).viewPR(num)
	if err != nil {
		return nil, err
	}
	if !usablePR(pr) {
		return nil, msg.Err(dict.Dict.DiffBadPR)
	}
	return pr, nil
}

// usablePR reports whether pr's base branch and head commit can be passed to
// git as they are: the branch does not start with "-" (git would read it as
// an option) and the head is a commit id.
func usablePR(pr *prdata.Info) bool {
	return branchName(pr.BaseRefName) && commitID(pr.HeadRefOid)
}

// commitID reports whether id is the full id of a commit (40 or 64
// hexadecimal digits). A commit that comes from a host is passed to git only
// when it is one, so that git does not read it as an option.
func commitID(id string) bool {
	if n := len(id); n != 40 && n != 64 {
		return false
	}
	for _, c := range id {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	return true
}

// branchName reports whether name can be the name of a branch, by the rules
// of git check-ref-format, and does not start with "-" or "+" (so that git
// does not read it as an option or a forced refspec). The base branch of a
// pull request comes from its host and is passed to git, so a name git would
// read as something else is not used.
func branchName(name string) bool {
	if name == "" || name == "@" || strings.HasPrefix(name, "-") || strings.HasPrefix(name, "+") {
		return false
	}
	if strings.Contains(name, "..") || strings.Contains(name, "@{") || strings.Contains(name, "//") {
		return false
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") || strings.HasSuffix(name, ".") {
		return false
	}
	for part := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	for _, c := range name {
		if c < 0x20 || c == 0x7f || strings.ContainsRune(" ~^:?*[\\", c) {
			return false
		}
	}
	return true
}

// OfBranch returns the open pull requests whose head is branch.
func OfBranch(root, branch string) ([]prdata.Summary, error) {
	return prHostOf(root).branchPRs(branch)
}

// Checkout switches the folder to the branch of pr.
func Checkout(root string, pr *prdata.Info) error {
	return prHostOf(root).checkoutPR(pr)
}

// Fetch brings the pull request's head commit and its base branch into the
// local repository, so they can be compared with HEAD. Failures are ignored:
// the comparison then reports what it can. It runs only in a trusted folder
// (extcmd.RestrictedArgs refuses it otherwise): git fetch runs as the repository's
// config says.
func Fetch(root string, pr *prdata.Info) {
	prHostOf(root).fetchPR(pr)
}

// LoadReview reads the review threads and viewed files of pull request pr,
// every page of them.
func LoadReview(root string, pr *prdata.Info) (prdata.Review, error) {
	return prHostOf(root).loadReview(pr)
}

// Reply adds a reply to review thread id of pr.
func Reply(root string, pr *prdata.Info, id, body string) error {
	return prHostOf(root).replyThread(pr, id, body)
}

// Resolve resolves review thread id of pr, or reopens it when resolve
// is false.
func Resolve(root string, pr *prdata.Info, id string, resolve bool) error {
	return prHostOf(root).resolveThread(pr, id, resolve)
}

// SetViewed marks path of pull request pr as viewed, or not viewed.
func SetViewed(root string, pr *prdata.Info, path string, viewed bool) error {
	return prHostOf(root).setViewed(pr, path, viewed)
}

// Submit sends a review of pr with the pending threads. event is
// APPROVE, REQUEST_CHANGES or COMMENT. Nothing half-sent stays on the host
// when it fails.
func Submit(root string, pr *prdata.Info, event, body string, threads []*prdata.Thread) error {
	return prHostOf(root).submitReview(pr, event, body, threads)
}

// List lists the open pull requests of the repository root is in.
func List(root string) ([]prdata.Summary, error) {
	return prHostOf(root).listPRs()
}

// firstLine is the first line of s.
func firstLine(s string) string {
	before, _, _ := strings.Cut(s, "\n")
	return before
}
