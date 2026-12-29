package prhost

import (
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prline"
)

// ghRequests replaces gh for the test: it answers every request with answer
// and returns what gh was run with, one line per run (the arguments, then
// the request).
func ghRequests(t *testing.T, answer string) *[]string {
	t.Helper()
	var reqs []string
	old := ghRun
	ghRun = func(dir string, stdin []byte, name string, args ...string) ([]byte, error) {
		reqs = append(reqs, name+" "+strings.Join(args, " ")+" "+string(stdin))
		return []byte(answer), nil
	}
	t.Cleanup(func() { ghRun = old })
	return &reqs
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
	if err := Reply("", pr, "T1", "hello"); err != nil {
		t.Fatal(err)
	}
	check("reply",
		`{"query":"mutation($id: ID!, $body: String!) {\n  addPullRequestReviewThreadReply(input: {pullRequestReviewThreadId: $id, body: $body}) { comment { id } }\n}","variables":{"body":"hello","id":"T1"}}`,
	)
	if err := Resolve("", pr, "T1", true); err != nil {
		t.Fatal(err)
	}
	check("resolve",
		`{"query":"mutation($id: ID!) { resolveReviewThread(input: {threadId: $id}) { thread { id } } }","variables":{"id":"T1"}}`,
	)
	if err := Resolve("", pr, "T1", false); err != nil {
		t.Fatal(err)
	}
	check("reopen",
		`{"query":"mutation($id: ID!) { unresolveReviewThread(input: {threadId: $id}) { thread { id } } }","variables":{"id":"T1"}}`,
	)
	if err := SetViewed("", pr, "a.go", true); err != nil {
		t.Fatal(err)
	}
	check("viewed",
		`{"query":"mutation($id: ID!, $path: String!) { markFileAsViewed(input: {pullRequestId: $id, path: $path}) { clientMutationId } }","variables":{"id":"PR","path":"a.go"}}`,
	)
	if err := SetViewed("", pr, "a.go", false); err != nil {
		t.Fatal(err)
	}
	check("not viewed",
		`{"query":"mutation($id: ID!, $path: String!) { unmarkFileAsViewed(input: {pullRequestId: $id, path: $path}) { clientMutationId } }","variables":{"id":"PR","path":"a.go"}}`,
	)
	if _, err := LoadReview("", pr); err != nil {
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
	if err := Submit("", pr, "REQUEST_CHANGES", "body", threads); err != nil {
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
	if err := Submit("", pr, "APPROVE", "", nil); err != nil {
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
	if err := Reply("", &info, "T1", "hello"); err == nil || err.Error() != "GitHub: Could not resolve to a node" {
		t.Errorf("err = %v", err)
	}
	*reqs = nil
	old := ghRun
	defer func() { ghRun = old }()
	n := 0
	ghRun = func(dir string, stdin []byte, name string, args ...string) ([]byte, error) {
		n++
		*reqs = append(*reqs, string(stdin))
		switch n {
		case 1:
			return []byte(`{"data":{"node":{"reviews":{"nodes":[]}}}}`), nil
		case 2:
			return []byte(`{"data":{"addPullRequestReview":{"pullRequestReview":{"id":"R1"}}}}`), nil
		case 3:
			return []byte(`{"errors":[{"message":"no"}]}`), nil
		}
		return []byte(`{"data":{}}`), nil
	}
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
	err := Submit("", &info2, "COMMENT", "body", nil)
	if err == nil || err.Error() != "GitHub: no" {
		t.Errorf("err = %v", err)
	}
	if want := `{"query":"mutation($id: ID!) { deletePullRequestReview(input: {pullRequestReviewId: $id}) { clientMutationId } }","variables":{"id":"R1"}}`; len(*reqs) != 4 || (*reqs)[3] != want {
		t.Errorf("requests = %q", *reqs)
	}
}

func tt(m msg.Msg) string { return m.String() }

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
	side = ghSide(th.Lines.Side())
	first, last, _ := th.Lines.On(th.Lines.Side())
	if !th.Lines.Single() {
		start = first
	}
	return side, start, last
}
