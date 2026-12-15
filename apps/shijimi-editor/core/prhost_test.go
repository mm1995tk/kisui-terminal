package core

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/prline"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// fakeGH puts a gh in PATH that writes its arguments to a file (one per line,
// "--" after each run) and prints out. It returns the folder to run in and a
// function that reads what was written.
func fakeGH(t *testing.T, out string) (root string, calls func() string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in gh is a shell script")
	}
	bin, root := t.TempDir(), t.TempDir()
	log := filepath.Join(bin, "calls")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> \"$GH_CALLS\"; done\necho -- >> \"$GH_CALLS\"\ncat \"$GH_OUT\"\nexit \"$GH_EXIT\"\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "out"), []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GH_CALLS", log)
	t.Setenv("GH_OUT", filepath.Join(bin, "out"))
	t.Setenv("GH_EXIT", "0")
	return root, func() string {
		b, _ := os.ReadFile(log)
		os.Remove(log)
		return string(b)
	}
}

// The list, the lookup and the checkout of a pull request on GitHub run these
// gh commands, argument for argument.
func TestGitHubPRCommands(t *testing.T) {
	oid := strings.Repeat("a", 40)
	one := `{"id":"PR_1","number":7,"title":"t","url":"https://example/pr/7","headRefOid":"` + oid + `","headRefName":"feature","baseRefName":"main","state":"OPEN","isDraft":true,"author":{"login":"u"}}`
	root, calls := fakeGH(t, one)

	pr, err := viewPR(root, 7)
	if err != nil {
		t.Fatal(err)
	}
	want := PrInfo{ID: "PR_1", Number: 7, Title: "t", URL: "https://example/pr/7", HeadRefOid: oid, HeadRefName: "feature", BaseRefName: "main", State: "OPEN", IsDraft: true}
	want.Author.Login = "u"
	if *pr != want {
		t.Errorf("pr = %+v", *pr)
	}
	if got, want := calls(), "pr\nview\n7\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view 7 ran gh with %q", got)
	}
	if _, err := viewPR(root, 0); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\nview\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view of the branch ran gh with %q", got)
	}

	if err := checkoutPR(root, pr); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\ncheckout\n7\n--\n"; got != want {
		t.Errorf("checkout ran gh with %q", got)
	}

	root, calls = fakeGH(t, `[{"number":7,"title":"t","headRefName":"feature","isDraft":true,"author":{"login":"u"}},{"number":8}]`)
	prs, err := branchPRs(root, "feature")
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	if got, want := calls(), "pr\nlist\n--head\nfeature\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the pull requests of a branch ran gh with %q", got)
	}
	m, ok := listPRs(root, RightHead)[0].(Run).Run().(prListMsg)
	if !ok || m.err != nil || len(m.prs) != 2 || m.prs[1].Number != 8 || m.right != RightHead {
		t.Errorf("list = %+v", m)
	}
	if got, want := calls(), "pr\nlist\n--limit\n100\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the list ran gh with %q", got)
	}
}

// What gh says when it fails is the error, after the name of the command; a
// pull request git would misread is refused.
func TestGitHubPRErrors(t *testing.T) {
	root, _ := fakeGH(t, "")
	os.WriteFile(filepath.Join(filepath.Dir(os.Getenv("GH_OUT")), "gh"), []byte("#!/bin/sh\necho 'no pull requests found' >&2\necho more >&2\nexit 1\n"), 0o755)
	pr := &PrInfo{Number: 7}
	_, viewErr := viewPR(root, 7)
	_, branchErr := branchPRs(root, "feature")
	list := listPRs(root, RightWork)[0].(Run).Run().(prListMsg)
	for what, err := range map[string]error{"view": viewErr, "branch": branchErr, "list": list.err, "checkout": checkoutPR(root, pr)} {
		if err == nil || err.Error() != "gh: no pull requests found" {
			t.Errorf("%s: err = %v", what, err)
		}
	}

	root, _ = fakeGH(t, `{"id":"PR_1","number":7,"baseRefName":"--upload-pack=x","headRefOid":"`+strings.Repeat("a", 40)+`"}`)
	if _, err := viewPR(root, 7); err == nil || !strings.Contains(tt(msg.Of(err)), "gd.badpr") {
		t.Errorf("err = %v", err)
	}
}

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
	pr := &PrInfo{ID: "PR", Number: 1, HeadRefOid: "abc", URL: "https://example/pr/1"}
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
	if err := replyThread("", pr, "T1", "hello"); err != nil {
		t.Fatal(err)
	}
	check("reply",
		`{"query":"mutation($id: ID!, $body: String!) {\n  addPullRequestReviewThreadReply(input: {pullRequestReviewThreadId: $id, body: $body}) { comment { id } }\n}","variables":{"body":"hello","id":"T1"}}`,
	)
	if err := resolveThread("", pr, "T1", true); err != nil {
		t.Fatal(err)
	}
	check("resolve",
		`{"query":"mutation($id: ID!) { resolveReviewThread(input: {threadId: $id}) { thread { id } } }","variables":{"id":"T1"}}`,
	)
	if err := resolveThread("", pr, "T1", false); err != nil {
		t.Fatal(err)
	}
	check("reopen",
		`{"query":"mutation($id: ID!) { unresolveReviewThread(input: {threadId: $id}) { thread { id } } }","variables":{"id":"T1"}}`,
	)
	if err := setViewed("", pr, "a.go", true); err != nil {
		t.Fatal(err)
	}
	check("viewed",
		`{"query":"mutation($id: ID!, $path: String!) { markFileAsViewed(input: {pullRequestId: $id, path: $path}) { clientMutationId } }","variables":{"id":"PR","path":"a.go"}}`,
	)
	if err := setViewed("", pr, "a.go", false); err != nil {
		t.Fatal(err)
	}
	check("not viewed",
		`{"query":"mutation($id: ID!, $path: String!) { unmarkFileAsViewed(input: {pullRequestId: $id, path: $path}) { clientMutationId } }","variables":{"id":"PR","path":"a.go"}}`,
	)
	if _, err := loadReview("", pr); err != nil {
		t.Fatal(err)
	}
	check("load",
		`{"query":"query($id: ID!, $after: String) {\n  node(id: $id) {\n    ... on PullRequest {\n      reviewThreads(first: 100, after: $after) {\n        pageInfo { hasNextPage endCursor }\n        nodes {\n          id path line startLine diffSide isResolved isOutdated subjectType\n          comments(first: 100) { nodes { body createdAt author { login } } }\n        }\n      }\n    }\n  }\n}","variables":{"id":"PR"}}`,
		`{"query":"query($id: ID!, $after: String) {\n  node(id: $id) {\n    ... on PullRequest {\n      files(first: 100, after: $after) {\n        pageInfo { hasNextPage endCursor }\n        nodes { path viewerViewedState }\n      }\n    }\n  }\n}","variables":{"id":"PR"}}`,
	)
	threads := []*PrThread{
		{Path: "a.go", Lines: prline.Lines(prline.Head, 3, 5), Comments: []PrComment{{Body: "range"}}},
		{Path: "a.go", Lines: prline.Line(prline.Head, 9), Comments: []PrComment{{Body: "line"}}},
		{Path: "b.go", File: true, Comments: []PrComment{{Body: "file"}}},
	}
	if err := submitReview("", pr, "REQUEST_CHANGES", "body", threads); err != nil {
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
	if err := submitReview("", pr, "APPROVE", "", nil); err != nil {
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
	if err := replyThread("", &PrInfo{ID: "PR"}, "T1", "hello"); err == nil || err.Error() != "GitHub: Could not resolve to a node" {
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
	err := submitReview("", &PrInfo{ID: "PR", HeadRefOid: "abc"}, "COMMENT", "body", nil)
	if err == nil || err.Error() != "GitHub: no" {
		t.Errorf("err = %v", err)
	}
	if want := `{"query":"mutation($id: ID!) { deletePullRequestReview(input: {pullRequestReviewId: $id}) { clientMutationId } }","variables":{"id":"R1"}}`; len(*reqs) != 4 || (*reqs)[3] != want {
		t.Errorf("requests = %q", *reqs)
	}
}
