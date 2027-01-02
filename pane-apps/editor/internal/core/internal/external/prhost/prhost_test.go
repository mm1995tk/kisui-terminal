package prhost_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
)

// ghRequests puts a gh in PATH for the test: it answers every request with
// answer. It returns what gh was run with, one line per run (the arguments,
// then the request).
func ghRequests(t *testing.T, answer string) *[]string {
	t.Helper()
	var reqs []string
	standIn(t, "gh", func(r run) printed {
		reqs = append(reqs, "gh "+r.line()+" "+r.Stdin)
		return said(answer)
	})
	return &reqs
}

// The kinds of server a folder is on, as kinds tells them.
const (
	onGitHub  = "GitHub"
	onGitLab  = "GitLab"
	onForgejo = "Forgejo"
)

// kinds returns what tells the kind of server the pull requests of a folder
// are on: the one whose command is run to list them.
func kinds(t *testing.T) func(root string) string {
	t.Helper()
	ran := ""
	standIn(t, "gh", func(run) printed {
		ran += onGitHub
		return said("[]")
	})
	standIn(t, "glab", func(r run) printed {
		if r.Args[0] == "config" { // the user's settings of glab, which say nothing
			return said("")
		}
		ran += onGitLab
		return said("[]")
	})
	standIn(t, "tea", func(run) printed {
		ran += onForgejo
		return printed{Out: "[]", Err: "HTTP/2.0 200 OK\n", Status: 0}
	})
	sshTo(t, nil)
	return func(root string) string {
		t.Helper()
		ran = ""
		if _, err := prhost.List(root); err != nil {
			t.Errorf("the pull requests of %s: %v", root, err)
		}
		return ran
	}
}

// sshTo puts an ssh in PATH for the test, whose settings say which host each
// of aliases is. Any other host is itself.
func sshTo(t *testing.T, aliases map[string]string) {
	t.Helper()
	standIn(t, "ssh", func(r run) printed {
		if len(r.Args) != 3 || r.Args[0] != "-G" || r.Args[1] != "--" {
			t.Errorf("ran ssh %v", r.Args)
			return printed{Out: "", Err: "", Status: 1}
		}
		name, ok := aliases[r.Args[2]]
		if !ok {
			name = r.Args[2]
		}
		return said("user git\nhostname " + name + "\nport 22\n")
	})
}

// serve makes url (of ssh) the remote origin of the repository root, with
// the repository in dir behind it.
func serve(t *testing.T, root, url, dir string) {
	t.Helper()
	glGit(t, root, "remote", "set-url", "origin", url)
	// what git adds (the host, and what to run there) is after the #
	glGit(t, root, "config", "core.sshCommand", "git upload-pack '"+filepath.ToSlash(dir)+"' #")
	glGit(t, root, "config", "ssh.variant", "ssh")
}

// What is sent to GitHub for a reply, resolving, the viewed mark, reading the
// review and sending one: the gh command and the whole request, to the letter.
func TestGitHubReviewRequests(t *testing.T) {
	info := prdata.Info{
		ID:          "PR",
		Number:      1,
		HeadRefOid:  "abc",
		URL:         "https://example/pr/1",
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	reqs := ghRequests(t, `{"data":{"addPullRequestReview":{"pullRequestReview":{"id":"R1"}}}}`)
	check := func(what string, want ...string) {
		t.Helper()
		got := *reqs
		*reqs = nil
		if len(got) != len(want) {
			t.Errorf("%s: %d requests, want %d:\n%s", what, len(got), len(want), strings.Join(got, "\n"))
			return
		}
		for i := range want {
			if got[i] != "gh api graphql --input - "+want[i] {
				t.Errorf("%s: request %d is\n%s\nwant\ngh api graphql --input - %s", what, i, got[i], want[i])
			}
		}
	}
	if err := prhost.Reply("", pr, "T1", "hello"); err != nil {
		t.Fatal(err)
	}
	check("reply",
		`{"query":"mutation($id: ID!, $body: String!) {\n  addPullRequestReviewThreadReply(input: {pullRequestReviewThreadId: $id, body: $body}) { comment { id } }\n}","variables":{"body":"hello","id":"T1"}}`,
	)
	if err := prhost.Resolve("", pr, "T1", true); err != nil {
		t.Fatal(err)
	}
	check("resolve",
		`{"query":"mutation($id: ID!) { resolveReviewThread(input: {threadId: $id}) { thread { id } } }","variables":{"id":"T1"}}`,
	)
	if err := prhost.Resolve("", pr, "T1", false); err != nil {
		t.Fatal(err)
	}
	check("reopen",
		`{"query":"mutation($id: ID!) { unresolveReviewThread(input: {threadId: $id}) { thread { id } } }","variables":{"id":"T1"}}`,
	)
	if err := prhost.SetViewed("", pr, "a.go", true); err != nil {
		t.Fatal(err)
	}
	check("viewed",
		`{"query":"mutation($id: ID!, $path: String!) { markFileAsViewed(input: {pullRequestId: $id, path: $path}) { clientMutationId } }","variables":{"id":"PR","path":"a.go"}}`,
	)
	if err := prhost.SetViewed("", pr, "a.go", false); err != nil {
		t.Fatal(err)
	}
	check("not viewed",
		`{"query":"mutation($id: ID!, $path: String!) { unmarkFileAsViewed(input: {pullRequestId: $id, path: $path}) { clientMutationId } }","variables":{"id":"PR","path":"a.go"}}`,
	)
	if _, err := prhost.LoadReview("", pr); err != nil {
		t.Fatal(err)
	}
	check("load",
		`{"query":"query($id: ID!, $after: String) {\n  node(id: $id) {\n    ... on PullRequest {\n      reviewThreads(first: 100, after: $after) {\n        pageInfo { hasNextPage endCursor }\n        nodes {\n          id path line startLine diffSide isResolved isOutdated subjectType\n          comments(first: 100) { nodes { body createdAt author { login } } }\n        }\n      }\n    }\n  }\n}","variables":{"id":"PR"}}`,
		`{"query":"query($id: ID!, $after: String) {\n  node(id: $id) {\n    ... on PullRequest {\n      files(first: 100, after: $after) {\n        pageInfo { hasNextPage endCursor }\n        nodes { path viewerViewedState }\n      }\n    }\n  }\n}","variables":{"id":"PR"}}`,
	)
	threads := []*prdata.Thread{
		{
			Path:     "a.go",
			Lines:    prline.Lines(prline.Head, 3, 5),
			Comments: []prdata.Comment{{Body: "range", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Head, 9),
			Comments: []prdata.Comment{{Body: "line", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "b.go",
			File:     true,
			Comments: []prdata.Comment{{Body: "file", Author: "", Created: time.Time{}}},
			ID:       "",
			Lines:    prline.Range{},
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
	}
	if err := prhost.Submit("", pr, "REQUEST_CHANGES", "body", threads); err != nil {
		t.Fatal(err)
	}
	check("submit",
		`{"query":"query($id: ID!) { node(id: $id) { ... on PullRequest { reviews(states: PENDING, first: 20) { nodes { viewerDidAuthor } } } } }","variables":{"id":"PR"}}`,
		`{"query":"mutation($pr: ID!, $oid: GitObjectID!) {\n  addPullRequestReview(input: {pullRequestId: $pr, commitOID: $oid}) { pullRequestReview { id } }\n}","variables":{"oid":"abc","pr":"PR"}}`,
		`{"query":"mutation($id: ID!, $path: String!, $body: String!, $line: Int!, $start: Int!) { addPullRequestReviewThread(input: {pullRequestReviewId: $id, path: $path, body: $body, line: $line, side: RIGHT, startLine: $start, startSide: RIGHT}) { thread { id } } }","variables":{"body":"range","id":"R1","line":5,"path":"a.go","start":3}}`,
		`{"query":"mutation($id: ID!, $path: String!, $body: String!, $line: Int!) { addPullRequestReviewThread(input: {pullRequestReviewId: $id, path: $path, body: $body, line: $line, side: RIGHT}) { thread { id } } }","variables":{"body":"line","id":"R1","line":9,"path":"a.go"}}`,
		`{"query":"mutation($id: ID!, $path: String!, $body: String!) { addPullRequestReviewThread(input: {pullRequestReviewId: $id, path: $path, body: $body, subjectType: FILE}) { thread { id } } }","variables":{"body":"file","id":"R1","path":"b.go"}}`,
		`{"query":"mutation($id: ID!, $event: PullRequestReviewEvent!, $body: String) { submitPullRequestReview(input: {pullRequestReviewId: $id, event: $event, body: $body}) { pullRequestReview { id } } }","variables":{"body":"body","event":"REQUEST_CHANGES","id":"R1"}}`,
	)
	if err := prhost.Submit("", pr, "APPROVE", "", nil); err != nil {
		t.Fatal(err)
	}
	check("approve",
		`{"query":"query($id: ID!) { node(id: $id) { ... on PullRequest { reviews(states: PENDING, first: 20) { nodes { viewerDidAuthor } } } } }","variables":{"id":"PR"}}`,
		`{"query":"mutation($pr: ID!, $oid: GitObjectID!) {\n  addPullRequestReview(input: {pullRequestId: $pr, commitOID: $oid}) { pullRequestReview { id } }\n}","variables":{"oid":"abc","pr":"PR"}}`,
		`{"query":"mutation($id: ID!, $event: PullRequestReviewEvent!) { submitPullRequestReview(input: {pullRequestReviewId: $id, event: $event}) { pullRequestReview { id } } }","variables":{"event":"APPROVE","id":"R1"}}`,
	)
}

// An error GitHub answers with is reported after "GitHub: ", and a failed
// send deletes the draft review it made.
func TestGitHubReviewErrors(t *testing.T) {
	reqs := ghRequests(t, `{"errors":[{"message":"Could not resolve to a node"},{"message":"second"}]}`)
	info := prdata.Info{
		ID:          "PR",
		Number:      0,
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	if err := prhost.Reply("", &info, "T1", "hello"); err == nil || err.Error() != "GitHub: Could not resolve to a node" {
		t.Errorf("err = %v", err)
	}
	*reqs = nil
	n := 0
	standIn(t, "gh", func(r run) printed {
		n++
		*reqs = append(*reqs, r.Stdin)
		switch n {
		case 1:
			return said(`{"data":{"node":{"reviews":{"nodes":[]}}}}`)
		case 2:
			return said(`{"data":{"addPullRequestReview":{"pullRequestReview":{"id":"R1"}}}}`)
		case 3:
			return said(`{"errors":[{"message":"no"}]}`)
		}
		return said(`{"data":{}}`)
	})
	info2 := prdata.Info{
		ID:          "PR",
		HeadRefOid:  "abc",
		Number:      0,
		Title:       "",
		URL:         "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	err := prhost.Submit("", &info2, "COMMENT", "body", nil)
	if err == nil || err.Error() != "GitHub: no" {
		t.Errorf("err = %v", err)
	}
	if want := `{"query":"mutation($id: ID!) { deletePullRequestReview(input: {pullRequestReviewId: $id}) { clientMutationId } }","variables":{"id":"R1"}}`; len(*reqs) != 4 || (*reqs)[3] != want {
		t.Errorf("requests = %q", *reqs)
	}
}

// untrusted makes every folder untrusted for the test: the trusted folders
// are kept in a state directory of its own.
func untrusted(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

// sideLines is the place of thread th as the tests print it: the side as
// GitHub names it, the first line of a range of lines (0 for one line) and
// the last line (0 for a thread on no line).
func sideLines(th *prdata.Thread) (side string, start, line int) {
	side = "RIGHT"
	if th.Lines.Side() == prline.Base {
		side = "LEFT"
	}
	first, last, _ := th.Lines.On(th.Lines.Side())
	if !th.Lines.Single() {
		start = first
	}
	return side, start, last
}
