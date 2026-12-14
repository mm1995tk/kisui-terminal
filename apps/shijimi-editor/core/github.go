package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/diff"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// External commands (git, gh) and the GitHub pull request data they return.

// PrInfo is a pull request as `gh pr view --json prFields` reports it.
type PrInfo struct {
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

const prFields = "id,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author"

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

// gitSafeConfig goes before the arguments of every git the editor runs. Many of
// them run without the user typing git (the status of the file tree, the diff,
// the list of files), so a command named in the repository's config
// (core.fsmonitor) is not run.
var gitSafeConfig = []string{"-c", "core.fsmonitor=false"}

// gitCommand is how the editor starts git: every git goes through it, so
// gitSafeConfig is added in one place.
func gitCommand(args ...string) *exec.Cmd {
	return exec.Command("git", append(append([]string{}, gitSafeConfig...), args...)...)
}

// command is the command name (git, gh, or another) with args to run in dir. In
// a folder that is not trusted, git and gh run with its restriction (see
// restrictedArgs), or not at all (the error).
func command(dir, name string, args ...string) (*exec.Cmd, error) {
	r, restricted := restrictionOf(dir)
	withEnv := false
	if restricted {
		var err error
		if args, withEnv, err = restrictedArgs(name, args); err != nil {
			return nil, err
		}
	}
	var cmd *exec.Cmd
	if name == "git" {
		cmd = gitCommand(args...)
	} else {
		cmd = exec.Command(name, args...)
	}
	cmd.Dir = dir
	if withEnv {
		cmd.Env = append(os.Environ(), r.env()...)
	}
	return cmd, nil
}

func run(dir string, stdin []byte, name string, args ...string) ([]byte, error) {
	cmd, err := command(dir, name, args...)
	if err != nil {
		return nil, err
	}
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("%s: %s", name, FirstLine(msg))
	}
	return out, nil
}

func listPRs(root, right string) []Effect {
	return async(func() Event {
		out, err := run(root, nil, "gh", "pr", "list", "--limit", "100", "--json", "number,title,headRefName,isDraft,author")
		if err != nil {
			return prListMsg{err: err}
		}
		var prs []prSummary
		err = json.Unmarshal(out, &prs)
		return prListMsg{prs: prs, right: right, err: err}
	})
}

// viewPR returns pull request num, or the current branch's when num is 0.
func viewPR(root string, num int) (*PrInfo, error) {
	args := []string{"pr", "view"}
	if num > 0 {
		args = append(args, fmt.Sprint(num))
	}
	out, err := run(root, nil, "gh", append(args, "--json", prFields)...)
	if err != nil {
		return nil, err
	}
	var pr PrInfo
	if err := json.Unmarshal(out, &pr); err != nil {
		return nil, err
	}
	if !usablePR(&pr) {
		return nil, msg.Err("gd.badpr")
	}
	return &pr, nil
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
// pull request comes from GitHub and is passed to git, so a name git would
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
	out, err := run(root, nil, "gh", "pr", "list", "--head", branch, "--json", "number,title,headRefName,isDraft,author")
	if err != nil {
		return nil, err
	}
	var prs []prSummary
	err = json.Unmarshal(out, &prs)
	return prs, err
}

// PrSync is how the local HEAD stands against the pull request's head commit.
type PrSync struct {
	Known  bool // the head commit is available locally
	Ahead  int  // local commits not in the pull request
	Behind int  // pull request commits not in HEAD
	// NotFetched: the pull request was not fetched (the folder is not
	// trusted), so the comparison uses what the repository had: the base may
	// be old, and the head may be missing (Known false)
	NotFetched bool
}

// text is the status line note for the state, or "" when they agree. Not
// fetching comes first: the list of changes itself may differ from the pull
// request's, and r does not pull until the folder is trusted.
func (s PrSync) text() msg.Msg {
	switch {
	case s.NotFetched && !s.Known:
		return msg.T("gh.notfetched.nohead")
	case s.NotFetched:
		return msg.T("gh.notfetched.stale")
	case !s.Known:
		return msg.Msg{}
	case s.Ahead > 0 && s.Behind > 0:
		return msg.T("gh.diverged")
	case s.Behind > 0:
		return msg.T("gh.prupdated")
	case s.Ahead > 0:
		return msg.T("gh.unpushed", s.Ahead)
	}
	return msg.Msg{}
}

// fetchPR brings the pull request's head commit and its base branch into the
// local repository, so they can be compared with HEAD. Failures are ignored:
// the comparison then reports what it can. It runs only in a trusted folder
// (restrictedArgs refuses it otherwise): git fetch runs as the repository's
// config says.
func fetchPR(root string, pr *PrInfo) {
	run(root, nil, "git", "fetch", "--quiet", "origin", fmt.Sprintf("refs/pull/%d/head", pr.Number), "refs/heads/"+pr.BaseRefName)
}

// SyncWith compares HEAD with the pull request's head commit oid.
func SyncWith(root, oid string) PrSync {
	if _, err := run(root, nil, "git", "cat-file", "-e", oid+"^{commit}"); err != nil {
		return PrSync{}
	}
	out, err := run(root, nil, "git", "rev-list", "--left-right", "--count", "HEAD..."+oid)
	if err != nil {
		return PrSync{}
	}
	var s PrSync
	if _, err := fmt.Sscan(string(out), &s.Ahead, &s.Behind); err != nil {
		return PrSync{}
	}
	s.Known = true
	return s
}

// ghRun runs gh for gql; tests replace it.
var ghRun = run

// gql runs a GraphQL query through gh and decodes the "data" member into out.
func gql(root, query string, vars map[string]any, out any) error {
	req, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	data, err := ghRun(root, req, "gh", "api", "graphql", "--input", "-")
	if err != nil {
		return err
	}
	var resp struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return err
	}
	if len(resp.Errors) > 0 {
		return fmt.Errorf("GitHub: %s", resp.Errors[0].Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(resp.Data, out)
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
	ID        string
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

// prReviewData is what GitHub knows about the review of a pull request.
type prReviewData struct {
	threads []*PrThread
	viewed  map[string]bool
}

const threadsQuery = `query($id: ID!, $after: String) {
  node(id: $id) {
    ... on PullRequest {
      reviewThreads(first: 100, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes {
          id path line startLine diffSide isResolved isOutdated subjectType
          comments(first: 100) { nodes { body createdAt author { login } } }
        }
      }
    }
  }
}`

const filesQuery = `query($id: ID!, $after: String) {
  node(id: $id) {
    ... on PullRequest {
      files(first: 100, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes { path viewerViewedState }
      }
    }
  }
}`

type pageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

// pageVars returns the variables for the page after cursor ("" = the first).
func pageVars(id, cursor string) map[string]any {
	v := map[string]any{"id": id}
	if cursor != "" {
		v["after"] = cursor
	}
	return v
}

// loadReview reads the review threads and viewed files of pull request pr,
// every page of them.
func loadReview(root string, pr *PrInfo) (prReviewData, error) {
	d := prReviewData{viewed: map[string]bool{}}
	for cursor := ""; ; {
		var resp struct {
			Node struct {
				ReviewThreads struct {
					PageInfo pageInfo `json:"pageInfo"`
					Nodes    []struct {
						ID          string `json:"id"`
						Path        string `json:"path"`
						Line        *int   `json:"line"`
						StartLine   *int   `json:"startLine"`
						DiffSide    string `json:"diffSide"`
						IsResolved  bool   `json:"isResolved"`
						IsOutdated  bool   `json:"isOutdated"`
						SubjectType string `json:"subjectType"`
						Comments    struct {
							Nodes []struct {
								Body      string    `json:"body"`
								CreatedAt time.Time `json:"createdAt"`
								Author    *struct {
									Login string `json:"login"`
								} `json:"author"`
							} `json:"nodes"`
						} `json:"comments"`
					} `json:"nodes"`
				} `json:"reviewThreads"`
			} `json:"node"`
		}
		if err := gql(root, threadsQuery, pageVars(pr.ID, cursor), &resp); err != nil {
			return d, err
		}
		rt := resp.Node.ReviewThreads
		for _, n := range rt.Nodes {
			t := &PrThread{ID: n.ID, Path: n.Path, Side: n.DiffSide, Resolved: n.IsResolved, Outdated: n.IsOutdated, File: n.SubjectType == "FILE"}
			if n.Line != nil {
				t.Line = *n.Line
			} else if !t.File {
				t.Outdated = true
			}
			if n.StartLine != nil && *n.StartLine != t.Line {
				t.StartLine = *n.StartLine
			}
			for _, c := range n.Comments.Nodes {
				who := "ghost"
				if c.Author != nil {
					who = c.Author.Login
				}
				t.Comments = append(t.Comments, PrComment{Author: who, Body: c.Body, Created: c.CreatedAt})
			}
			if len(t.Comments) > 0 {
				d.threads = append(d.threads, t)
			}
		}
		if !rt.PageInfo.HasNextPage {
			break
		}
		cursor = rt.PageInfo.EndCursor
	}
	for cursor := ""; ; {
		var resp struct {
			Node struct {
				Files struct {
					PageInfo pageInfo `json:"pageInfo"`
					Nodes    []struct {
						Path   string `json:"path"`
						Viewed string `json:"viewerViewedState"`
					} `json:"nodes"`
				} `json:"files"`
			} `json:"node"`
		}
		if err := gql(root, filesQuery, pageVars(pr.ID, cursor), &resp); err != nil {
			return d, err
		}
		fs := resp.Node.Files
		for _, f := range fs.Nodes {
			if f.Viewed == "VIEWED" {
				d.viewed[f.Path] = true
			}
		}
		if !fs.PageInfo.HasNextPage {
			break
		}
		cursor = fs.PageInfo.EndCursor
	}
	return d, nil
}

// replyThread adds a reply to review thread id.
func replyThread(root, id, body string) error {
	return gql(root, `mutation($id: ID!, $body: String!) {
  addPullRequestReviewThreadReply(input: {pullRequestReviewThreadId: $id, body: $body}) { comment { id } }
}`, map[string]any{"id": id, "body": body}, nil)
}

// resolveThread resolves review thread id, or reopens it when resolve is false.
func resolveThread(root, id string, resolve bool) error {
	m := "resolveReviewThread"
	if !resolve {
		m = "unresolveReviewThread"
	}
	return gql(root, `mutation($id: ID!) { `+m+`(input: {threadId: $id}) { thread { id } } }`, map[string]any{"id": id}, nil)
}

// setViewed marks path of pull request pr as viewed, or not viewed.
func setViewed(root string, pr *PrInfo, path string, viewed bool) error {
	m := "markFileAsViewed"
	if !viewed {
		m = "unmarkFileAsViewed"
	}
	return gql(root, `mutation($id: ID!, $path: String!) { `+m+`(input: {pullRequestId: $id, path: $path}) { clientMutationId } }`,
		map[string]any{"id": pr.ID, "path": path}, nil)
}

// submitReview sends a review of pr with the pending threads. event is
// APPROVE, REQUEST_CHANGES or COMMENT. The review is created as a draft,
// filled, then submitted; on any failure the draft is deleted, so nothing
// half-sent stays on GitHub.
func submitReview(root string, pr *PrInfo, event, body string, threads []*PrThread) error {
	// GitHub allows one draft review per person; one left over (from the web,
	// or a send that could not clean up) would make every send fail
	var drafts struct {
		Node struct {
			Reviews struct {
				Nodes []struct {
					ViewerDidAuthor bool `json:"viewerDidAuthor"`
				} `json:"nodes"`
			} `json:"reviews"`
		} `json:"node"`
	}
	if err := gql(root, `query($id: ID!) { node(id: $id) { ... on PullRequest { reviews(states: PENDING, first: 20) { nodes { viewerDidAuthor } } } } }`,
		map[string]any{"id": pr.ID}, &drafts); err != nil {
		return err
	}
	for _, r := range drafts.Node.Reviews.Nodes {
		if r.ViewerDidAuthor {
			return msg.Err("gh.pendingdraft", pr.URL)
		}
	}
	var created struct {
		AddPullRequestReview struct {
			PullRequestReview struct {
				ID string `json:"id"`
			} `json:"pullRequestReview"`
		} `json:"addPullRequestReview"`
	}
	err := gql(root, `mutation($pr: ID!, $oid: GitObjectID!) {
  addPullRequestReview(input: {pullRequestId: $pr, commitOID: $oid}) { pullRequestReview { id } }
}`, map[string]any{"pr": pr.ID, "oid": pr.HeadRefOid}, &created)
	if err != nil {
		return err
	}
	id := created.AddPullRequestReview.PullRequestReview.ID
	fail := func(err error) error {
		gql(root, `mutation($id: ID!) { deletePullRequestReview(input: {pullRequestReviewId: $id}) { clientMutationId } }`, map[string]any{"id": id}, nil)
		return err
	}
	for _, t := range threads {
		vars := map[string]any{"id": id, "path": t.Path, "body": t.Comments[0].Body}
		args := "pullRequestReviewId: $id, path: $path, body: $body"
		decl := "$id: ID!, $path: String!, $body: String!"
		if t.File {
			args += ", subjectType: FILE"
		} else {
			vars["line"] = t.Line
			args += ", line: $line, side: RIGHT"
			decl += ", $line: Int!"
			if t.StartLine > 0 {
				vars["start"] = t.StartLine
				args += ", startLine: $start, startSide: RIGHT"
				decl += ", $start: Int!"
			}
		}
		q := `mutation(` + decl + `) { addPullRequestReviewThread(input: {` + args + `}) { thread { id } } }`
		if err := gql(root, q, vars, nil); err != nil {
			return fail(fmt.Errorf("%s: %w", t.Path, err))
		}
	}
	vars := map[string]any{"id": id, "event": event}
	q := `mutation($id: ID!, $event: PullRequestReviewEvent!) { submitPullRequestReview(input: {pullRequestReviewId: $id, event: $event}) { pullRequestReview { id } } }`
	if body != "" {
		vars["body"] = body
		q = `mutation($id: ID!, $event: PullRequestReviewEvent!, $body: String) { submitPullRequestReview(input: {pullRequestReviewId: $id, event: $event, body: $body}) { pullRequestReview { id } } }`
	}
	if err := gql(root, q, vars, nil); err != nil {
		return fail(err)
	}
	return nil
}

// untrackedFile returns the diff of an untracked file: every line added.
func untrackedFile(abs, rel string) *diff.File {
	f := &diff.File{NewPath: rel, Status: "added"}
	// a symlink is not followed: git keeps the path it points to as its content
	st, err := os.Lstat(abs)
	if err != nil || st.IsDir() {
		return nil
	}
	var data []byte
	switch {
	case st.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(abs)
		if err != nil {
			return nil
		}
		data = []byte(target)
	case !st.Mode().IsRegular():
		return nil
	default:
		const limit = 1 << 20
		if st.Size() > limit {
			f.Status = "binary"
			return f
		}
		b, ok := readRegular(abs, limit)
		if !ok {
			// it grew past the limit, or is no longer a regular file
			f.Status = "binary"
			return f
		}
		data = b
	}
	if bytes.IndexByte(data, 0) >= 0 {
		f.Status = "binary"
		return f
	}
	text := strings.TrimSuffix(string(data), "\n")
	lines := strings.Split(text, "\n")
	h := diff.Hunk{Header: fmt.Sprintf("@@ -0,0 +1,%d @@", len(lines))}
	for i, l := range lines {
		h.Lines = append(h.Lines, diff.Line{Kind: diff.Add, Text: l, NewNo: i + 1})
	}
	f.Hunks = []diff.Hunk{h}
	f.Added = len(lines)
	return f
}
