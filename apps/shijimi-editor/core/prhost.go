package core

import (
	"strings"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// Pull requests and their reviews, as the editor sees them on any host. The
// host (GitHub; see github.go) is behind prHost, and the rest of the editor
// reaches it only through the functions of this file.

// prHost is the place the pull requests of one repository are kept, and what
// the editor asks of it. A prHost is for one folder (prHostOf): its commands
// run there. Every method talks to the host, so it is called off the event
// loop (in an async effect).
//
// The values that cross it mean the same on every host: the State of a
// PrInfo is OPEN, CLOSED or MERGED, the Side of a PrThread is RIGHT (the
// pull request's head commit) or LEFT (its base), and the event of a review
// is APPROVE, REQUEST_CHANGES or COMMENT. The ID of a pull request and of a
// thread is the host's own, and only its host reads what is in it.
type prHost interface {
	// listPRs returns the open pull requests of the repository.
	listPRs() ([]prSummary, error)
	// branchPRs returns the open pull requests whose head is branch.
	branchPRs(branch string) ([]prSummary, error)
	// viewPR returns pull request num, or the current branch's when num is 0.
	viewPR(num int) (*PrInfo, error)
	// checkoutPR switches the folder to the branch of pr.
	checkoutPR(pr *PrInfo) error
	// fetchPR brings the head commit of pr and its base branch into the
	// local repository. Failures are ignored.
	fetchPR(pr *PrInfo)
	// loadReview reads the review threads and the viewed files of pr.
	loadReview(pr *PrInfo) (prReviewData, error)
	// replyThread adds a reply to review thread id of pr.
	replyThread(pr *PrInfo, id, body string) error
	// resolveThread resolves review thread id of pr, or reopens it when
	// resolve is false.
	resolveThread(pr *PrInfo, id string, resolve bool) error
	// setViewed marks path of pr as viewed, or not viewed.
	setViewed(pr *PrInfo, path string, viewed bool) error
	// submitReview sends a review of pr with the pending threads. Nothing
	// half-sent stays on the host when it fails.
	submitReview(pr *PrInfo, event, body string, threads []*PrThread) error
}

// prHostOf is the host of the pull requests of the repository root is in.
// GitHub is the only one.
func prHostOf(root string) prHost {
	return githubHost{root: root}
}

// PrInfo is a pull request.
type PrInfo struct {
	// ID is the host's own id of the pull request, which the review is read
	// and written by. Empty, the pull request has no review to read.
	ID          string `json:"id"`
	Number      int    `json:"number"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	HeadRefOid  string `json:"headRefOid"`
	HeadRefName string `json:"headRefName"`
	BaseRefName string `json:"baseRefName"`
	State       string `json:"state"`
	IsDraft     bool   `json:"isDraft"`
	Author      struct {
		Login string `json:"login"`
	} `json:"author"`
}

// prSummary is a pull request as a list of them shows it.
type prSummary struct {
	ID          string `json:"id"`
	Number      int    `json:"number"`
	Title       string `json:"title"`
	HeadRefName string `json:"headRefName"`
	IsDraft     bool   `json:"isDraft"`
	Author      struct {
		Login string `json:"login"`
	} `json:"author"`
}

type prListMsg struct {
	prs   []prSummary
	right string // the right side to open the pull request picked with
	err   error
}

func listPRs(root, right string) []Effect {
	return async(func() Event {
		prs, err := prHostOf(root).listPRs()
		return prListMsg{prs: prs, right: right, err: err}
	})
}

// viewPR returns pull request num, or the current branch's when num is 0.
// One whose base branch or head commit git would misread is an error, on
// every host.
func viewPR(root string, num int) (*PrInfo, error) {
	pr, err := prHostOf(root).viewPR(num)
	if err != nil {
		return nil, err
	}
	if !usablePR(pr) {
		return nil, msg.Err("gd.badpr")
	}
	return pr, nil
}

// usablePR reports whether pr's base branch and head commit can be passed to
// git as they are: the branch does not start with "-" (git would read it as
// an option) and the head is a commit id.
func usablePR(pr *PrInfo) bool {
	if !branchName(pr.BaseRefName) {
		return false
	}
	if n := len(pr.HeadRefOid); n != 40 && n != 64 {
		return false
	}
	for _, c := range pr.HeadRefOid {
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

// branchPRs returns the open pull requests whose head is branch.
func branchPRs(root, branch string) ([]prSummary, error) {
	return prHostOf(root).branchPRs(branch)
}

// checkoutPR switches the folder to the branch of pr.
func checkoutPR(root string, pr *PrInfo) error {
	return prHostOf(root).checkoutPR(pr)
}

// fetchPR brings the pull request's head commit and its base branch into the
// local repository, so they can be compared with HEAD. Failures are ignored:
// the comparison then reports what it can. It runs only in a trusted folder
// (restrictedArgs refuses it otherwise): git fetch runs as the repository's
// config says.
func fetchPR(root string, pr *PrInfo) {
	prHostOf(root).fetchPR(pr)
}

// PrComment is one comment of a review thread.
type PrComment struct {
	Author  string
	Body    string
	Created time.Time
}

// PrThread is a review thread: comments on a line, a range of lines, or a
// whole file. Line numbers are 1-based and count in the pull request's head
// commit (Side RIGHT) or its base (LEFT).
type PrThread struct {
	ID        string // the host's own id of the thread
	Path      string
	Line      int // last line; 0 for a file comment or an outdated thread
	StartLine int // first line of a range, 0 for a single line
	Side      string
	File      bool // the subject is the whole file
	Resolved  bool
	Outdated  bool
	Pending   bool // written here and not sent yet
	Comments  []PrComment
}

// first returns the first line of the thread's range.
func (t *PrThread) first() int {
	if t.StartLine > 0 {
		return t.StartLine
	}
	return t.Line
}

// onLine reports whether the thread is shown at line (1-based) of the
// current side of a file.
func (t *PrThread) onLine(line int) bool {
	return !t.File && !t.Outdated && t.Side == "RIGHT" && t.Line == line
}

// prReviewData is what the host knows about the review of a pull request.
type prReviewData struct {
	threads []*PrThread
	viewed  map[string]bool
}

// loadReview reads the review threads and viewed files of pull request pr,
// every page of them.
func loadReview(root string, pr *PrInfo) (prReviewData, error) {
	return prHostOf(root).loadReview(pr)
}

// replyThread adds a reply to review thread id of pr.
func replyThread(root string, pr *PrInfo, id, body string) error {
	return prHostOf(root).replyThread(pr, id, body)
}

// resolveThread resolves review thread id of pr, or reopens it when resolve
// is false.
func resolveThread(root string, pr *PrInfo, id string, resolve bool) error {
	return prHostOf(root).resolveThread(pr, id, resolve)
}

// setViewed marks path of pull request pr as viewed, or not viewed.
func setViewed(root string, pr *PrInfo, path string, viewed bool) error {
	return prHostOf(root).setViewed(pr, path, viewed)
}

// submitReview sends a review of pr with the pending threads. event is
// APPROVE, REQUEST_CHANGES or COMMENT. Nothing half-sent stays on the host
// when it fails.
func submitReview(root string, pr *PrInfo, event, body string, threads []*PrThread) error {
	return prHostOf(root).submitReview(pr, event, body, threads)
}
