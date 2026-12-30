package prhost

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// External commands (git, gh), and GitHub as the host of pull requests.

// prFields are the fields of a pull request that fill a Info.
const prFields = "id,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author"

// githubHost is GitHub as the host of the pull requests of the repository
// root is in: gh for the pull requests themselves, and its GraphQL API
// (through gh) for their reviews. The ID of a Info and of a Thread is the
// node id of the GraphQL API.
type githubHost struct{ root string }

// prListFields are the fields of a pull request that fill a Summary.
const prListFields = "number,title,headRefName,isDraft,author"

func (h githubHost) listPRs() ([]prdata.Summary, error) {
	out, err := extcmd.Run(h.root, nil, "gh", "pr", "list", "--limit", "100", "--json", prListFields)
	if err != nil {
		return nil, err
	}
	var prs []prdata.Summary
	err = json.Unmarshal(out, &prs)
	return prs, err
}

func (h githubHost) branchPRs(branch string) ([]prdata.Summary, error) {
	out, err := extcmd.Run(h.root, nil, "gh", "pr", "list", "--head", branch, "--json", prListFields)
	if err != nil {
		return nil, err
	}
	var prs []prdata.Summary
	err = json.Unmarshal(out, &prs)
	return prs, err
}

func (h githubHost) viewPR(num int) (*prdata.Info, error) {
	args := []string{"pr", "view"}
	if num > 0 {
		args = append(args, fmt.Sprint(num))
	}
	out, err := extcmd.Run(h.root, nil, "gh", append(args, "--json", prFields)...)
	if err != nil {
		return nil, err
	}
	var pr prdata.Info
	if err := json.Unmarshal(out, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

func (h githubHost) checkoutPR(pr *prdata.Info) error {
	_, err := extcmd.Run(h.root, nil, "gh", "pr", "checkout", fmt.Sprint(pr.Number))
	return err
}

// fetchPR fetches the ref GitHub keeps the head of every pull request at.
func (h githubHost) fetchPR(pr *prdata.Info) {
	extcmd.Run(h.root, nil, "git", "fetch", "--quiet", "origin", fmt.Sprintf("refs/pull/%d/head", pr.Number), "refs/heads/"+pr.BaseRefName)
}

// ghRun runs gh for gql; tests replace it.
var ghRun = extcmd.Run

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
func (h githubHost) loadReview(pr *prdata.Info) (prdata.Review, error) {
	viewed := map[string]bool{}
	var threads []*prdata.Thread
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
			return prdata.Review{Viewed: viewed, Threads: threads}, err
		}
		rt := resp.Node.ReviewThreads
		for _, n := range rt.Nodes {
			var comments []prdata.Comment
			for _, c := range n.Comments.Nodes {
				who := "ghost"
				if c.Author != nil {
					who = c.Author.Login
				}
				comments = append(comments, prdata.Comment{Author: who, Body: c.Body, Created: c.CreatedAt})
			}
			if len(comments) == 0 {
				continue
			}
			file := n.SubjectType == "FILE"
			thread := prdata.Thread{
				ID:       n.ID,
				Path:     n.Path,
				Resolved: n.IsResolved,
				Outdated: n.IsOutdated || n.Line == nil && !file,
				File:     file,
				Lines:    ghLines(n.DiffSide, n.StartLine, n.Line),
				Pending:  false,
				Comments: comments,
			}
			threads = append(threads, &thread)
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
			return prdata.Review{Viewed: viewed, Threads: threads}, err
		}
		fs := resp.Node.Files
		for _, f := range fs.Nodes {
			if f.Viewed == "VIEWED" {
				viewed[f.Path] = true
			}
		}
		if !fs.PageInfo.HasNextPage {
			break
		}
		cursor = fs.PageInfo.EndCursor
	}
	return prdata.Review{Viewed: viewed, Threads: threads}, nil
}

func (h githubHost) replyThread(_ *prdata.Info, id, body string) error {
	return gql(h.root, `mutation($id: ID!, $body: String!) {
  addPullRequestReviewThreadReply(input: {pullRequestReviewThreadId: $id, body: $body}) { comment { id } }
}`, map[string]any{"id": id, "body": body}, nil)
}

func (h githubHost) resolveThread(_ *prdata.Info, id string, resolve bool) error {
	m := "resolveReviewThread"
	if !resolve {
		m = "unresolveReviewThread"
	}
	return gql(h.root, `mutation($id: ID!) { `+m+`(input: {threadId: $id}) { thread { id } } }`, map[string]any{"id": id}, nil)
}

func (h githubHost) setViewed(pr *prdata.Info, path string, viewed bool) error {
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
func (h githubHost) submitReview(pr *prdata.Info, event, body string, threads []*prdata.Thread) error {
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
			return msg.Err1(dict.Dict.GitHubPendingDraft, pr.URL)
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
				return fail(fmt.Errorf("%s: %w", t.Path, msg.Err(dict.Dict.ReviewNoLineFile)))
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
