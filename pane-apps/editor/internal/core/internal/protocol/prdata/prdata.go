// Package prdata is the values the code hosts and the editor speak of when a
// pull request is compared with and reviewed: the pull request, its review
// threads and their comments, the files viewed, and how the local HEAD stands
// against its head commit. It has none of the connection they come over:
// external/prhost reads them from GitHub, GitLab and Forgejo and sends them there.
package prdata

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
)

// The kinds of server a pull request is on (Info.Host), but for GitHub.
const (
	GitLab  = "gitlab"
	Forgejo = "forgejo" // Forgejo and Gitea are one host to the editor
)

// Info is a pull request.
type Info struct {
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
	// Host is the kind of server the pull request is on when it is not
	// GitHub (GitLab, or Forgejo for Forgejo and Gitea), for the words
	// and the limits that differ by host. Empty is GitHub.
	Host string `json:"-"`
}

// Summary is a pull request as a list of them shows it.
type Summary struct {
	ID          string `json:"id"`
	Number      int    `json:"number"`
	Title       string `json:"title"`
	HeadRefName string `json:"headRefName"`
	IsDraft     bool   `json:"isDraft"`
	Author      struct {
		Login string `json:"login"`
	} `json:"author"`
}

// Comment is one comment of a review thread.
type Comment struct {
	Author  string
	Body    string
	Created time.Time
}

// Thread is a review thread: comments on a line, a range of lines, or a
// whole file. Lines says which lines, and of which side of the diff: the
// pull request's head commit or its base, which number their lines apart.
// external/prhost reads and writes it through prline too, so a line number is
// never used without its side.
type Thread struct {
	ID       string // the host's own id of the thread
	Path     string
	Lines    prline.Range // no line for a file comment or an outdated thread
	File     bool         // the subject is the whole file
	Resolved bool
	Outdated bool
	Pending  bool // written here and not sent yet
	Comments []Comment
}

// MarkAt reports whether the mark of the thread is shown at l, one line of
// one side of the diff: the last line of the thread's lines.
func (t *Thread) MarkAt(l prline.Range) bool {
	return !t.File && !t.Outdated && t.Lines.HasLine() && t.Lines.End() == l
}

// Review is what the host knows about the review of a pull request.
type Review struct {
	Threads []*Thread
	Viewed  map[string]bool
}
