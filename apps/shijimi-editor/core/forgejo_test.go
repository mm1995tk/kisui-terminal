package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/prline"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// Which hosts are Forgejo: codeberg.org and gitea.com by their name, and a
// host the user named "forgejo" or "gitea". A name that only looks like one
// is GitHub, and GitHub and GitLab stay what they were.
func TestForgejoHostKind(t *testing.T) {
	named := map[string]string{"git.example.com": "forgejo", "code.example.com": "gitea", "codeberg.org": "github", "fj-work": "forgejo"}
	for host, want := range map[string]string{
		"codeberg.org":          hostGitHub, // the user says otherwise
		"gitea.com":             hostGitea,
		"git.example.com":       hostForgejo,
		"code.example.com":      hostGitea,
		"fj-work":               hostForgejo, // an alias, named by the user
		"forgejo.example.com":   hostGitHub,  // a name that looks like Forgejo is not enough
		"gitea.example.com":     hostGitHub,
		"codeberg.org.evil.com": hostGitHub,
		"codeberg.page":         hostGitHub,
		"github.com":            hostGitHub,
		"gitlab.com":            hostGitLab,
		"":                      hostGitHub,
	} {
		if got := prHostKind(host, named); got != want {
			t.Errorf("prHostKind(%q) = %q, want %q", host, got, want)
		}
	}
	if got := prHostKind("codeberg.org", nil); got != hostForgejo {
		t.Errorf("codeberg.org = %q", got)
	}
}

// The host of a folder is Forgejo only when its remote origin says so, and
// the folders that were on GitHub or GitLab still are.
func TestForgejoHostOfFolder(t *testing.T) {
	prSettingsFor(t, map[string]string{"git.example.com": "forgejo", "code.example.com": "gitea", "gl.example.com": "gitlab"}, "")
	kind := func(root string) string {
		switch prHostOf(root).(type) {
		case githubHost:
			return hostGitHub
		case gitlabHost:
			return hostGitLab
		case forgejoHost:
			return hostForgejo
		}
		return "?"
	}
	if got := kind(t.TempDir()); got != hostGitHub {
		t.Errorf("a folder that is not a repository is on %s", got)
	}
	for url, want := range map[string]string{
		"":                           hostGitHub,
		"https://github.com/o/r.git": hostGitHub,
		"git@github.com:o/r.git":     hostGitHub,
		"git@github.example-corp.com:team/app.git": hostGitHub,
		"work:o/r.git":                          hostGitHub,
		"/srv/git/r.git":                        hostGitHub,
		"https://gitlab.com/group/r.git":        hostGitLab,
		"https://gl.example.com/group/r.git":    hostGitLab,
		"https://codeberg.org/o/r.git":          hostForgejo,
		"git@codeberg.org:o/r.git":              hostForgejo,
		"ssh://git@codeberg.org/o/r.git":        hostForgejo,
		"https://gitea.com/o/r.git":             hostForgejo,
		"ssh://git@git.example.com:2222/o/r":    hostForgejo,
		"https://code.example.com/o/r.git":      hostForgejo,
		"https://forgejo.example.com/o/r.git":   hostGitHub, // nobody named it
		"https://example.com/codeberg.org/o/r":  hostGitHub,
		"https://codeberg.org.example.com/o/r":  hostGitHub,
		"https://user@Codeberg.org:443/o/r.git": hostForgejo,
	} {
		if got := kind(repoWithOrigin(t, url)); got != want {
			t.Errorf("origin %q is on %s, want %s", url, got, want)
		}
	}
	// only origin counts
	root := repoWithOrigin(t, "https://github.com/o/r.git")
	glGit(t, root, "remote", "add", "upstream", "https://codeberg.org/o/r.git")
	if got := kind(root); got != hostGitHub {
		t.Errorf("another remote on Codeberg made the folder %s", got)
	}
	// a folder that is not trusted is read the same way
	untrusted(t)
	root = repoWithOrigin(t, "https://codeberg.org/o/r.git")
	restrict(root, restrictFull)
	defer restrict(root, restrictOff)
	if got := kind(root); got != hostForgejo {
		t.Errorf("a folder that is not trusted is on %s", got)
	}
}

// In a folder that is not trusted tea runs only for the API, with the
// restriction's environment, and the checkout of a pull request (which is
// git here) does not run.
func TestRestrictedTea(t *testing.T) {
	args, env, err := restrictedArgs("tea", []string{"api", "--remote", "origin", "--include", "--method", "GET", "version"})
	if err != nil || !env || strings.Join(args, " ") != "api --remote origin --include --method GET version" {
		t.Errorf("tea api: %v, %v, %v", args, env, err)
	}
	for _, args := range [][]string{{"pr", "checkout", "7"}, {"pulls", "checkout", "7"}, {"clone", "o/r"}, {"login", "add"}, {}} {
		if _, _, err := restrictedArgs("tea", args); !errors.Is(err, errRestricted) {
			t.Errorf("tea %v: err = %v", args, err)
		}
	}
	untrusted(t)
	root := repoWithOrigin(t, "https://codeberg.org/o/r.git")
	restrict(root, restrictGuard)
	defer restrict(root, restrictOff)
	calls := fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		return teaAnswer{body: fjPullJSON(7, "feature", fjHeadSha, 1, 1)}
	})
	if err := checkoutPR(root, &PrInfo{ID: "7", Number: 7}); !errors.Is(err, errRestricted) {
		t.Errorf("the checkout in a folder that is not trusted: err = %v", err)
	}
	checkTea(t, "restricted checkout", calls, "GET repos/{owner}/{repo}/pulls/7")
	if out := glGit(t, root, "branch", "--list", "feature"); out != "" {
		t.Errorf("the checkout made a branch: %s", out)
	}
}

// teaCall is one run of tea in a test.
type teaCall struct {
	args  string
	stdin string
}

// teaAnswer is what the server answers in a test: status 0 is 200, total 0
// is no X-Total-Count header (give -1 for a count of 0).
type teaAnswer struct {
	status int
	total  int
	body   string
	stderr string // in place of the status and the headers
	err    error  // tea itself failed
}

// fakeTea replaces tea for the test: answer gives the answer of the server
// to a request. It checks that tea is run as `tea api --remote origin
// --include --method <method> [--data @-] <endpoint>`, and returns the runs
// so far, as "<method> <endpoint>[ <<< <body>]".
func fakeTea(t *testing.T, answer func(method, endpoint, body string) teaAnswer) *[]teaCall {
	t.Helper()
	var calls []teaCall
	old := teaRun
	teaRun = func(dir string, stdin []byte, args ...string) ([]byte, []byte, error) {
		line := strings.Join(args, " ")
		want := "api --remote origin --include --method "
		ok := len(args) >= 7 && strings.HasPrefix(line, want)
		if ok && stdin != nil {
			ok = len(args) == 9 && args[6] == "--data" && args[7] == "@-" && json.Valid(stdin)
		} else if ok {
			ok = len(args) == 7
		}
		if !ok {
			t.Errorf("ran tea %v (stdin %q)", args, stdin)
			return nil, nil, errors.New("not tea api")
		}
		method, endpoint := args[5], args[len(args)-1]
		calls = append(calls, teaCall{method + " " + endpoint, string(stdin)})
		a := answer(method, endpoint, string(stdin))
		if a.err != nil {
			return nil, []byte(a.stderr), a.err
		}
		if a.stderr != "" {
			return []byte(a.body), []byte(a.stderr), nil
		}
		if a.status == 0 {
			a.status = 200
		}
		head := fmt.Sprintf("HTTP/2.0 %d Status\nContent-Type: application/json\n", a.status)
		if a.total != 0 {
			head += fmt.Sprintf("X-Total-Count: %d\n", max(a.total, 0))
		}
		return []byte(a.body), []byte(head + "\n"), nil
	}
	t.Cleanup(func() { teaRun = old })
	return &calls
}

// fjList is the answer of a list with its count, as the server gives it.
func fjList(body string) teaAnswer {
	var items []json.RawMessage
	json.Unmarshal([]byte(body), &items)
	if len(items) == 0 {
		return teaAnswer{body: body, total: -1}
	}
	return teaAnswer{body: body, total: len(items)}
}

func checkTea(t *testing.T, what string, calls *[]teaCall, want ...string) {
	t.Helper()
	got := *calls
	*calls = nil
	if len(got) != len(want) {
		t.Errorf("%s: %d runs of tea, want %d:\n%v", what, len(got), len(want), got)
		return
	}
	for i := range want {
		g := got[i].args
		if got[i].stdin != "" {
			g += " <<< " + got[i].stdin
		}
		if g != want[i] {
			t.Errorf("%s: run %d is\n%s\nwant\n%s", what, i, g, want[i])
		}
	}
}

const fjHeadSha = "2222222222222222222222222222222222222222"

const fjPulls = "repos/{owner}/{repo}/pulls"

// fjPullJSON is a pull request as the API gives it.
func fjPullJSON(num int, branch, head string, headRepo, baseRepo int) string {
	return fmt.Sprintf(`{"id":900,"number":%d,"title":"t","html_url":"https://codeberg.org/o/r/pulls/%d","state":"open","merged":false,"draft":true,"user":{"login":"u"},"head":{"ref":%q,"sha":%q,"repo_id":%d},"base":{"ref":"main","sha":"b","repo_id":%d}}`,
		num, num, branch, head, headRepo, baseRepo)
}

// The list and the lookup of a pull request on Forgejo: the requests tea is
// run with, and what is read from the answers.
func TestForgejoPullRequests(t *testing.T) {
	one := fjPullJSON(7, "feature", fjHeadSha, 1, 1)
	other := `{"number":8,"title":"old","head":{"ref":"b"},"user":null}`
	calls := fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		if strings.Contains(endpoint, "pulls?") {
			return teaAnswer{body: `[` + one + `,null,` + other + `]`, total: 2}
		}
		return teaAnswer{body: one}
	})
	root := repoWithOrigin(t, "https://codeberg.org/o/r.git")
	h := forgejoHost{root: root}

	prs, err := h.listPRs()
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 || prs[1].Author.Login != "ghost" {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	checkTea(t, "list", calls, "GET "+fjPulls+"?state=open&limit=50&page=1")

	// the branch is asked for, and picked here too: a server that does not
	// know the parameter gives every pull request
	prs, err = h.branchPRs("feature")
	if err != nil || len(prs) != 1 || prs[0].Number != 7 {
		t.Errorf("the pull requests of the branch = %+v, %v", prs, err)
	}
	checkTea(t, "branch", calls, "GET "+fjPulls+"?state=open&head=feature&limit=50&page=1")
	// the name is escaped: it has no placeholder for tea and no parameter
	if _, err := h.branchPRs("feat/a b&state=all{owner}#x"); err != nil {
		t.Fatal(err)
	}
	checkTea(t, "branch name", calls, "GET "+fjPulls+"?state=open&head=feat%2Fa+b%26state%3Dall%7Bowner%7D%23x&limit=50&page=1")

	want := PrInfo{ID: "7", Number: 7, Title: "t", URL: "https://codeberg.org/o/r/pulls/7", HeadRefOid: fjHeadSha, HeadRefName: "feature", BaseRefName: "main", State: "OPEN", IsDraft: true, Host: hostForgejo}
	want.Author.Login = "u"
	pr, err := h.viewPR(7)
	if err != nil || *pr != want {
		t.Errorf("pr = %+v, %v", pr, err)
	}
	checkTea(t, "view", calls, "GET "+fjPulls+"/7")

	// without a number: the pull request of the branch checked out
	glGit(t, root, "commit", "-q", "--allow-empty", "-m", "one")
	glGit(t, root, "checkout", "-q", "-b", "feature")
	if pr, err = h.viewPR(0); err != nil || *pr != want {
		t.Errorf("the pull request of the branch = %+v, %v", pr, err)
	}
	checkTea(t, "view by branch", calls, "GET "+fjPulls+"?state=open&head=feature&limit=50&page=1")
	glGit(t, root, "checkout", "-q", "-b", "none")
	if _, err = h.viewPR(0); err == nil || msg.Of(err).Key != "fj.nopr" {
		t.Errorf("a branch without a pull request: err = %v", err)
	}
	*calls = nil

	// the state, and a pull request git could misread
	for body, state := range map[string]string{
		strings.Replace(one, `"merged":false`, `"merged":true`, 1):    "MERGED",
		strings.Replace(one, `"state":"open"`, `"state":"closed"`, 1): "CLOSED",
	} {
		fakeTea(t, func(string, string, string) teaAnswer { return teaAnswer{body: body} })
		if pr, err := h.viewPR(7); err != nil || pr.State != state {
			t.Errorf("state = %+v, %v, want %s", pr, err, state)
		}
	}
	for _, body := range []string{
		fjPullJSON(7, "feature", "abc", 1, 1),
		strings.Replace(one, `"ref":"main"`, `"ref":"--upload-pack=x"`, 1),
		`{"number":7}`,
	} {
		fakeTea(t, func(string, string, string) teaAnswer { return teaAnswer{body: body} })
		if _, err := h.viewPR(7); err == nil || msg.Of(err).Key != "fj.badpr" {
			t.Errorf("a pull request that cannot be used (%s): err = %v", body, err)
		}
	}
	// through the functions the rest of the editor calls, by the remote
	fakeTea(t, func(string, string, string) teaAnswer { return teaAnswer{body: one} })
	if pr, err := viewPR(root, 7); err != nil || pr.Host != hostForgejo {
		t.Errorf("viewPR in a folder on Codeberg = %+v, %v", pr, err)
	}
}

// A list is read to its end: by the count the server gives, or, without
// one, until a page is empty (a server may give fewer than it was asked).
func TestForgejoPages(t *testing.T) {
	n := 0
	page := func(from, n int) string {
		var items []string
		for i := range n {
			items = append(items, fmt.Sprintf(`{"number":%d,"head":{"ref":"b"}}`, from+i))
		}
		return "[" + strings.Join(items, ",") + "]"
	}
	h := forgejoHost{root: t.TempDir()}
	// 70 pull requests, 30 a page (the server's own limit), with the count
	calls := fakeTea(t, func(_, endpoint, _ string) teaAnswer {
		switch {
		case strings.HasSuffix(endpoint, "page=1"):
			return teaAnswer{body: page(1, 30), total: 70}
		case strings.HasSuffix(endpoint, "page=2"):
			return teaAnswer{body: page(31, 30), total: 70}
		}
		return teaAnswer{body: page(61, 10), total: 70}
	})
	prs, err := h.branchPRs("b")
	if err != nil || len(prs) != 70 || prs[69].Number != 70 {
		t.Errorf("%d pull requests, %v", len(prs), err)
	}
	if len(*calls) != 3 {
		t.Errorf("%d requests for 3 pages", len(*calls))
	}
	// without the count: one more request, which is empty
	calls = fakeTea(t, func(_, endpoint, _ string) teaAnswer {
		if strings.HasSuffix(endpoint, "page=1") {
			return teaAnswer{body: page(1, 30)}
		}
		return teaAnswer{body: `[]`}
	})
	if prs, err = h.branchPRs("b"); err != nil || len(prs) != 30 || len(*calls) != 2 {
		t.Errorf("without a count: %d pull requests in %d requests, %v", len(prs), len(*calls), err)
	}
	// the list the user picks from stops at 100
	calls = fakeTea(t, func(string, string, string) teaAnswer {
		n += 50
		return teaAnswer{body: page(n, 50), total: 400}
	})
	if prs, err = h.listPRs(); err != nil || len(prs) != 100 || len(*calls) != 2 {
		t.Errorf("the list: %d pull requests in %d requests, %v", len(prs), len(*calls), err)
	}
	// a list that never ends is given up
	n = 0
	calls = fakeTea(t, func(string, string, string) teaAnswer { n++; return teaAnswer{body: page(n, 1)} })
	if _, err = h.branchPRs("b"); err != nil || len(*calls) != fjMaxPages {
		t.Errorf("a list without an end: %d requests, %v", len(*calls), err)
	}
	// a server that gives the same page whatever page is asked for
	calls = fakeTea(t, func(string, string, string) teaAnswer { return teaAnswer{body: page(1, 3)} })
	if prs, err = h.branchPRs("b"); err != nil || len(prs) != 3 || len(*calls) != 2 {
		t.Errorf("a server without pages: %d pull requests in %d requests, %v", len(prs), len(*calls), err)
	}
	// a count of 0
	calls = fakeTea(t, func(string, string, string) teaAnswer { return teaAnswer{body: `[]`, total: -1} })
	if prs, err = h.listPRs(); err != nil || len(prs) != 0 || len(*calls) != 1 {
		t.Errorf("an empty list: %v, %d requests, %v", prs, len(*calls), err)
	}
}

// What a request that did not go well becomes: tea prints the body of an
// error and ends well, so the status is read from what --include writes.
func TestForgejoErrors(t *testing.T) {
	h := forgejoHost{root: t.TempDir()}
	for what, c := range map[string]struct {
		answer teaAnswer
		want   string // the key of the message, or the text of the error
	}{
		"not found":          {teaAnswer{status: 404, body: `{"message":"The target couldn't be found.","url":"https://codeberg.org/api/swagger"}`}, "Forgejo: The target couldn't be found."},
		"refused":            {teaAnswer{status: 422, body: `{"message":"approve your own pull is not allowed\nmore","url":"u"}`}, "Forgejo: approve your own pull is not allowed"},
		"no message":         {teaAnswer{status: 500, body: `<html>`}, "Forgejo: HTTP 500"},
		"no login, tea 0.13": {teaAnswer{body: `{"message":"x"}`, stderr: "NOTE: no gitea login detected, falling back to login 'other' in non-interactive mode.\nHTTP/2.0 404 Not Found\n"}, "fj.nologin"},
		"no login":           {teaAnswer{body: `{"message":"x"}`, stderr: "NOTE: no login matched this repository, falling back to login 'other' in non-interactive mode.\nHTTP/2.0 200 OK\n"}, "fj.nologin"},
		"no login, refused":  {teaAnswer{stderr: "NOTE: no login matched this repository, falling back to login 'other' in non-interactive mode.\nHTTP/2.0 404 Not Found\n"}, "fj.nologin"},
		"tea failed":         {teaAnswer{err: errors.New("tea: no gitea login configured. To start using tea, first run")}, "tea: no gitea login configured. To start using tea, first run"},
		"no status":          {teaAnswer{body: `{"number":7}`, stderr: "\n"}, "fj.oldtea"},
		"not JSON":           {teaAnswer{body: `<html>`}, "invalid character '<' looking for beginning of value"},
	} {
		fakeTea(t, func(string, string, string) teaAnswer { return c.answer })
		_, err := h.viewPR(7)
		if err == nil {
			t.Errorf("%s: no error", what)
			continue
		}
		got := err.Error()
		if k := msg.Of(err).Key; k != "" {
			got = k
		}
		if got != c.want {
			t.Errorf("%s: err = %q, want %q", what, got, c.want)
		}
	}
	// the status line and the count, as tea writes them
	for stderr, want := range map[string][2]int{
		"HTTP/2.0 200 OK\nX-Total-Count: 12\n\n":                     {200, 12},
		"HTTP/1.1 404 Not Found\r\nContent-Type: text/plain\r\n\r\n": {404, -1},
		"x-total-count: 3\nHTTP/2.0 201 Created\n":                   {201, 3},
		"warning: something\nHTTP/2.0 204 No Content\n":              {204, -1},
		"":                                    {0, -1},
		"HTTP/2.0 abc\nX-Total-Count: many\n": {0, -1},
	} {
		if status, total := fjHead([]byte(stderr)); status != want[0] || total != want[1] {
			t.Errorf("fjHead(%q) = %d, %d, want %v", stderr, status, total, want)
		}
	}
}

// fjRepoWithHistory makes a repository on Codeberg whose a.txt has three
// lines, and line 2 changed in the second commit. It returns the folder and
// the two commits.
func fjRepoWithHistory(t *testing.T) (root, first, head string) {
	t.Helper()
	root = repoWithOrigin(t, "https://codeberg.org/o/r.git")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "one")
	first = glGit(t, root, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\nTWO\nthree\n"), 0o644)
	glGit(t, root, "commit", "-qam", "two")
	return root, first, glGit(t, root, "rev-parse", "HEAD")
}

// The reviews of a pull request become threads: the comments on one line of
// one file are one thread, a comment whose line changed since is outdated,
// and a review not sent yet is not read.
func TestForgejoLoadReview(t *testing.T) {
	prSettingsFor(t, nil, "")
	root, first, head := fjRepoWithHistory(t)
	comment := func(id, review int, path string, pos, orig int, commit, when, more string) string {
		return fmt.Sprintf(`{"id":%d,"body":"c%d","user":{"login":"u%d"},"pull_request_review_id":%d,"created_at":"2026-01-%sT00:00:00Z","path":%q,"commit_id":%q,"position":%d,"original_position":%d%s}`,
			id, id, id, review, when, path, commit, pos, orig, more)
	}
	answers := map[string]teaAnswer{
		"GET " + fjPulls + "/7/reviews?limit=50&page=1": {total: 6, body: `[
			{"id":1,"state":"COMMENT","commit_id":"` + first + `","comments_count":4,"user":{"login":"a"}},
			{"id":2,"state":"APPROVED","commit_id":"` + head + `","comments_count":0},
			{"id":3,"state":"PENDING","commit_id":"` + head + `","comments_count":1,"user":{"login":"me"}},
			{"id":4,"state":"REQUEST_CHANGES","commit_id":"` + head + `","comments_count":5},
			{"id":5,"state":"REQUEST_REVIEW","comments_count":0},
			{"id":6,"state":"COMMENT","commit_id":"` + first + `","comments_count":1}]`},
		// written at the first commit: line 1 is as it was, line 2 changed
		// since, the file gone.txt is not there any more
		"GET " + fjPulls + "/7/reviews/1/comments": {body: `[` +
			comment(11, 1, "a.txt", 1, 0, first, "02", `,"resolver":{"login":"r"}`) + `,` +
			comment(12, 1, "a.txt", 2, 0, first, "02", "") + `,` +
			comment(13, 1, "gone.txt", 1, 0, first, "02", "") + `,` +
			comment(14, 1, "a.txt", 0, 3, first, "02", "") + `]`},
		// written at the head: a reply on line 1 (an older comment of the
		// same line, by its commit), line 2 again (a new thread: the line is
		// of another commit now), a range, the base side, and one without a
		// line
		"GET " + fjPulls + "/7/reviews/4/comments": {body: `[` +
			comment(41, 4, "a.txt", 1, 0, first, "03", `,"resolver":null`) + `,` +
			comment(42, 4, "a.txt", 2, 0, head, "03", "") + `,` +
			comment(43, 4, "a.txt", 2, 0, head, "03", `,"extra_lines_count":1`) + `,` +
			comment(44, 4, "a.txt", 0, 2, head, "03", "") + `,` +
			comment(45, 4, "a.txt", 0, 0, head, "03", "") + `]`},
		// an older comment on line 1, read last: it is first in its thread
		"GET " + fjPulls + "/7/reviews/6/comments": {body: `[` + comment(61, 6, "a.txt", 1, 0, first, "01", "") + `]`},
	}
	calls := fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		a, ok := answers[method+" "+endpoint]
		if !ok {
			return teaAnswer{status: 404}
		}
		return a
	})
	pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: head, URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
	d, err := loadReview(root, pr)
	if err != nil {
		t.Fatal(err)
	}
	checkTea(t, "load", calls,
		"GET "+fjPulls+"/7/reviews?limit=50&page=1",
		"GET "+fjPulls+"/7/reviews/1/comments",
		"GET "+fjPulls+"/7/reviews/4/comments",
		"GET "+fjPulls+"/7/reviews/6/comments")
	var got []string
	for _, th := range d.threads {
		var who []string
		for _, c := range th.Comments {
			who = append(who, c.Author+"="+c.Body)
		}
		side, start, line := sideLines(th)
		got = append(got, fmt.Sprintf("%s %s %s %d-%d file=%v resolved=%v outdated=%v %s", th.ID, th.Path, side, start, line, th.File, th.Resolved, th.Outdated, strings.Join(who, ",")))
	}
	want := []string{
		// not resolved: the first comment of the thread (61) is not
		"61:6:1:a.txt a.txt RIGHT 0-1 file=false resolved=false outdated=false u61=c61,u11=c11,u41=c41",
		"12:1:2:a.txt a.txt RIGHT 0-0 file=false resolved=false outdated=true u12=c12",
		"13:1:1:gone.txt gone.txt RIGHT 0-0 file=false resolved=false outdated=true u13=c13",
		"14:1:-3:a.txt a.txt LEFT 0-0 file=false resolved=false outdated=true u14=c14",
		"42:4:2:a.txt a.txt RIGHT 0-2 file=false resolved=false outdated=false u42=c42,u43=c43",
		"44:4:-2:a.txt a.txt LEFT 0-2 file=false resolved=false outdated=false u44=c44",
		"45:4:0:a.txt a.txt RIGHT 0-0 file=true resolved=false outdated=false u45=c45",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("threads:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// the first comment resolved is the thread resolved; a range of lines
	fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		if strings.Contains(endpoint, "/comments") {
			return teaAnswer{body: `[` + comment(71, 7, "a.txt", 2, 0, head, "01", `,"resolver":{"login":"r"},"extra_lines_count":1`) + `]`}
		}
		return fjList(`[{"id":7,"state":"COMMENT","commit_id":"` + head + `","comments_count":1}]`)
	})
	d, err = loadReview(root, pr)
	if err != nil || len(d.threads) != 1 || !d.threads[0].Resolved || d.threads[0].Lines != prline.Lines(prline.Head, 2, 3) {
		t.Errorf("a resolved range: %+v, %v", d.threads, err)
	}

	// a failure of a request is the failure of the load
	fakeTea(t, func(string, string, string) teaAnswer { return teaAnswer{status: 500, body: `{"message":"boom"}`} })
	if _, err := loadReview(root, pr); err == nil || err.Error() != "Forgejo: boom" {
		t.Errorf("err = %v", err)
	}
	if _, err := loadReview(root, &PrInfo{ID: "x", Number: 0, Host: hostForgejo}); err == nil || msg.Of(err).Key != "fj.badpr" {
		t.Errorf("a pull request without a number: err = %v", err)
	}
}

// fjRepoWithPull is a repository with a pull request of two commits on the
// branch main. The base has the lines one to five. The first commit adds NEW
// after two and removes four; the second (the head) adds TOP at the top and
// changes five.
func fjRepoWithPull(t *testing.T) (root, base, first, head string) {
	t.Helper()
	root = repoWithOrigin(t, "https://codeberg.org/o/r.git")
	commit := func(text string) string {
		os.WriteFile(filepath.Join(root, "a.txt"), []byte(text), 0o644)
		glGit(t, root, "add", ".")
		glGit(t, root, "commit", "-qm", "c")
		return glGit(t, root, "rev-parse", "HEAD")
	}
	base = commit("one\ntwo\nthree\nfour\nfive\n")
	glGit(t, root, "branch", "-M", "main")
	glGit(t, root, "checkout", "-q", "-b", "topic")
	first = commit("one\ntwo\nNEW\nthree\nfive\n")
	head = commit("TOP\none\ntwo\nNEW\nthree\nFIVE\n")
	return root, base, first, head
}

// The server keeps the line of a comment as it counted in the head commit
// its review was made at (position), or in the base of that commit
// (original_position), and does not move it when a later commit moves the
// line. A thread is on the line the comment is about in the head of now: an
// added line, a line the pull request does not change (on either side), a
// removed line (the base side), and each of them written at an older commit.
func TestForgejoThreadLines(t *testing.T) {
	prSettingsFor(t, nil, "")
	root, base, first, head := fjRepoWithPull(t)
	comment := func(id, review, pos, orig int, commit, more string) string {
		return fmt.Sprintf(`{"id":%d,"body":"c","user":{"login":"u"},"pull_request_review_id":%d,"created_at":"2026-01-01T00:00:%02dZ","path":"a.txt","commit_id":%q,"position":%d,"original_position":%d%s}`,
			id, review, id, commit, pos, orig, more)
	}
	// diff_hunk: the lines of the diff down to the line of the comment
	hunk := func(lines ...string) string {
		b, _ := json.Marshal(strings.Join(lines, "\n"))
		return `,"diff_hunk":` + string(b)
	}
	answers := map[string]teaAnswer{
		"GET " + fjPulls + "/7/reviews?limit=50&page=1": {total: 2, body: `[
			{"id":1,"state":"COMMENT","commit_id":"` + first + `","comments_count":10},
			{"id":2,"state":"COMMENT","commit_id":"` + head + `","comments_count":5}]`},
		// written at the first commit (one two NEW three five; the base has
		// four after three). commit_id is the commit that last changed the
		// line, as the server finds it with git blame
		"GET " + fjPulls + "/7/reviews/1/comments": {body: `[` +
			comment(11, 1, 2, 0, base, "") + `,` + // two: not changed
			comment(12, 1, 3, 0, first, "") + `,` + // NEW: added
			comment(13, 1, 5, 0, base, "") + `,` + // five: changed since
			comment(14, 1, 0, 4, base, hunk("@@ -1,5 +1,5 @@", " one", " two", "+NEW", " three", "-four")) + `,` + // four of the base: removed
			comment(15, 1, 0, 3, base, hunk("@@ -1,5 +1,5 @@", " one", " two", "+NEW", " three")) + `,` + // three of the base: not changed
			comment(16, 1, 1, 0, base, `,"extra_lines_count":1`) + `,` + // one to two
			comment(17, 1, 4, 0, base, `,"extra_lines_count":1`) + `,` + // three to five: five changed since
			// without diff_hunk, a line of the base of an older commit is
			// not known to be the line the comment was written on
			comment(18, 1, 0, 3, first, "") + `,` +
			comment(19, 1, 0, 4, first, "") + `,` +
			comment(20, 1, 0, 1, first, `,"extra_lines_count":1`+hunk("@@ -1,5 +1,5 @@", " one", " two")) + `]`}, // one to two of the base
		// written at the head (TOP one two NEW three FIVE)
		"GET " + fjPulls + "/7/reviews/2/comments": {body: `[` +
			comment(21, 2, 3, 0, base, "") + `,` + // two: not changed
			comment(22, 2, 4, 0, first, "") + `,` + // NEW: added
			comment(25, 2, 0, 5, base, "") + `,` + // five of the base: changed
			comment(27, 2, 0, 5, first, hunk("@@ -2,4 +3,4 @@ one", " two", "+NEW", " three", "-four", "-five")) + `,` + // the same, with diff_hunk
			comment(26, 2, 0, 1, base, `,"extra_lines_count":1`) + `]`}, // one to two of the base
	}
	fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		a, ok := answers[method+" "+endpoint]
		if !ok {
			return teaAnswer{status: 404}
		}
		return a
	})
	pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: head, BaseRefName: "main", URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
	want := []string{
		"11:1:2:a.txt RIGHT 0-3 outdated=false",
		"12:1:3:a.txt RIGHT 0-4 outdated=false",
		"13:1:5:a.txt RIGHT 0-0 outdated=true",
		"14:1:-4:a.txt LEFT 0-4 outdated=false",
		"15:1:-3:a.txt RIGHT 0-5 outdated=false",
		"16:1:1:a.txt RIGHT 2-3 outdated=false",
		"17:1:4:a.txt RIGHT 0-0 outdated=true",
		"18:1:-3:a.txt LEFT 0-0 outdated=true",
		"19:1:-4:a.txt LEFT 0-0 outdated=true",
		"20:1:-1:a.txt RIGHT 2-3 outdated=false",
		"21:2:3:a.txt RIGHT 0-3 outdated=false",
		"22:2:4:a.txt RIGHT 0-4 outdated=false",
		"25:2:-5:a.txt LEFT 0-5 outdated=false",
		"26:2:-1:a.txt RIGHT 2-3 outdated=false",
		"27:2:-5:a.txt LEFT 0-5 outdated=false",
	}
	check := func(name string, want []string) {
		t.Helper()
		d, err := loadReview(root, pr)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, th := range d.threads {
			side, start, line := sideLines(th)
			got = append(got, fmt.Sprintf("%s %s %d-%d outdated=%v", th.ID, side, start, line, th.Outdated))
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant:\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	check("threads", want)

	// in a folder that is not trusted the lines are followed too: git diff
	// runs there (without the programs the settings of the folder name)
	untrusted(t)
	restrict(root, restrictGuard)
	check("in a folder that is not trusted", want)
	restrict(root, restrictOff)

	// the commit of an older review is not in the repository (the branch was
	// pushed by force): its comments are on no line. Those of the head stay
	answers["GET "+fjPulls+"/7/reviews?limit=50&page=1"] = teaAnswer{total: 2, body: `[
		{"id":1,"state":"COMMENT","commit_id":"` + strings.Repeat("0123", 10) + `","comments_count":10},
		{"id":2,"state":"COMMENT","commit_id":"` + head + `","comments_count":5}]`}
	gone := slices.Clone(want)
	for i, w := range gone[:10] {
		id, _, _ := strings.Cut(w, " ")
		side := "RIGHT"
		if strings.Contains(id, ":-") {
			side = "LEFT"
		}
		gone[i] = id + " " + side + " 0-0 outdated=true"
	}
	check("a review of a commit that is gone", gone)
}

// The base branch takes in the first commit of the pull request after
// comments were written on lines of the base at that commit. Their lines
// count in the base of then (one two three four five), which git no longer
// tells: the base of now has NEW as its line 3. A comment is not shown on a
// line that is not the one it was written on.
func TestForgejoBaseLineAfterTheBaseMoved(t *testing.T) {
	prSettingsFor(t, nil, "")
	root, base, first, head := fjRepoWithPull(t)
	glGit(t, root, "branch", "-f", "main", first)
	comment := func(id, review, orig int, hunk string) string {
		b, _ := json.Marshal(hunk)
		return fmt.Sprintf(`{"id":%d,"body":"c","pull_request_review_id":%d,"created_at":"2026-01-01T00:00:%02dZ","path":"a.txt","commit_id":%q,"original_position":%d,"diff_hunk":%s}`,
			id, review, id, base, orig, b)
	}
	fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		switch method + " " + endpoint {
		case "GET " + fjPulls + "/7/reviews?limit=50&page=1":
			return teaAnswer{total: 2, body: `[
				{"id":1,"state":"COMMENT","commit_id":"` + first + `","comments_count":4},
				{"id":2,"state":"COMMENT","commit_id":"` + head + `","comments_count":1}]`}
		case "GET " + fjPulls + "/7/reviews/1/comments":
			return teaAnswer{body: `[` +
				comment(11, 1, 3, "@@ -1,5 +1,5 @@\n one\n two\n+NEW\n three") + `,` + // three: line 3 of the base of now is NEW
				comment(12, 1, 4, "@@ -1,5 +1,5 @@\n one\n two\n+NEW\n three\n-four") + `,` + // four: line 4 of the base of now is three
				comment(13, 1, 2, "@@ -1,5 +1,5 @@\n one\n two") + `,` + // two: the same line in both bases
				comment(14, 1, 1, "") + `]`} // one, without diff_hunk
		case "GET " + fjPulls + "/7/reviews/2/comments":
			// written at the head, after the base moved: line 5 of the base
			// of now (five), which the head changes
			return teaAnswer{body: `[` + comment(21, 2, 5, "@@ -2,4 +3,4 @@\n two\n NEW\n three\n-five") + `]`}
		}
		return teaAnswer{status: 404}
	})
	pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: head, BaseRefName: "main", URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
	d, err := loadReview(root, pr)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, th := range d.threads {
		side, start, line := sideLines(th)
		got = append(got, fmt.Sprintf("%s %s %d-%d outdated=%v", th.ID, side, start, line, th.Outdated))
	}
	want := []string{
		"11:1:-3:a.txt LEFT 0-0 outdated=true",
		"12:1:-4:a.txt LEFT 0-0 outdated=true",
		"13:1:-2:a.txt RIGHT 0-3 outdated=false",
		"14:1:-1:a.txt LEFT 0-0 outdated=true",
		"21:2:-5:a.txt LEFT 0-5 outdated=false",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The commit of a review comes from the server and goes to git. One that is
// no commit id (here an option of git diff that writes a file) is not passed
// on: its comments are on no line, and nothing is written.
func TestForgejoReviewCommitIsNoOption(t *testing.T) {
	prSettingsFor(t, nil, "")
	root, base, _, head := fjRepoWithPull(t)
	out := filepath.Join(t.TempDir(), "written")
	for _, commit := range []string{"--output=" + out, "-O" + out, "main", head[:12]} {
		fakeTea(t, func(method, endpoint, _ string) teaAnswer {
			switch method + " " + endpoint {
			case "GET " + fjPulls + "/7/reviews?limit=50&page=1":
				b, _ := json.Marshal([]fjReview{{ID: 1, State: "COMMENT", CommitID: commit, CommentsCount: 2}})
				return teaAnswer{total: 1, body: string(b)}
			case "GET " + fjPulls + "/7/reviews/1/comments":
				return teaAnswer{body: `[
					{"id":11,"body":"c","pull_request_review_id":1,"path":"a.txt","commit_id":"` + base + `","position":2},
					{"id":12,"body":"c","pull_request_review_id":1,"path":"a.txt","commit_id":"` + base + `","original_position":3}]`}
			}
			return teaAnswer{status: 404}
		})
		pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: head, BaseRefName: "main", URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
		d, err := loadReview(root, pr)
		if err != nil {
			t.Fatal(err)
		}
		for _, th := range d.threads {
			if !th.Outdated || th.Lines.HasLine() {
				t.Errorf("review at %q: thread %s is on %+v, outdated=%v; want on no line", commit, th.ID, th.Lines, th.Outdated)
			}
		}
		if len(d.threads) != 2 {
			t.Errorf("review at %q: %d threads, want 2", commit, len(d.threads))
		}
		if _, err := os.Stat(out); err == nil {
			t.Fatalf("review at %q: git wrote %s", commit, out)
		}
	}
}

// fjRepoWithCommits makes a repository whose a.txt is each of texts in
// turn, one commit each, and returns the folder and the commits. before runs
// before each commit, with its number.
func fjRepoWithCommits(t *testing.T, before func(root string, i int), texts ...string) (root string, commits []string) {
	t.Helper()
	root = repoWithOrigin(t, "https://codeberg.org/o/r.git")
	for i, text := range texts {
		os.WriteFile(filepath.Join(root, "a.txt"), []byte(text), 0o644)
		if before != nil {
			before(root, i)
		}
		glGit(t, root, "add", ".")
		glGit(t, root, "commit", "-qm", "c")
		commits = append(commits, glGit(t, root, "rev-parse", "HEAD"))
	}
	return root, commits
}

// The settings of git do not change how lines are followed: with
// diff.interHunkContext, git diff would put the lines between two changes
// that are near into one hunk, and they would count as changed.
func TestFollowLinesWithInterHunkContext(t *testing.T) {
	prSettingsFor(t, nil, "")
	root, c := fjRepoWithCommits(t, nil, "1\n2\n3\n4\n5\n6\n", "1\nB\n3\n4\nE\n6\n")
	glGit(t, root, "config", "diff.interHunkContext", "3")
	h := forgejoHost{root: root}
	for line := 3; line <= 4; line++ {
		if got, found := h.followLines(c[0], c[1], "a.txt", line, 0); got != line || found != lineSame {
			t.Errorf("line %d: %d, %v, want %d, %v", line, got, found, line, lineSame)
		}
	}
	if _, found := h.followLines(c[0], c[1], "a.txt", 2, 0); found != lineGone {
		t.Errorf("line 2: %v, want %v", found, lineGone)
	}
}

// A file git does not compare as text has no hunks in its diff: its lines
// cannot be followed, and are not taken as not changed.
func TestFollowLinesOfFileNotComparedAsText(t *testing.T) {
	prSettingsFor(t, nil, "")
	root, c := fjRepoWithCommits(t, func(root string, i int) {
		if i == 1 {
			os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("a.txt -diff\n"), 0o644)
		}
	}, "1\n2\n3\n4\n", "1\n2\nC\n4\n")
	if got, found := (forgejoHost{root: root}).followLines(c[0], c[1], "a.txt", 3, 0); got != 0 || found != lineUnknown {
		t.Errorf("%d, %v, want 0, %v", got, found, lineUnknown)
	}
}

// Lines are followed through a diff without context: the hunks above move
// them, a hunk that touches them (or adds between them) loses them.
func TestFollowInDiff(t *testing.T) {
	head := "diff --git a/a.txt b/a.txt\nindex 1..2 100644\n--- a/a.txt\n+++ b/a.txt\n"
	for _, c := range []struct {
		name, diff  string
		line, extra int
		want        int
		found       lineFound
	}{
		{"added at the top", head + "@@ -0,0 +1,2 @@\n+x\n+y\n", 1, 0, 3, lineSame},
		{"added just above", head + "@@ -2,0 +3 @@\n+x\n", 3, 0, 4, lineSame},
		{"added just below", head + "@@ -3,0 +4 @@\n+x\n", 3, 0, 3, lineSame},
		{"removed above", head + "@@ -1,2 +0,0 @@\n-x\n-y\n", 3, 0, 1, lineSame},
		{"changed above and below", head + "@@ -1 +1,3 @@\n-x\n+a\n+b\n+c\n@@ -9 +11 @@\n-y\n+z\n", 5, 1, 7, lineSame},
		{"the line changed", head + "@@ -3 +3 @@\n-x\n+y\n", 3, 0, 0, lineGone},
		{"the line removed", head + "@@ -2,3 +1,0 @@\n-x\n-y\n-z\n", 4, 0, 0, lineGone},
		{"the last line of a range changed", head + "@@ -4 +4 @@\n-x\n+y\n", 3, 1, 0, lineGone},
		{"added inside a range", head + "@@ -3,0 +4 @@\n+x\n", 3, 1, 0, lineGone},
		{"the file removed", "diff --git a/a.txt b/a.txt\ndeleted file mode 100644\n--- a/a.txt\n+++ /dev/null\n@@ -1 +0,0 @@\n-x\n", 1, 0, 0, lineGone},
		{"the file new", "diff --git a/a.txt b/a.txt\nnew file mode 100644\n--- /dev/null\n+++ b/a.txt\n@@ -0,0 +1 @@\n+x\n", 1, 0, 0, lineUnknown},
		{"a header that cannot be read", head + "@@ -x +y @@\n", 1, 0, 0, lineUnknown},
		{"not compared as text", "diff --git a/a.txt b/a.txt\nindex 1..2 100644\nBinary files a/a.txt and b/a.txt differ\n", 3, 0, 0, lineUnknown},
	} {
		if got, found := followInDiff(c.diff, c.line, c.extra); got != c.want || found != c.found {
			t.Errorf("%s: %d, %v, want %d, %v", c.name, got, found, c.want, c.found)
		}
	}
}

// A reply goes to the request Gitea has, and where that is missing, as a
// comment on the review of the thread (Forgejo). Resolving is Gitea's only.
func TestForgejoReplyAndResolve(t *testing.T) {
	pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: fjHeadSha, URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
	h := forgejoHost{root: t.TempDir()}
	missing := map[string]int{}
	calls := fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		for part, status := range missing {
			if strings.Contains(endpoint, part) {
				return teaAnswer{status: status, body: `{"message":"gone"}`}
			}
		}
		return teaAnswer{status: 201, body: `{"id":99}`}
	})
	// Gitea
	if err := h.replyThread(pr, "61:6:12:dir/a b.txt", "hello\n\"q\""); err != nil {
		t.Fatal(err)
	}
	checkTea(t, "reply on Gitea", calls, `POST `+fjPulls+`/7/comments/61/replies <<< {"body":"hello\n\"q\""}`)
	// Forgejo: no such request, so a comment on the review, on the line
	missing["/replies"] = 404
	if err := h.replyThread(pr, "61:6:12:dir/a:b.txt", "hi"); err != nil {
		t.Fatal(err)
	}
	checkTea(t, "reply on Forgejo", calls,
		`POST `+fjPulls+`/7/comments/61/replies <<< {"body":"hi"}`,
		`POST `+fjPulls+`/7/reviews/6/comments <<< {"body":"hi","new_position":12,"path":"dir/a:b.txt"}`)
	missing["/replies"] = 405
	if err := h.replyThread(pr, "61:6:-3:a.txt", "hi"); err != nil {
		t.Fatal(err)
	}
	checkTea(t, "reply on the base side", calls,
		`POST `+fjPulls+`/7/comments/61/replies <<< {"body":"hi"}`,
		`POST `+fjPulls+`/7/reviews/6/comments <<< {"body":"hi","old_position":3,"path":"a.txt"}`)
	// neither: said, with where to reply
	missing["/reviews/"] = 405
	if err := h.replyThread(pr, "61:6:12:a.txt", "hi"); err == nil || msg.Of(err).Key != "fj.noreply" || !strings.Contains(tt(msg.Of(err)), pr.URL) {
		t.Errorf("a server without replies: err = %v", err)
	}
	// another refusal is the server's own words, and nothing more is tried
	*calls = nil
	missing["/replies"] = 403
	if err := h.replyThread(pr, "61:6:12:a.txt", "hi"); err == nil || err.Error() != "Forgejo: gone" || len(*calls) != 1 {
		t.Errorf("a refused reply: err = %v, %d requests", err, len(*calls))
	}
	*calls = nil
	for _, id := range []string{"", "61", "61:6:12", "x:6:12:a.txt", "61:0:12:a.txt", "-1:6:12:a.txt", "61:6:12:", "../x:6:1:a"} {
		if err := h.replyThread(pr, id, "hi"); err == nil || msg.Of(err).Key != "fj.badpr" {
			t.Errorf("a reply to thread %q: err = %v", id, err)
		}
		if err := h.resolveThread(pr, id, true); err == nil || msg.Of(err).Key != "fj.badpr" {
			t.Errorf("resolving thread %q: err = %v", id, err)
		}
	}
	if len(*calls) != 0 {
		t.Errorf("a thread that cannot be one was asked about: %v", *calls)
	}

	clear(missing)
	if err := h.resolveThread(pr, "61:6:12:a.txt", true); err != nil {
		t.Fatal(err)
	}
	if err := h.resolveThread(pr, "61:6:12:a.txt", false); err != nil {
		t.Fatal(err)
	}
	checkTea(t, "resolve", calls, "POST "+fjPulls+"/comments/61/resolve", "POST "+fjPulls+"/comments/61/unresolve")
	for _, status := range []int{404, 405} {
		missing["/resolve"] = status
		if err := h.resolveThread(pr, "61:6:12:a.txt", true); err == nil || msg.Of(err).Key != "fj.noresolve" || !strings.Contains(tt(msg.Of(err)), pr.URL) {
			t.Errorf("a server without resolving (%d): err = %v", status, err)
		}
	}
	missing["/resolve"] = 403
	if err := h.resolveThread(pr, "61:6:12:a.txt", true); err == nil || err.Error() != "Forgejo: gone" {
		t.Errorf("a refused resolve: err = %v", err)
	}
}

// A review is sent in one request, after looking that the pull request did
// not move and that no review of the user waits unsent. What a failed
// request left is deleted.
func TestForgejoSubmitReview(t *testing.T) {
	pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: fjHeadSha, URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
	h := forgejoHost{root: t.TempDir()}
	threads := []*PrThread{
		{Path: "a.go", Lines: prline.Line(prline.Head, 3), Pending: true, Comments: []PrComment{{Body: "one"}}},
		{Path: "dir/b c.go", Lines: prline.Lines(prline.Head, 10, 10), Pending: true, Comments: []PrComment{{Body: "two\n<x>"}}},
		// a line of the base goes as old_position
		{Path: "a.go", Lines: prline.Line(prline.Base, 4), Pending: true, Comments: []PrComment{{Body: "base"}}},
	}
	head, reviews, post := fjHeadSha, `[]`, teaAnswer{body: `{"id":5,"state":"COMMENT"}`}
	afterPost := ""
	var userAfterPost *teaAnswer
	posted := false
	calls := fakeTea(t, func(method, endpoint, _ string) teaAnswer {
		switch {
		case method == "GET" && endpoint == fjPulls+"/7":
			return teaAnswer{body: fjPullJSON(7, "feature", head, 1, 1)}
		case method == "GET" && strings.Contains(endpoint, "/reviews?"):
			if posted && afterPost != "" {
				return fjList(afterPost)
			}
			return fjList(reviews)
		case method == "GET" && endpoint == "user":
			if posted && userAfterPost != nil {
				return *userAfterPost
			}
			return teaAnswer{body: `{"login":"me"}`}
		case method == "POST":
			posted = true
			return post
		case method == "DELETE":
			return teaAnswer{status: 204}
		}
		return teaAnswer{status: 404}
	})
	getPull, getReviews := "GET "+fjPulls+"/7", "GET "+fjPulls+"/7/reviews?limit=50&page=1"

	if err := h.submitReview(pr, "COMMENT", "", threads); err != nil {
		t.Fatal(err)
	}
	checkTea(t, "comment", calls, getPull, getReviews,
		`POST `+fjPulls+`/7/reviews <<< {"comments":[{"body":"one","new_position":3,"path":"a.go"},{"body":"two\n\u003cx\u003e","new_position":10,"path":"dir/b c.go"},{"body":"base","old_position":4,"path":"a.go"}],"commit_id":"`+fjHeadSha+`","event":"COMMENT"}`)

	// the events, as Forgejo names them, and the body of the review
	for event, want := range map[string]string{"APPROVE": "APPROVED", "REQUEST_CHANGES": "REQUEST_CHANGES", "COMMENT": "COMMENT"} {
		post = teaAnswer{body: `{"id":5,"state":"` + want + `"}`}
		if err := h.submitReview(pr, event, "all in all", nil); err != nil {
			t.Fatal(err)
		}
		checkTea(t, event, calls, getPull, getReviews,
			`POST `+fjPulls+`/7/reviews <<< {"body":"all in all","comments":[],"commit_id":"`+fjHeadSha+`","event":"`+want+`"}`)
	}

	// the server made it something else: sent, and said
	post = teaAnswer{body: `{"id":5,"state":"COMMENT"}`}
	err := h.submitReview(pr, "REQUEST_CHANGES", "b", nil)
	if but, ok := errors.AsType[*reviewSentBut](err); !ok || but.Key != "fj.sentas" {
		t.Errorf("a review sent as another: err = %v", err)
	}
	*calls = nil

	// what Forgejo does not have is refused before anything is asked
	if err := h.submitReview(pr, "COMMENT", "", []*PrThread{{Path: "a.go", File: true, Comments: []PrComment{{Body: "x"}}}}); err == nil || msg.Of(err).Key != "fj.nofile.pending" {
		t.Errorf("a comment on a file: err = %v", err)
	}
	if err := h.submitReview(pr, "COMMENT", "", []*PrThread{threads[0], {Path: "a.go", Lines: prline.Lines(prline.Head, 2, 4), Comments: []PrComment{{Body: "x"}}}}); err == nil || msg.Of(err).Key != "fj.norange.pending" {
		t.Errorf("a comment on a range: err = %v", err)
	}
	if len(*calls) != 0 {
		t.Errorf("asked the server before refusing: %v", *calls)
	}

	// the pull request moved on
	head = strings.Repeat("3", 40)
	if err := h.submitReview(pr, "COMMENT", "", threads); err == nil || msg.Of(err).Key != "fj.moved" {
		t.Errorf("a pull request that moved: err = %v", err)
	}
	checkTea(t, "moved", calls, getPull)
	head = fjHeadSha

	// a review of the user not sent yet would go out with this one
	reviews = `[{"id":1,"state":"COMMENT","user":{"login":"me"}},{"id":2,"state":"PENDING","user":{"login":"me"}}]`
	if err := h.submitReview(pr, "COMMENT", "", threads); err == nil || msg.Of(err).Key != "fj.pendingdraft" || !strings.Contains(tt(msg.Of(err)), pr.URL) {
		t.Errorf("with a review not sent: err = %v", err)
	}
	checkTea(t, "pending", calls, getPull, getReviews, "GET user")
	// one of another user (an administrator sees those) does not
	reviews = `[{"id":2,"state":"PENDING","user":{"login":"other"}}]`
	posted, post = false, teaAnswer{body: `{"id":5,"state":"COMMENT"}`}
	if err := h.submitReview(pr, "COMMENT", "", threads); err != nil || !posted {
		t.Errorf("with another user's review not sent: err = %v", err)
	}
	*calls = nil

	// a failure: the review the request left half-made is deleted, and the
	// other user's is not
	posted, post = false, teaAnswer{status: 500, body: `{"message":"CreateCodeComment"}`}
	afterPost = `[{"id":2,"state":"PENDING","user":{"login":"other"}},{"id":8,"state":"PENDING","user":{"login":"me"}},{"id":9,"state":"COMMENT","user":{"login":"me"}}]`
	if err := h.submitReview(pr, "COMMENT", "", threads); err == nil || err.Error() != "Forgejo: CreateCodeComment" {
		t.Errorf("a failed send: err = %v", err)
	}
	got := *calls
	if n := len(got); n != 7 || got[n-3].args != getReviews || got[n-2].args != "GET user" || got[n-1].args != "DELETE "+fjPulls+"/7/reviews/8" {
		t.Errorf("after a failed send: %v", got)
	}
	*calls = nil
	// who the user is cannot be read after the failure (the login is not
	// there, or the request fails), or a review has no writer: nothing is
	// known to be the user's, and nothing is deleted
	for name, c := range map[string]struct {
		user    teaAnswer
		reviews string
	}{
		"a user that cannot be read": {teaAnswer{status: 500, body: `{"message":"x"}`}, afterPost},
		"a user without a login":     {teaAnswer{body: `{}`}, afterPost},
		"a review without a writer":  {teaAnswer{body: `{"login":"me"}`}, `[{"id":2,"state":"PENDING","user":null},{"id":3,"state":"PENDING","user":{"login":""}},{"id":4,"state":"PENDING"}]`},
	} {
		posted, userAfterPost, afterPost = false, &c.user, c.reviews
		if err := h.submitReview(pr, "COMMENT", "", threads); err == nil || err.Error() != "Forgejo: CreateCodeComment" {
			t.Errorf("a failed send, %s: err = %v", name, err)
		}
		got = *calls
		if n := len(got); n != 6 || got[n-2].args != getReviews || got[n-1].args != "GET user" {
			t.Errorf("after a failed send, %s: %v", name, got)
		}
		*calls = nil
	}
	userAfterPost = nil
	// before the send, a review whose writer cannot be told stops it
	posted, afterPost, reviews = false, "", `[{"id":2,"state":"PENDING","user":null}]`
	if err := h.submitReview(pr, "COMMENT", "", threads); err == nil || msg.Of(err).Key != "fj.pendingdraft" || posted {
		t.Errorf("with a review of no writer not sent: err = %v, posted = %v", err, posted)
	}
	*calls = nil
	// a failure that left nothing deletes nothing
	posted, afterPost = false, `[]`
	reviews = `[]`
	if err := h.submitReview(pr, "COMMENT", "", threads); err == nil {
		t.Error("a failed send went well")
	}
	got = *calls
	if n := len(got); n != 4 || got[n-1].args != getReviews {
		t.Errorf("after a failed send that left nothing: %v", got)
	}
}

// fjOrigin makes a repository to be the remote origin, with the branch
// feature (pull request 7), a commit that is only the head of pull request
// 8 (from a fork), and a clone of it. It returns the clone and the folder
// the remote is pushed to from.
func fjOrigin(t *testing.T) (root, work string) {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "origin.git")
	work = repoWithOrigin(t, bare)
	glGit(t, work, "init", "-q", "--bare", bare)
	glGit(t, work, "checkout", "-q", "-b", "main")
	os.WriteFile(filepath.Join(work, "a.txt"), []byte("a\n"), 0o644)
	glGit(t, work, "add", ".")
	glGit(t, work, "commit", "-qm", "base")
	glGit(t, work, "checkout", "-q", "-b", "feature")
	glGit(t, work, "commit", "-q", "--allow-empty", "-m", "feature")
	glGit(t, work, "checkout", "-q", "-b", "fork", "main")
	glGit(t, work, "commit", "-q", "--allow-empty", "-m", "fork")
	glGit(t, work, "push", "-q", "origin", "main", "feature", "feature:refs/pull/7/head", "fork:refs/pull/8/head", "fork:refs/pull/9/head")
	root = filepath.Join(t.TempDir(), "clone")
	glGit(t, work, "clone", "-q", "--branch", "main", bare, root)
	return root, work
}

// The checkout of a pull request is the editor's own git: the branch of the
// repository, which the local one follows, or, for a fork, the ref of the
// pull request in a branch that pulls from it. A local branch that is not
// the pull request's is not touched.
func TestForgejoCheckout(t *testing.T) {
	root, work := fjOrigin(t)
	pulls := map[int]string{
		7:  fjPullJSON(7, "feature", glGit(t, work, "rev-parse", "feature"), 1, 1),
		8:  fjPullJSON(8, "patch", glGit(t, work, "rev-parse", "fork"), 2, 1),
		9:  fjPullJSON(9, "main", glGit(t, work, "rev-parse", "fork"), 2, 1), // a fork's main
		10: fjPullJSON(10, "refs/pull/10/head", fjHeadSha, 0, 1),             // the branch is gone
		11: fjPullJSON(11, "-evil", fjHeadSha, 1, 1),
		12: fjPullJSON(12, "missing", fjHeadSha, 1, 1), // not on origin
	}
	fakeTea(t, func(_, endpoint, _ string) teaAnswer {
		var n int
		fmt.Sscanf(endpoint, fjPulls+"/%d", &n)
		return teaAnswer{body: pulls[n]}
	})
	h := forgejoHost{root: root}
	branch := func() string { return glGit(t, root, "rev-parse", "--abbrev-ref", "HEAD") }
	checkout := func(n int) error { return h.checkoutPR(&PrInfo{ID: fmt.Sprint(n), Number: n}) }

	// the branch of the repository, followed
	if err := checkout(7); err != nil {
		t.Fatal(err)
	}
	if branch() != "feature" || glGit(t, root, "rev-parse", "HEAD") != glGit(t, work, "rev-parse", "feature") {
		t.Errorf("after the checkout of 7: on %s", branch())
	}
	if up := glGit(t, root, "rev-parse", "--abbrev-ref", "@{upstream}"); up != "origin/feature" {
		t.Errorf("the branch follows %s", up)
	}
	// again, from another branch: the local branch is there already
	glGit(t, root, "checkout", "-q", "main")
	if err := checkout(7); err != nil || branch() != "feature" {
		t.Errorf("the second checkout of 7: on %s, %v", branch(), err)
	}

	// a fork: the ref of the pull request, and r (git pull) follows it
	if err := checkout(8); err != nil {
		t.Fatal(err)
	}
	if branch() != "patch" || glGit(t, root, "rev-parse", "HEAD") != glGit(t, work, "rev-parse", "fork") {
		t.Errorf("after the checkout of 8: on %s", branch())
	}
	glGit(t, work, "checkout", "-q", "fork")
	glGit(t, work, "commit", "-q", "--allow-empty", "-m", "more")
	glGit(t, work, "push", "-q", "origin", "fork:refs/pull/8/head")
	glGit(t, root, "pull", "-q", "--ff-only")
	if glGit(t, root, "rev-parse", "HEAD") != glGit(t, work, "rev-parse", "fork") {
		t.Error("git pull did not follow the pull request")
	}
	glGit(t, root, "checkout", "-q", "main")
	if err := checkout(8); err != nil || branch() != "patch" {
		t.Errorf("the second checkout of 8: on %s, %v", branch(), err)
	}

	// a fork whose branch has the name of a local one: that one stays
	glGit(t, root, "checkout", "-q", "feature")
	mainWas := glGit(t, root, "rev-parse", "main")
	if err := checkout(9); err == nil || msg.Of(err).Key != "fj.branchtaken" {
		t.Errorf("a fork's main: err = %v", err)
	}
	if branch() != "feature" || glGit(t, root, "rev-parse", "main") != mainWas {
		t.Errorf("a fork's main moved the local one (on %s)", branch())
	}
	for _, n := range []int{10, 11} {
		if err := checkout(n); err == nil || msg.Of(err).Key != "fj.nobranch" {
			t.Errorf("the checkout of %d: err = %v", n, err)
		}
	}
	if err := checkout(12); err == nil || branch() != "feature" {
		t.Errorf("a branch that is not on origin: on %s, %v", branch(), err)
	}
	if err := checkout(0); err == nil || msg.Of(err).Key != "fj.badpr" {
		t.Errorf("a pull request without a number: err = %v", err)
	}

	// the head and the base are fetched from the ref of the pull request
	glGit(t, work, "commit", "-q", "--allow-empty", "-m", "again")
	glGit(t, work, "push", "-q", "origin", "fork:refs/pull/8/head")
	now := glGit(t, work, "rev-parse", "fork")
	h.fetchPR(&PrInfo{Number: 8, BaseRefName: "main"})
	if got := glGit(t, root, "cat-file", "-t", now); got != "commit" {
		t.Errorf("the head of the pull request after the fetch: %s", got)
	}
}

// The viewed marks are the editor's own on Forgejo, as on GitLab.
func TestForgejoViewed(t *testing.T) {
	prSettingsFor(t, nil, t.TempDir())
	fakeTea(t, func(string, string, string) teaAnswer { return fjList(`[]`) })
	root, _, head := fjRepoWithHistory(t)
	pr := &PrInfo{ID: "7", Number: 7, HeadRefOid: head, URL: "https://codeberg.org/o/r/pulls/7", Host: hostForgejo}
	if err := setViewed(root, pr, "a.txt", true); err != nil {
		t.Fatal(err)
	}
	if d, err := loadReview(root, pr); err != nil || !d.viewed["a.txt"] {
		t.Errorf("viewed = %v, %v", d.viewed, err)
	}
	if err := setViewed(root, pr, "a.txt", false); err != nil {
		t.Fatal(err)
	}
	if d, err := loadReview(root, pr); err != nil || d.viewed["a.txt"] {
		t.Errorf("viewed after the mark was taken away = %v, %v", d.viewed, err)
	}
}

// With a pull request of Forgejo shown, what Forgejo does not have is said
// when the comment is started, and the words do not name GitHub or GitLab.
// On GitHub the same keys work as before.
func TestForgejoLimitsInTheEditor(t *testing.T) {
	for _, host := range []string{"", hostForgejo} {
		a, _ := prApp(t)
		a.Gd.Pr.Host = host
		forgejo := host == hostForgejo
		// a line
		a.CurText().Buf.Cur = buffer.Pos{Row: 9}
		a.ReviewKey("c")
		if a.Composer == nil {
			t.Fatalf("host %q: no comment on a line (%s)", host, tt(a.Msg))
		}
		a.Composer = nil
		// a range of lines
		a.CurText().Buf.Anchor = &buffer.Pos{Row: 8}
		a.CurText().Buf.Cur = buffer.Pos{Row: 9, Col: 1}
		a.ReviewKey("c")
		if refused := a.Composer == nil && a.Msg.Key == "fj.norange"; refused != forgejo {
			t.Errorf("host %q: a comment on a range: composer=%v msg=%s", host, a.Composer != nil, tt(a.Msg))
		}
		a.Composer, a.CurText().Buf.Anchor = nil, nil
		// a whole file
		a.ReviewKey("C")
		if refused := a.Composer == nil && a.Msg.Key == "fj.nofile"; refused != forgejo {
			t.Errorf("host %q: a comment on a file: composer=%v msg=%s", host, a.Composer != nil, tt(a.Msg))
		}
		a.Composer = nil
		// the mark is said to be kept here
		a.handleViewed(viewedMsg{num: 7, path: "a.txt", viewed: true})
		if want := map[bool]string{true: "rv.viewedon.local.fj", false: "rv.viewedon"}[forgejo]; a.Msg.Key != want {
			t.Errorf("host %q: viewed says %s, want %s", host, a.Msg.Key, want)
		}
		// the comments an agent proposes: a range becomes its last line, and
		// one on a whole file is left out
		a.Ag = &agentState{}
		run := &agentRun{pr: 7}
		run.text.WriteString(`[{"path":"a.txt","line":10,"start_line":9,"body":"range"},{"path":"a.txt","line":0,"body":"whole"},{"path":"a.txt","line":1,"body":"far"}]`)
		a.Gd.Rv.Pending = nil
		a.placeReview(run)
		var got []string
		for _, th := range a.Gd.Rv.Pending {
			_, start, line := sideLines(th)
			got = append(got, fmt.Sprintf("%d-%d file=%v", start, line, th.File))
		}
		want := "9-10 file=false,0-0 file=true,0-0 file=true"
		if forgejo {
			want = "0-10 file=false"
		}
		if strings.Join(got, ",") != want {
			t.Errorf("host %q: proposed comments = %v, want %s", host, got, want)
		}
		if said := strings.Contains(tt(a.Msg), "sg.skippedwhole(2)"); said != forgejo {
			t.Errorf("host %q: after placing: %s", host, tt(a.Msg))
		}
	}
}
