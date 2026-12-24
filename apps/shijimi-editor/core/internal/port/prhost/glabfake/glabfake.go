// Package glabfake stands in for glab and a GitLab server in tests: the
// tests of prhost, and the tests of core that send a review to GitLab.
// Only test files import it.
package glabfake

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Call is one run of glab in a test.
type Call struct {
	Args  string // the arguments, joined by spaces
	Stdin string
}

func (c Call) String() string {
	if c.Stdin == "" {
		return c.Args
	}
	return c.Args + " <<< " + c.Stdin
}

// Runner is a glab for the test. answer gives what glab prints for a run (the
// method and the endpoint of `glab api`), or an error. Each run is added to
// calls.
func Runner(t testing.TB, answer func(method, endpoint string) (string, error), calls *[]Call) func(cmd *exec.Cmd, stdin []byte) ([]byte, error) {
	// every request names the server of origin: the calls are kept without it
	return func(cmd *exec.Cmd, stdin []byte) ([]byte, error) {
		args := cmd.Args[1:]
		if filepath.Base(cmd.Args[0]) != "glab" || len(args) < 6 || args[0] != "api" || args[1] != "--hostname" || args[2] != "gitlab.com" || args[3] != "--method" {
			t.Errorf("ran %v", cmd.Args)
			return nil, errors.New("not glab api")
		}
		*calls = append(*calls, Call{Args: "api " + strings.Join(args[3:], " "), Stdin: string(stdin)})
		out, err := answer(args[4], args[5])
		return []byte(out), err
	}
}

// Head is the head commit of the merge request of Review.
const Head = "1111111111111111111111111111111111111111"

// Review answers the requests of a review for the tests: merge request 7 of
// project 42 at Head, no drafts, GitLab 19.2, not yet approved, and the diff
// of a.go (line 2 added, the others unchanged) and b.go.
type Review struct {
	Version   string
	Drafts    string
	MR        string
	Approved  bool
	Diffs     string
	Reviewers string
	FailOn    string // the run (method and endpoint) that fails
	nextDraft int
}

// New is a Review in which the user (id 5) is a reviewer and GitLab takes a
// request for changes.
func New() *Review {
	r := Review{
		Version:   "19.2.0-ee",
		Drafts:    `[]`,
		MR:        `{"iid":7,"project_id":42,"sha":"` + Head + `","diff_refs":{"base_sha":"BASE","start_sha":"START","head_sha":"` + Head + `"}}`,
		Approved:  false,
		Diffs:     `[{"old_path":"a.go","new_path":"a.go","diff":"@@ -1,3 +1,4 @@\n a\n+N\n b\n c\n"},{"old_path":"was.go","new_path":"b.go","diff":""}]`,
		Reviewers: `[{"user":{"id":4,"username":"other"},"state":"reviewed"},{"user":{"id":5,"username":"me"},"state":"requested_changes"}]`,
		FailOn:    "",
		nextDraft: 0,
	}
	return &r
}

// NewWith is New with these reviewers, failing on the run failOn ("" for
// none).
func NewWith(reviewers, failOn string) *Review {
	r := New()
	r.Reviewers, r.FailOn = reviewers, failOn
	return r
}

// Answer is what glab prints for a run of `glab api`.
func (r *Review) Answer(method, endpoint string) (string, error) {
	if r.FailOn != "" && strings.HasPrefix(method+" "+endpoint, r.FailOn) {
		return `{"message":"no"}`, errors.New("glab: failed")
	}
	const mr = "projects/42/merge_requests/7"
	switch method + " " + endpoint {
	case "GET version":
		return `{"version":"` + r.Version + `"}`, nil
	case "GET " + mr + "/draft_notes?per_page=1":
		return r.Drafts, nil
	case "GET " + mr:
		return r.MR, nil
	case "GET " + mr + "/diffs?per_page=100&page=1":
		return r.Diffs, nil
	case "POST " + mr + "/draft_notes":
		r.nextDraft++
		return fmt.Sprintf(`{"id":%d}`, 100+r.nextDraft), nil
	case "GET user":
		return `{"id":5,"username":"me"}`, nil
	case "GET " + mr + "/reviewers?per_page=100&page=1":
		return r.Reviewers, nil
	case "GET " + mr + "/approvals":
		return fmt.Sprintf(`{"user_has_approved":%v}`, r.Approved), nil
	}
	return "", nil
}

// Repo makes a repository whose remote origin is url ("" = none).
func Repo(t testing.TB, url string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root := t.TempDir()
	git(t, root, "init", "-q")
	if url != "" {
		git(t, root, "remote", "add", "origin", url)
	}
	return root
}

func git(t testing.TB, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}
