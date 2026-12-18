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
	"github.com/mm1995tk/shijimi-editor/core/internal/prline"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// External commands (git, gh), and GitHub as the host of pull requests.

// prFields are the fields of a pull request that fill a PrInfo.
const prFields = "id,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author"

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

// command is the command name with args to run in dir. In a folder that is not
// trusted, a command runs only as the table of commands allows (extCommands,
// restrictedArgs), with the restriction; any other does not run (the error).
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
	return output(cmd, stdin, name)
}

// output runs cmd (the command name) with stdin, and gives what it printed;
// the error has the first line of what it wrote to its standard error.
func output(cmd *exec.Cmd, stdin []byte, name string) ([]byte, error) {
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

// githubHost is GitHub as the host of the pull requests of the repository
// root is in: gh for the pull requests themselves, and its GraphQL API
// (through gh) for their reviews. The ID of a PrInfo and of a PrThread is the
// node id of the GraphQL API.
type githubHost struct{ root string }

// prListFields are the fields of a pull request that fill a prSummary.
const prListFields = "number,title,headRefName,isDraft,author"

func (h githubHost) listPRs() ([]prSummary, error) {
	out, err := run(h.root, nil, "gh", "pr", "list", "--limit", "100", "--json", prListFields)
	if err != nil {
		return nil, err
	}
	var prs []prSummary
	err = json.Unmarshal(out, &prs)
	return prs, err
}

func (h githubHost) branchPRs(branch string) ([]prSummary, error) {
	out, err := run(h.root, nil, "gh", "pr", "list", "--head", branch, "--json", prListFields)
	if err != nil {
		return nil, err
	}
	var prs []prSummary
	err = json.Unmarshal(out, &prs)
	return prs, err
}

func (h githubHost) viewPR(num int) (*PrInfo, error) {
	args := []string{"pr", "view"}
	if num > 0 {
		args = append(args, fmt.Sprint(num))
	}
	out, err := run(h.root, nil, "gh", append(args, "--json", prFields)...)
	if err != nil {
		return nil, err
	}
	var pr PrInfo
	if err := json.Unmarshal(out, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

func (h githubHost) checkoutPR(pr *PrInfo) error {
	_, err := run(h.root, nil, "gh", "pr", "checkout", fmt.Sprint(pr.Number))
	return err
}

// fetchPR fetches the ref GitHub keeps the head of every pull request at.
func (h githubHost) fetchPR(pr *PrInfo) {
	run(h.root, nil, "git", "fetch", "--quiet", "origin", fmt.Sprintf("refs/pull/%d/head", pr.Number), "refs/heads/"+pr.BaseRefName)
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

// loadReview reads every page of the threads and of the files.
func (h githubHost) loadReview(pr *PrInfo) (prReviewData, error) {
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
		if err := gql(h.root, threadsQuery, pageVars(pr.ID, cursor), &resp); err != nil {
			return d, err
		}
		rt := resp.Node.ReviewThreads
		for _, n := range rt.Nodes {
			t := &PrThread{ID: n.ID, Path: n.Path, Resolved: n.IsResolved, Outdated: n.IsOutdated, File: n.SubjectType == "FILE"}
			t.Lines = ghLines(n.DiffSide, n.StartLine, n.Line)
			if n.Line == nil && !t.File {
				t.Outdated = true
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
		if err := gql(h.root, filesQuery, pageVars(pr.ID, cursor), &resp); err != nil {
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

func (h githubHost) replyThread(_ *PrInfo, id, body string) error {
	return gql(h.root, `mutation($id: ID!, $body: String!) {
  addPullRequestReviewThreadReply(input: {pullRequestReviewThreadId: $id, body: $body}) { comment { id } }
}`, map[string]any{"id": id, "body": body}, nil)
}

func (h githubHost) resolveThread(_ *PrInfo, id string, resolve bool) error {
	m := "resolveReviewThread"
	if !resolve {
		m = "unresolveReviewThread"
	}
	return gql(h.root, `mutation($id: ID!) { `+m+`(input: {threadId: $id}) { thread { id } } }`, map[string]any{"id": id}, nil)
}

func (h githubHost) setViewed(pr *PrInfo, path string, viewed bool) error {
	m := "markFileAsViewed"
	if !viewed {
		m = "unmarkFileAsViewed"
	}
	return gql(h.root, `mutation($id: ID!, $path: String!) { `+m+`(input: {pullRequestId: $id, path: $path}) { clientMutationId } }`,
		map[string]any{"id": pr.ID, "path": path}, nil)
}

// submitReview creates the review as a draft, fills it, then submits it; on
// any failure the draft is deleted, so nothing half-sent stays on GitHub.
// event is GitHub's PullRequestReviewEvent as it is.
func (h githubHost) submitReview(pr *PrInfo, event, body string, threads []*PrThread) error {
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
	if err := gql(h.root, `query($id: ID!) { node(id: $id) { ... on PullRequest { reviews(states: PENDING, first: 20) { nodes { viewerDidAuthor } } } } }`,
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
	err := gql(h.root, `mutation($pr: ID!, $oid: GitObjectID!) {
  addPullRequestReview(input: {pullRequestId: $pr, commitOID: $oid}) { pullRequestReview { id } }
}`, map[string]any{"pr": pr.ID, "oid": pr.HeadRefOid}, &created)
	if err != nil {
		return err
	}
	id := created.AddPullRequestReview.PullRequestReview.ID
	fail := func(err error) error {
		gql(h.root, `mutation($id: ID!) { deletePullRequestReview(input: {pullRequestReviewId: $id}) { clientMutationId } }`, map[string]any{"id": id}, nil)
		return err
	}
	for _, t := range threads {
		vars := map[string]any{"id": id, "path": t.Path, "body": t.Comments[0].Body}
		args := "pullRequestReviewId: $id, path: $path, body: $body"
		decl := "$id: ID!, $path: String!, $body: String!"
		if t.File {
			args += ", subjectType: FILE"
		} else {
			side := ghSide(t.Lines.Side())
			first, last, ok := t.Lines.On(t.Lines.Side())
			if !ok {
				return fail(fmt.Errorf("%s: %w", t.Path, msg.Err("rv.nolinefile")))
			}
			vars["line"] = last
			args += ", line: $line, side: " + side
			decl += ", $line: Int!"
			if !t.Lines.Single() {
				vars["start"] = first
				args += ", startLine: $start, startSide: " + side
				decl += ", $start: Int!"
			}
		}
		q := `mutation(` + decl + `) { addPullRequestReviewThread(input: {` + args + `}) { thread { id } } }`
		if err := gql(h.root, q, vars, nil); err != nil {
			return fail(fmt.Errorf("%s: %w", t.Path, err))
		}
	}
	vars := map[string]any{"id": id, "event": event}
	q := `mutation($id: ID!, $event: PullRequestReviewEvent!) { submitPullRequestReview(input: {pullRequestReviewId: $id, event: $event}) { pullRequestReview { id } } }`
	if body != "" {
		vars["body"] = body
		q = `mutation($id: ID!, $event: PullRequestReviewEvent!, $body: String) { submitPullRequestReview(input: {pullRequestReviewId: $id, event: $event, body: $body}) { pullRequestReview { id } } }`
	}
	if err := gql(h.root, q, vars, nil); err != nil {
		return fail(err)
	}
	return nil
}

// ghSide is side as GitHub names it (DiffSide): LEFT is the base, RIGHT the
// head commit.
func ghSide(side prline.Side) string {
	if side == prline.Base {
		return "LEFT"
	}
	return "RIGHT"
}

// ghLines is the place of a thread as GitHub gives it: the side (diffSide)
// and its lines, of which line is nil for a file comment or an outdated
// thread, and start is nil for a single line.
func ghLines(diffSide string, start, line *int) prline.Range {
	side := prline.Head
	if diffSide == "LEFT" {
		side = prline.Base
	}
	switch {
	case line == nil:
		return prline.None(side)
	case start == nil || *start == *line:
		return prline.Line(side, *line)
	}
	return prline.Lines(side, *start, *line)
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
