package prhost

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Forgejo (Codeberg, or a server of one's own) and Gitea as the host of pull
// requests. The two have the same REST API for what the editor asks, but for
// the reply to a thread and its resolving (see replyThread, resolveThread).

// forgejoHost is Forgejo or Gitea as the host of the pull requests of the
// repository root is in. The API goes through `tea api`: tea finds the
// server and the repository from the remote origin of the folder and holds
// the token, so the editor reads no token and sends none. The checkout of a
// pull request is the editor's own git (checkoutPR).
//
// The ID of a Info is the number of the pull request. The ID of a Thread
// is made here (fjThreadID): the API has no threads, only comments.
//
// What Forgejo does not have as GitHub does:
//   - a thread: the comments on one line of one file are one thread, as its
//     web page shows them.
//   - the viewed mark of a file is not in its API: the editor keeps it
//     (viewedStore).
//   - resolving a thread is not in the API of Forgejo (it is in Gitea's from
//     1.26): where it is not, the editor says so.
//   - a comment on a whole file, and on a range of lines: the editor does
//     not make one for this host.
type forgejoHost struct{ root string }

// teaRun runs tea in dir and gives what it printed and what it wrote to its
// standard error; tests replace it.
var teaRun = func(dir string, stdin []byte, args ...string) ([]byte, []byte, error) {
	cmd, err := extcmd.Command(dir, "tea", args...)
	if err != nil {
		return nil, nil, err
	}
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		m := strings.TrimSpace(stderr.String())
		if m == "" {
			m = err.Error()
		}
		return out, stderr.Bytes(), fmt.Errorf("tea: %s", firstLine(m))
	}
	return out, stderr.Bytes(), nil
}

// fjRepo is the repository of the folder in an endpoint: tea puts the owner
// and the name there, from the remote. Every request has it, so one that tea
// sends with a login that is not the remote's (it falls back to the default
// login) names no repository and changes nothing.
const fjRepo = "repos/{owner}/{repo}"

// fjError is a request the server refused.
type fjError struct {
	status  int
	message string
}

func (e *fjError) Error() string {
	if e.message == "" {
		return fmt.Sprintf("Forgejo: HTTP %d", e.status)
	}
	return "Forgejo: " + e.message
}

// fjMissing reports whether err is the answer of a server that does not have
// the endpoint (or what it names).
func fjMissing(err error) bool {
	e, ok := errors.AsType[*fjError](err)
	return ok && (e.status == 404 || e.status == 405)
}

// call sends one request through tea: endpoint is the path after /api/v1/
// with its query, and body, when not nil, is sent as JSON on tea's standard
// input. It returns the body of the answer and the number of items the
// server says the whole list has (-1 when it does not say).
//
// tea prints the body whatever the status is and ends well, so it is run
// with --include, which writes the status line and the headers to its
// standard error. --remote origin: tea finds the server from the same remote
// the editor took the kind of host from.
func (h forgejoHost) call(method, endpoint string, body any) ([]byte, int, error) {
	args := []string{"api", "--remote", "origin", "--include", "--method", method}
	var stdin []byte
	if body != nil {
		stdin, _ = json.Marshal(body)
		args = append(args, "--data", "@-")
	}
	out, stderr, err := teaRun(h.root, stdin, append(args, endpoint)...)
	if bytes.Contains(stderr, []byte("falling back to login")) {
		// tea used another login: the answer is not this repository's. The
		// words before these differ by version ("no gitea login detected"
		// up to 0.14, "no login matched this repository" from 0.15)
		return nil, -1, msg.Err(dict.Dict.ForgejoNoLogin)
	}
	if err != nil {
		return nil, -1, err
	}
	status, total := fjHead(stderr)
	if status == 0 {
		return nil, -1, msg.Err(dict.Dict.ForgejoOldTea)
	}
	if status >= 400 {
		var e struct {
			Message string `json:"message"`
		}
		json.Unmarshal(out, &e)
		fjError2 := fjError{status: status, message: firstLine(e.Message)}
		return nil, -1, &fjError2
	}
	return out, total, nil
}

// fjHead reads the status and the X-Total-Count header from what tea writes
// for --include ("HTTP/2.0 200 OK", then a header on each line). The status
// is 0 when there is none, the count -1.
func fjHead(stderr []byte) (status, total int) {
	total = -1
	for l := range strings.SplitSeq(string(stderr), "\n") {
		l = strings.TrimSpace(l)
		if status == 0 && strings.HasPrefix(l, "HTTP/") {
			if f := strings.Fields(l); len(f) >= 2 {
				status, _ = strconv.Atoi(f[1])
			}
			continue
		}
		if k, v, ok := strings.Cut(l, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "X-Total-Count") {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				total = n
			}
		}
	}
	return status, total
}

// api sends a request and decodes the answer into out, when not nil.
func (h forgejoHost) api(method, endpoint string, body, out any) error {
	data, _, err := h.call(method, endpoint, body)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// fjPageSize is how many items a page is asked to have. A server may give
// fewer (its own limit), so the end of a list is not read from the size of a
// page.
const fjPageSize = 50

// fjMaxPages is the most pages one list is read for.
const fjMaxPages = 40

// fjPages reads the list at endpoint page by page and calls each with the
// items of a page, until the list ends or it has read max items. The list
// ends at the count the server gives, at an empty page, or at a page that is
// the one before again (a server that does not turn pages).
func fjPages[T any](h forgejoHost, endpoint string, max int, each func([]T)) error {
	sep := "?"
	if strings.Contains(endpoint, "?") {
		sep = "&"
	}
	seen := 0
	var before []byte
	for page := 1; page <= fjMaxPages; page++ {
		data, total, err := h.call("GET", fmt.Sprintf("%s%slimit=%d&page=%d", endpoint, sep, fjPageSize, page), nil)
		if err != nil {
			return err
		}
		if page > 1 && bytes.Equal(data, before) {
			return nil
		}
		before = data
		var items []T
		if err := json.Unmarshal(data, &items); err != nil {
			return err
		}
		each(items)
		seen += len(items)
		if len(items) == 0 || seen >= max || total >= 0 && seen >= total {
			return nil
		}
	}
	return nil
}

type fjUser struct {
	Login string `json:"login"`
}

func (u *fjUser) name() string {
	if u == nil || u.Login == "" {
		return "ghost"
	}
	return u.Login
}

// fjPull is a pull request as the API of Forgejo gives it.
type fjPull struct {
	Number  int       `json:"number"`
	Title   string    `json:"title"`
	HTMLURL string    `json:"html_url"`
	State   string    `json:"state"`
	Merged  bool      `json:"merged"`
	Draft   bool      `json:"draft"`
	User    *fjUser   `json:"user"`
	Head    *fjBranch `json:"head"`
	Base    *fjBranch `json:"base"`
}

// fjBranch is one end of a pull request.
type fjBranch struct {
	Ref    string `json:"ref"`
	Sha    string `json:"sha"`
	RepoID int64  `json:"repo_id"`
}

func (p *fjPull) head() fjBranch {
	if p.Head == nil {
		return fjBranch{Ref: "", Sha: "", RepoID: 0}
	}
	return *p.Head
}

func (p *fjPull) base() fjBranch {
	if p.Base == nil {
		return fjBranch{Ref: "", Sha: "", RepoID: 0}
	}
	return *p.Base
}

func (p *fjPull) summary() prdata.Summary {
	return prdata.Summary{
		Number:      p.Number,
		Title:       p.Title,
		HeadRefName: p.head().Ref,
		IsDraft:     p.Draft,
		ID:          "",
		Author: struct {
			Login string "json:\"login\""
		}{Login: p.User.name()},
	}
}

// info is the pull request as the editor keeps it, or an error when its base
// branch or head commit cannot be given to git.
func (p *fjPull) info() (*prdata.Info, error) {
	info := prdata.Info{
		Number:      p.Number,
		Title:       p.Title,
		URL:         p.HTMLURL,
		HeadRefOid:  p.head().Sha,
		HeadRefName: p.head().Ref,
		BaseRefName: p.base().Ref,
		IsDraft:     p.Draft,
		Host:        prdata.Forgejo,
		ID:          "",
		State:       "",
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	if p.Number > 0 {
		pr.ID = strconv.Itoa(p.Number)
	}
	switch {
	case p.Merged:
		pr.State = "MERGED"
	case p.State == "closed":
		pr.State = "CLOSED"
	default:
		pr.State = "OPEN"
	}
	pr.Author.Login = p.User.name()
	if !usablePR(pr) {
		return nil, msg.Err(dict.Dict.ForgejoBadPR)
	}
	return pr, nil
}

// openPulls returns the open pull requests of the repository, at most max of
// them: those whose head is branch, or all when branch is "".
func (h forgejoHost) openPulls(branch string, max int) ([]*fjPull, error) {
	endpoint := fjRepo + "/pulls?state=open"
	if branch != "" {
		// Forgejo filters by the head; a server that does not know the
		// parameter gives every pull request, so they are picked here too
		endpoint += "&head=" + url.QueryEscape(branch)
	}
	var pulls []*fjPull
	err := fjPages(h, endpoint, max, func(page []*fjPull) {
		for _, p := range page {
			// a pull request the server could not read is null in the list
			if p != nil && (branch == "" || p.head().Ref == branch) {
				pulls = append(pulls, p)
			}
		}
	})
	return pulls, err
}

func fjSummaries(pulls []*fjPull, err error) ([]prdata.Summary, error) {
	if err != nil {
		return nil, err
	}
	prs := make([]prdata.Summary, 0, len(pulls))
	for _, p := range pulls {
		prs = append(prs, p.summary())
	}
	return prs, nil
}

// listPRs gives at most 100 pull requests, as the list of GitHub does.
func (h forgejoHost) listPRs() ([]prdata.Summary, error) {
	prs, err := fjSummaries(h.openPulls("", 100))
	if len(prs) > 100 {
		prs = prs[:100]
	}
	return prs, err
}

func (h forgejoHost) branchPRs(branch string) ([]prdata.Summary, error) {
	return fjSummaries(h.openPulls(branch, fjPageSize*fjMaxPages))
}

func (h forgejoHost) viewPR(num int) (*prdata.Info, error) {
	if num <= 0 {
		out, err := extcmd.Run(h.root, nil, "git", "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			return nil, err
		}
		pulls, err := h.openPulls(strings.TrimSpace(string(out)), fjPageSize*fjMaxPages)
		if err != nil {
			return nil, err
		}
		if len(pulls) == 0 {
			return nil, msg.Err(dict.Dict.ForgejoNoPR)
		}
		return pulls[0].info()
	}
	var p fjPull
	if err := h.api("GET", fmt.Sprintf("%s/pulls/%d", fjRepo, num), nil, &p); err != nil {
		return nil, err
	}
	return p.info()
}

// pullPath is the endpoint of the pull request pr. Its number goes into the
// path tea is given, so it is a number and nothing else.
func (h forgejoHost) pullPath(pr *prdata.Info) (string, error) {
	if pr.Number <= 0 {
		return "", msg.Err(dict.Dict.ForgejoBadPR)
	}
	return fmt.Sprintf("%s/pulls/%d", fjRepo, pr.Number), nil
}

// fjPullRef is the ref Forgejo keeps the head of pull request num at (the
// same as GitHub's).
func fjPullRef(num int) string { return fmt.Sprintf("refs/pull/%d/head", num) }

// checkoutPR switches the folder to the branch of pr, with git: what `tea pr
// checkout` leaves is not a branch of that name (it is the remote-tracking
// branch, without a local one), and the editor takes a pull request as
// checked out by the name of the branch.
//
// A pull request from the repository itself is its branch on origin, which
// the local branch follows. One from a fork is the ref of the pull request,
// in a local branch of the name of its head that pulls from that ref (as
// `gh pr checkout` sets it up). A local branch of that name that is not this
// pull request's is left alone: that is an error.
func (h forgejoHost) checkoutPR(pr *prdata.Info) error {
	path, err := h.pullPath(pr)
	if err != nil {
		return err
	}
	var p fjPull
	if err := h.api("GET", path, nil, &p); err != nil {
		return err
	}
	branch := p.head().Ref
	// a head whose branch is gone is the ref of the pull request
	if !branchName(branch) || strings.HasPrefix(branch, "refs/") {
		return msg.Err(dict.Dict.ForgejoNoBranch)
	}
	if p.head().RepoID != 0 && p.head().RepoID == p.base().RepoID {
		return h.checkoutOwn(branch)
	}
	return h.checkoutFork(pr.Number, branch)
}

// git runs git in the folder and gives what it printed, trimmed.
func (h forgejoHost) git(args ...string) (string, error) {
	out, err := extcmd.Run(h.root, nil, "git", args...)
	return strings.TrimSpace(string(out)), err
}

// hasBranch reports whether the folder has the local branch.
func (h forgejoHost) hasBranch(branch string) bool {
	_, err := h.git("rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	return err == nil
}

// checkoutOwn switches to branch of the repository itself: the local one,
// or a new one that follows the branch on origin.
func (h forgejoHost) checkoutOwn(branch string) error {
	if h.hasBranch(branch) {
		_, err := h.git("checkout", "--quiet", branch, "--")
		return err
	}
	if _, err := h.git("fetch", "--quiet", "origin", fmt.Sprintf("+refs/heads/%s:refs/remotes/origin/%s", branch, branch)); err != nil {
		return err
	}
	_, err := h.git("checkout", "--quiet", "-b", branch, "refs/remotes/origin/"+branch)
	return err
}

// checkoutFork switches to the local branch of pull request num, which
// comes from a fork: the one that pulls from the ref of the pull request,
// or a new one made from that ref.
func (h forgejoHost) checkoutFork(num int, branch string) error {
	ref := fjPullRef(num)
	if h.hasBranch(branch) {
		if merge, _ := h.git("config", "--get", "branch."+branch+".merge"); merge != ref {
			return msg.Err1(dict.Dict.ForgejoBranchTaken, branch)
		}
		_, err := h.git("checkout", "--quiet", branch, "--")
		return err
	}
	if _, err := h.git("fetch", "--quiet", "origin", ref); err != nil {
		return err
	}
	if _, err := h.git("checkout", "--quiet", "-b", branch, "--no-track", "FETCH_HEAD"); err != nil {
		return err
	}
	// r pulls from the pull request
	if _, err := h.git("config", "branch."+branch+".remote", "origin"); err != nil {
		return err
	}
	_, err := h.git("config", "branch."+branch+".merge", ref)
	return err
}

// fetchPR fetches the ref Forgejo keeps the head of every pull request at.
func (h forgejoHost) fetchPR(pr *prdata.Info) {
	extcmd.Run(h.root, nil, "git", "fetch", "--quiet", "origin", fjPullRef(pr.Number), "refs/heads/"+pr.BaseRefName)
}

// fjReview is a review of a pull request.
type fjReview struct {
	ID            int64   `json:"id"`
	State         string  `json:"state"`
	CommitID      string  `json:"commit_id"`
	CommentsCount int     `json:"comments_count"`
	User          *fjUser `json:"user"`
}

// fjPending is the state of a review that is not sent yet. The server shows
// one only to who wrote it (and to an administrator).
const fjPending = "PENDING"

// fjComment is a comment of a review, on a line of a file. position is the
// line as it counted in the head commit when the comment was written, or
// original_position the line in the base of that commit (the commit the diff
// of the pull request started from). The server does not move them when a
// later commit moves the line. commit_id is not the commit the comment was
// written at: it is the commit that last changed the line (git blame), which
// the server looks at to tell that a line changed.
type fjComment struct {
	ID               int64     `json:"id"`
	Body             string    `json:"body"`
	User             *fjUser   `json:"user"`
	Resolver         *fjUser   `json:"resolver"`
	ReviewID         int64     `json:"pull_request_review_id"`
	Created          time.Time `json:"created_at"`
	Path             string    `json:"path"`
	CommitID         string    `json:"commit_id"`
	Position         int       `json:"position"`
	OriginalPosition int       `json:"original_position"`
	// DiffHunk is the diff of the file as it was when the comment was
	// written, from the hunk header down to the line of the comment
	DiffHunk string `json:"diff_hunk"`
	// ExtraLines is how many more lines after the line the comment is on
	// (Forgejo; Gitea has no comments on a range)
	ExtraLines int `json:"extra_lines_count"`

	// reviewCommit is the head commit the review of the comment was made at
	reviewCommit string
}

// line is the line of the comment as the server keeps it: negative for a
// line of the base.
func (c fjComment) line() int {
	if c.Position > 0 {
		return c.Position
	}
	return -c.OriginalPosition
}

// fjThreadID is the ID of the thread that starts with comment c. It holds
// what a reply needs: the comment, its review, its line and its file.
func fjThreadID(c fjComment) string {
	return fmt.Sprintf("%d:%d:%d:%s", c.ID, c.ReviewID, c.line(), c.Path)
}

// fjThreadOf reads the ID of a thread back: the first comment, its review,
// its line (negative for the base) and its file.
func fjThreadOf(id string) (comment, review int64, line int, path string, err error) {
	f := strings.SplitN(id, ":", 4)
	if len(f) == 4 {
		comment, _ = strconv.ParseInt(f[0], 10, 64)
		review, _ = strconv.ParseInt(f[1], 10, 64)
		line, _ = strconv.Atoi(f[2])
		path = f[3]
	}
	if comment <= 0 || review <= 0 || path == "" {
		return 0, 0, 0, "", msg.Err(dict.Dict.ForgejoBadPR)
	}
	return comment, review, line, path, nil
}

// loadReview reads the reviews and the comments of each, makes threads of
// the comments, and adds the viewed marks the editor keeps.
func (h forgejoHost) loadReview(pr *prdata.Info) (prdata.Review, error) {
	viewed := map[string]bool{}
	var threads []*prdata.Thread
	path, err := h.pullPath(pr)
	if err != nil {
		return prdata.Review{Viewed: viewed, Threads: threads}, err
	}
	reviews, err := h.reviews(path)
	if err != nil {
		return prdata.Review{Viewed: viewed, Threads: threads}, err
	}
	var comments []fjComment
	for _, r := range reviews {
		// a review not sent yet is not on the pull request
		if r.State == fjPending || r.CommentsCount == 0 {
			continue
		}
		var cs []fjComment
		if err := h.api("GET", fmt.Sprintf("%s/reviews/%d/comments", path, r.ID), nil, &cs); err != nil {
			return prdata.Review{Viewed: viewed, Threads: threads}, err
		}
		for _, c := range cs {
			// the commit goes to git: one that is no commit id is as none
			// (the comments are outdated, on no line)
			if commitID(r.CommitID) {
				c.reviewCommit = r.CommitID
			}
			comments = append(comments, c)
		}
	}
	threads = h.threads(pr, comments)
	viewed = viewedStoreOf(pr).load(h.root, pr)
	return prdata.Review{Viewed: viewed, Threads: threads}, nil
}

func (h forgejoHost) reviews(pullPath string) ([]fjReview, error) {
	var reviews []fjReview
	err := fjPages(h, pullPath+"/reviews", fjPageSize*fjMaxPages, func(page []fjReview) {
		reviews = append(reviews, page...)
	})
	return reviews, err
}

// threads makes review threads of comments. The API has no threads: as the
// web page of Forgejo does, the comments on one line of one file are one
// thread, in the order they were written. Comments on a line that changed
// since (they have another commit_id) are a thread of their own. The thread
// is where its first comment is (thread).
func (h forgejoHost) threads(pr *prdata.Info, comments []fjComment) []*prdata.Thread {
	slices.SortStableFunc(comments, func(a, b fjComment) int {
		return cmp.Or(a.Created.Compare(b.Created), cmp.Compare(a.ID, b.ID))
	})
	type key struct {
		path, commit string
		line         int
	}
	byKey := map[key]*prdata.Thread{}
	var threads []*prdata.Thread
	for _, c := range comments {
		k := key{path: c.Path, commit: c.CommitID, line: c.line()}
		t := byKey[k]
		if t == nil {
			t = h.thread(pr, c)
			byKey[k] = t
			threads = append(threads, t)
		}
		t.Comments = append(t.Comments, prdata.Comment{Author: c.User.name(), Body: c.Body, Created: c.Created})
	}
	return threads
}

// thread is the thread that starts with comment first, without its comments.
//
// The server keeps the line of a comment as it counted when the comment was
// written, and does not move it when a later commit moves the line: so the
// line is followed from there to the head of pr. What cannot be followed (the
// line changed since, or git cannot tell) is outdated, so a comment is not
// shown on a line it may not be about.
func (h forgejoHost) thread(pr *prdata.Info, first fjComment) *prdata.Thread {
	thread := prdata.Thread{
		ID:       fjThreadID(first),
		Path:     first.Path,
		Lines:    prline.None(prline.Head),
		Resolved: first.Resolver != nil,
		File:     false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	t := &thread
	line, extra := first.line(), max(first.ExtraLines, 0)
	side, found := prline.Head, true
	switch {
	case line == 0:
		// no line: the web page makes none of these, the API may
		t.File = true
		return t
	case line < 0:
		line, side, found = h.baseLine(pr, first)
	case first.reviewCommit != pr.HeadRefOid:
		var where lineFound
		line, where = h.followLines(first.reviewCommit, pr.HeadRefOid, first.Path, line, extra)
		found = where == lineSame
	}
	t.Outdated, t.Lines = !found, prline.None(side)
	if found {
		// the comment is on the last of its lines
		t.Lines = prline.Lines(side, line, line+extra)
	}
	return t
}

// baseLine places comment c, which is on a line of the base side: the line
// and the side its thread is shown at, and whether there is one (the thread
// is outdated without). A line the pull request does not change is a line of
// the head too (the web page lets a comment be written on either side of
// one), and is shown there, on the line it has in the head. A line the pull
// request removes stays on the base side.
//
// The line of the comment counts in the commit the diff started from when
// the comment was written, which the API does not tell. It is taken to be
// the commit the base branch of now shares with the commit of the review:
// another one when the base branch has taken in commits of the pull request
// since, or the pull request was moved to another base branch. So the place
// that is found is used only when its line is the one the comment was
// written on (sameLine).
func (h forgejoHost) baseLine(pr *prdata.Info, c fjComment) (line int, side prline.Side, found bool) {
	line = -c.line()
	extra := max(c.ExtraLines, 0)
	at, head := c.reviewCommit, pr.HeadRefOid
	base := h.mergeBase(pr, at)
	now := base // the commit the diff of the pull request starts from now
	if at != head {
		now = h.mergeBase(pr, head)
	}
	n, where := 0, lineUnknown
	switch base {
	case "":
	case now:
		n, where = h.followLines(base, head, c.Path, line, extra)
	default:
		// the base was another when the comment was written: a line that is
		// in the head is found through the commit of the review, a removed
		// one is not looked for in the base of now
		if n, where = h.followLines(base, at, c.Path, line, extra); where == lineSame {
			n, where = h.followLines(at, head, c.Path, n, extra)
		}
		if where != lineSame {
			return line, prline.Base, false
		}
	}
	switch where {
	case lineSame:
		if h.sameLine(c, head, n+extra, at == head) {
			return n, prline.Head, true
		}
		return line, prline.Base, false
	case lineGone:
		return line, prline.Base, h.sameLine(c, base, line+extra, at == head)
	case lineUnknown:
		// handled after the switch
	}
	// git cannot tell: as the server has it, while the head is the one the
	// comment was written at
	return line, prline.Base, at == head
}

// sameLine reports whether line number line of the file of comment c in
// commit is the line c was written on: the text of the two is the same. The
// server keeps the line with the comment, as the last line of diff_hunk.
// Without one (the server did not keep it) there is nothing to compare, and
// the answer is unchecked.
func (h forgejoHost) sameLine(c fjComment, commit string, line int, unchecked bool) bool {
	want, ok := fjHunkLine(c.DiffHunk)
	if !ok {
		return unchecked
	}
	out, err := extcmd.Run(h.root, nil, "git", "cat-file", "blob", commit+":"+c.Path)
	if err != nil {
		return false
	}
	lines := strings.Split(string(out), "\n")
	return line >= 1 && line <= len(lines) && strings.TrimSuffix(lines[line-1], "\r") == want
}

// fjHunkLine returns the text of the line a comment was written on, from its
// diff_hunk: the lines of the diff down to that line, each after the mark of
// its side (" ", "-" or "+"). ok is false when hunk does not end with such a
// line.
func fjHunkLine(hunk string) (text string, ok bool) {
	hunk = strings.TrimRight(hunk, "\r\n")
	last := hunk[strings.LastIndexByte(hunk, '\n')+1:]
	if last == "" || !strings.ContainsRune(" -+", rune(last[0])) || strings.HasPrefix(last, "--- ") || strings.HasPrefix(last, "+++ ") {
		return "", false
	}
	return strings.TrimSuffix(last[1:], "\r"), true
}

// mergeBase returns the commit the diff of pr started from when its head was
// commit, as the server takes it: the last commit that the base branch and
// commit share. Empty when git cannot tell.
func (h forgejoHost) mergeBase(pr *prdata.Info, commit string) string {
	if commit == "" || pr.BaseRefName == "" {
		return ""
	}
	ref := "origin/" + pr.BaseRefName
	if _, err := extcmd.Run(h.root, nil, "git", "rev-parse", "--verify", "-q", ref); err != nil {
		ref = "refs/heads/" + pr.BaseRefName
	}
	out, err := extcmd.Run(h.root, nil, "git", "merge-base", "--end-of-options", ref, commit)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// lineFound is what became of lines of a file from one commit to another.
type lineFound int

const (
	lineUnknown lineFound = iota // git cannot tell
	lineSame                     // the lines are there, not changed
	lineGone                     // a line was changed or removed, or lines came between them
)

// followLines finds the lines line to line+extra (1-based) of path in commit
// from again in commit to: where the first of them is in to, when none of
// them changed between the two. A file that was renamed is not followed.
// The diff is asked for without lines between its hunks, whatever the
// settings of git say (diff.interHunkContext): followInDiff takes every line
// of a hunk as changed.
func (h forgejoHost) followLines(from, to, path string, line, extra int) (int, lineFound) {
	if from == "" || to == "" {
		return 0, lineUnknown
	}
	out, err := extcmd.Run(h.root, nil, "git", "diff", "--no-ext-diff", "--no-textconv", "--no-color", "-U0", "--inter-hunk-context=0", "--end-of-options", from, to, "--", ":(top,literal)"+path)
	if err != nil {
		return 0, lineUnknown
	}
	if len(out) == 0 {
		// no difference: also when the file is in neither commit
		if _, err := extcmd.Run(h.root, nil, "git", "cat-file", "-e", to+":"+path); err != nil {
			return 0, lineUnknown
		}
		return line, lineSame
	}
	return followInDiff(string(out), line, extra)
}

// followInDiff does the work of followLines on text, the diff of the file
// between the two commits without lines of context.
func followInDiff(text string, line, extra int) (int, lineFound) {
	first, last := line, line+extra
	moved := 0  // how far the hunks above the lines move them
	in := false // past the first hunk header: before it are the headers of the file
	for l := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(l, "@@") {
			switch {
			case in:
			case strings.HasPrefix(l, "new file mode"):
				// the file was not there: the lines are not of this file
				return 0, lineUnknown
			case strings.HasPrefix(l, "deleted file mode"):
				return 0, lineGone
			case strings.HasPrefix(l, "Binary files "):
				// git does not compare the file as text (the attribute
				// -diff, or a NUL in it): no hunks tell what changed
				return 0, lineUnknown
			}
			continue
		}
		oldNo, oldCount, newCount, ok := hunkRange(l)
		if !ok {
			return 0, lineUnknown
		}
		in = true
		switch {
		case oldCount == 0 && oldNo < first, oldCount > 0 && oldNo+oldCount-1 < first:
			// above the lines (a hunk that only adds, adds after oldNo)
			moved += newCount - oldCount
		case oldCount == 0 && oldNo >= last, oldNo > last:
			// below the lines, and so is every hunk after it
			return first + moved, lineSame
		default:
			return 0, lineGone
		}
	}
	return first + moved, lineSame
}

// hunkRange reads a hunk header, "@@ -old[,count] +new[,count] @@": the
// first line and the number of lines of the old side, and the number of
// lines of the new side. A count left out is 1.
func hunkRange(header string) (oldNo, oldCount, newCount int, ok bool) {
	fields := strings.Fields(header)
	if len(fields) < 3 || !strings.HasPrefix(fields[1], "-") || !strings.HasPrefix(fields[2], "+") {
		return 0, 0, 0, false
	}
	side := func(f string) (no, count int, ok bool) {
		n, c, counted := strings.Cut(f[1:], ",")
		no, err := strconv.Atoi(n)
		count = 1
		if counted && err == nil {
			count, err = strconv.Atoi(c)
		}
		return no, count, err == nil
	}
	oldNo, oldCount, ok1 := side(fields[1])
	_, newCount, ok2 := side(fields[2])
	return oldNo, oldCount, newCount, ok1 && ok2
}

// replyThread adds a reply to the thread. Gitea has a request for a reply
// (from 1.27); Forgejo has not, and takes a comment added to the review of
// the first comment, on its line, as a reply (from 7.0), as its web page
// sends one. A server with neither is told of.
func (h forgejoHost) replyThread(pr *prdata.Info, id, body string) error {
	path, err := h.pullPath(pr)
	if err != nil {
		return err
	}
	comment, review, line, file, err := fjThreadOf(id)
	if err != nil {
		return err
	}
	err = h.api("POST", fmt.Sprintf("%s/comments/%d/replies", path, comment), map[string]any{"body": body}, nil)
	if !fjMissing(err) {
		return err
	}
	note := map[string]any{"body": body, "path": file}
	if line < 0 {
		note["old_position"] = -line
	} else {
		note["new_position"] = line
	}
	if err = h.api("POST", fmt.Sprintf("%s/reviews/%d/comments", path, review), note, nil); fjMissing(err) {
		return msg.Err1(dict.Dict.ForgejoNoReply, pr.URL)
	}
	return err
}

// resolveThread resolves the thread by its first comment, as the web page
// does. Only Gitea has the request (from 1.26): a server without it is told
// of.
func (h forgejoHost) resolveThread(pr *prdata.Info, id string, resolve bool) error {
	comment, _, _, _, err := fjThreadOf(id)
	if err != nil {
		return err
	}
	action := "resolve"
	if !resolve {
		action = "unresolve"
	}
	if err = h.api("POST", fmt.Sprintf("%s/pulls/comments/%d/%s", fjRepo, comment, action), nil, nil); fjMissing(err) {
		return msg.Err1(dict.Dict.ForgejoNoResolve, pr.URL)
	}
	return err
}

// setViewed keeps the mark in the editor's own notes: the API has none.
func (h forgejoHost) setViewed(pr *prdata.Info, path string, viewed bool) error {
	return viewedStoreOf(pr).set(h.root, pr, path, viewed)
}

// fjEvents are the events of a review as Forgejo names them.
var fjEvents = map[string]string{"APPROVE": "APPROVED", "REQUEST_CHANGES": "REQUEST_CHANGES", "COMMENT": "COMMENT"}

// submitReview sends the review in one request, with its comments. The
// server makes the comments one by one into a review of the user that is
// not sent yet, and then sends that review: so one the user already has
// would go out with this one (the review is not sent then), and when the
// request fails, what it left is deleted. Only a review that is known to be
// the user's is deleted: an administrator is shown those of others too, and
// may delete them.
func (h forgejoHost) submitReview(pr *prdata.Info, event, body string, threads []*prdata.Thread) error {
	path, err := h.pullPath(pr)
	if err != nil {
		return err
	}
	comments := make([]map[string]any, 0, len(threads))
	for _, t := range threads {
		switch {
		case t.File:
			return msg.Err1(dict.Dict.ForgejoNoFilePending, t.Path)
		case !t.Lines.Single():
			first, last, _ := t.Lines.On(t.Lines.Side())
			return msg.Err3(dict.Dict.ForgejoNoRangePending, t.Path, first, last)
		}
		// the server takes the line of the base as old_position and the
		// line of the head as new_position (CreatePullReviewComment)
		c := map[string]any{"path": t.Path, "body": t.Comments[0].Body}
		if line, _, ok := t.Lines.On(prline.Base); ok {
			c["old_position"] = line
		} else if line, _, ok := t.Lines.On(prline.Head); ok {
			c["new_position"] = line
		}
		comments = append(comments, c)
	}
	// the pull request moved on since it was read: the lines may not agree
	var now fjPull
	if err := h.api("GET", path, nil, &now); err != nil {
		return err
	}
	if now.head().Sha != pr.HeadRefOid {
		return msg.Err(dict.Dict.ForgejoMoved)
	}
	mine, unknown, err := h.pendingReviews(path)
	if err != nil {
		return err
	}
	if len(mine)+len(unknown) > 0 {
		return msg.Err1(dict.Dict.ForgejoPendingDraft, pr.URL)
	}
	review := map[string]any{"event": fjEvents[event], "commit_id": pr.HeadRefOid, "comments": comments}
	if body != "" {
		review["body"] = body
	}
	var sent fjReview
	if err := h.api("POST", path+"/reviews", review, &sent); err != nil {
		// the user had none before: one of the user's now is of this
		// request. One whose writer cannot be told is left (the next send
		// tells of it)
		if mine, _, lerr := h.pendingReviews(path); lerr == nil {
			for _, id := range mine {
				h.api("DELETE", fmt.Sprintf("%s/reviews/%d", path, id), nil, nil)
			}
		}
		return err
	}
	if sent.State != "" && sent.State != fjEvents[event] {
		sentBut := SentBut{Msg: msg.T2(dict.Dict.ForgejoSentAs, sent.State, pr.URL)}
		return &sentBut
	}
	return nil
}

// pendingReviews returns the reviews of pr (at pullPath) that are not sent
// yet: mine are those the user wrote, unknown those whose writer cannot be
// told (the login of the user, or of the review, cannot be read). The server
// shows those of others to an administrator: they are in neither.
func (h forgejoHost) pendingReviews(pullPath string) (mine, unknown []int64, err error) {
	reviews, err := h.reviews(pullPath)
	if err != nil {
		return nil, nil, err
	}
	reviews = slices.DeleteFunc(reviews, func(r fjReview) bool { return r.State != fjPending })
	if len(reviews) == 0 {
		return nil, nil, nil
	}
	var me fjUser
	h.api("GET", "user", nil, &me)
	for _, r := range reviews {
		switch {
		case me.Login == "" || r.User == nil || r.User.Login == "":
			unknown = append(unknown, r.ID)
		case r.User.Login == me.Login:
			mine = append(mine, r.ID)
		}
	}
	return mine, unknown, nil
}
