package core

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/prline"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// The host of the URL of a remote, in the forms git takes.
func TestRemoteHost(t *testing.T) {
	for remote, want := range map[string]string{
		"https://github.com/o/r.git":                 "github.com",
		"https://GitLab.com/group/sub/r.git":         "gitlab.com",
		"https://user:secret@gitlab.com/g/r":         "gitlab.com",
		"http://git.example.com:8080/g/r.git":        "git.example.com",
		"ssh://git@gitlab.example.com:2222/g/r.git":  "gitlab.example.com",
		"git@gitlab.com:group/r.git":                 "gitlab.com",
		"git@github.com:o/r.git":                     "github.com",
		"work:o/r.git":                               "work",
		"gitlab.com:group/r.git":                     "gitlab.com",
		"git://example.com/r.git":                    "example.com",
		"/srv/git/r.git":                             "",
		"../r.git":                                   "",
		"./a:b/r.git":                                "",
		"file:///srv/git/r.git":                      "",
		"":                                           "",
		"https://exa mple.com/r":                     "",
		"git@bad host:o/r.git":                       "",
		"http://local_proxy@127.0.0.1:1234/git/o/r":  "127.0.0.1",
		"https://[::1]:8443/g/r.git":                 "::1",
		"ssh://git@ssh.github.com:443/o/r.git":       "ssh.github.com",
		"git@github.example-corp.com:team/app.git":   "github.example-corp.com",
		"https://codeberg.org/o/r.git":               "codeberg.org",
		"git@gitlab-work:group/r.git":                "gitlab-work",
		"https://gitlab.com.evil.example/group/r":    "gitlab.com.evil.example",
		"https://example.com/gitlab.com/group/r.git": "example.com",
	} {
		if got := remoteHost(remote); got != want {
			t.Errorf("remoteHost(%q) = %q, want %q", remote, got, want)
		}
	}
}

// Which kind of server a host is. Only gitlab.com and a host the user named
// are GitLab: every other host, and no host at all, is GitHub, as before
// there was a choice.
func TestPRHostKind(t *testing.T) {
	named := map[string]string{"git.example.com": "gitlab", "gitlab.example.com": "gitlab", "gitlab.internal": "github", "odd.example.com": "bitbucket", "gitlab-work": "gitlab"}
	for host, want := range map[string]string{
		"":                        hostGitHub,
		"github.com":              hostGitHub,
		"ssh.github.com":          hostGitHub,
		"github.example-corp.com": hostGitHub, // GitHub Enterprise
		"git.corp.example":        hostGitHub, // GitHub Enterprise, or anything
		"work":                    hostGitHub, // the alias of an SSH host
		"127.0.0.1":               hostGitHub,
		"codeberg.org":            hostForgejo,
		"gitlab.com.evil.example": hostGitHub, // a name that looks like GitLab is not enough
		"gitlab.example.org":      hostGitHub,
		"mygitlab.example.com":    hostGitHub,
		"example.com":             hostGitHub,
		"gitlab.com":              hostGitLab,
		"gitlab.example.com":      hostGitLab, // named by the user
		"git.example.com":         hostGitLab, // named by the user
		"gitlab-work":             hostGitLab, // an alias, named by the user
		"gitlab.internal":         hostGitHub, // the user says otherwise
		"odd.example.com":         hostGitHub, // a kind this version does not know
	} {
		if got := prHostKind(host, named); got != want {
			t.Errorf("prHostKind(%q) = %q, want %q", host, got, want)
		}
	}
	if got := prHostKind("git.example.com", nil); got != hostGitHub {
		t.Errorf("a host nobody named = %q", got)
	}
}

// repoWithOrigin makes a repository whose remote origin is url ("" = none).
func repoWithOrigin(t *testing.T, url string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root := t.TempDir()
	glGit(t, root, "init", "-q")
	if url != "" {
		glGit(t, root, "remote", "add", "origin", url)
	}
	return root
}

func glGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// prSettingsFor sets the settings of pull requests for the test.
func prSettingsFor(t *testing.T, hosts map[string]string, stateDir string) {
	t.Helper()
	prSettings.Lock()
	oldHosts, oldDir := prSettings.hosts, prSettings.stateDir
	prSettings.hosts, prSettings.stateDir = hosts, stateDir
	prSettings.Unlock()
	t.Cleanup(func() {
		prSettings.Lock()
		prSettings.hosts, prSettings.stateDir = oldHosts, oldDir
		prSettings.Unlock()
	})
}

// The host of a folder comes from its remote origin, and is GitHub whenever
// that does not say GitLab: also in a folder that is not a repository, one
// without the remote, and one that is not trusted.
func TestPRHostOfFolder(t *testing.T) {
	prSettingsFor(t, map[string]string{"git.example.com": "gitlab"}, "")
	isGitLab := func(root string) bool {
		_, ok := prHostOf(root).(gitlabHost)
		if _, gh := prHostOf(root).(githubHost); gh == ok {
			t.Fatalf("the host of %s is neither or both", root)
		}
		return ok
	}
	if isGitLab(t.TempDir()) {
		t.Error("a folder that is not a repository is on GitLab")
	}
	if isGitLab("") {
		t.Error("no folder is on GitLab")
	}
	for url, want := range map[string]bool{
		"":                           false,
		"https://github.com/o/r.git": false,
		"git@github.com:o/r.git":     false,
		"git@github.example-corp.com:team/app.git": false,
		"work:o/r.git":                          false,
		"/srv/git/r.git":                        false,
		"https://gitlab.com/group/r.git":        true,
		"git@gitlab.com:group/sub/r.git":        true,
		"ssh://git@gitlab.example.com:2222/g/r": false, // nobody named it
		"ssh://git@git.example.com:2222/g/r":    true,
		"https://git.example.com/g/r.git":       true,
	} {
		if got := isGitLab(repoWithOrigin(t, url)); got != want {
			t.Errorf("origin %q: GitLab = %v, want %v", url, got, want)
		}
	}
	// only origin counts: it is the remote the pull request is fetched from
	root := repoWithOrigin(t, "https://github.com/o/r.git")
	glGit(t, root, "remote", "add", "upstream", "https://gitlab.com/g/r.git")
	if isGitLab(root) {
		t.Error("another remote on GitLab made the folder GitLab")
	}
	// the URL git would use: url.<base>.insteadOf is applied
	root = repoWithOrigin(t, "gl:group/r.git")
	if isGitLab(root) {
		t.Error("an alias nobody named is GitLab")
	}
	glGit(t, root, "config", "url.git@gitlab.com:.insteadOf", "gl:")
	if !isGitLab(root) {
		t.Error("origin rewritten to gitlab.com is not GitLab")
	}
	// a folder that is not trusted is read the same way
	untrusted(t)
	root = repoWithOrigin(t, "https://gitlab.com/group/r.git")
	restrict(root, restrictFull)
	defer restrict(root, restrictOff)
	if !isGitLab(root) {
		t.Error("a folder that is not trusted is not GitLab")
	}
}

// The settings name the kind of a host, and reading them again takes the
// names away again.
func TestUsePRSettings(t *testing.T) {
	prSettingsFor(t, nil, "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := repoWithOrigin(t, "https://git.example.com/g/r.git")
	if prHostKindOf(root) != hostGitHub {
		t.Fatal("a host nobody named is not GitHub")
	}
	usePRSettings(&config.Config{PR: config.PR{Hosts: map[string]string{"git.example.com": "gitlab"}}}, config.Options{})
	if prHostKindOf(root) != hostGitLab {
		t.Error("the host the settings name is not GitLab")
	}
	if dir := filepath.Join(os.Getenv("XDG_STATE_HOME"), "shijimi-editor"); prSettings.stateDir != dir {
		t.Errorf("state directory = %q, want %q", prSettings.stateDir, dir)
	}
	usePRSettings(&config.Config{}, config.Options{})
	if prHostKindOf(root) != hostGitHub {
		t.Error("the name stayed after the settings lost it")
	}
}

// In a folder that is not trusted glab runs as gh does: with the
// restriction's environment, and never the checkout of a merge request.
func TestRestrictedGlab(t *testing.T) {
	args, env, err := restrictedArgs("glab", []string{"api", "--method", "GET", "version"})
	if err != nil || !env || strings.Join(args, " ") != "api --method GET version" {
		t.Errorf("glab api: %v, %v, %v", args, env, err)
	}
	if _, _, err := restrictedArgs("glab", []string{"mr", "checkout", "7"}); !errors.Is(err, errRestricted) {
		t.Errorf("glab mr checkout: err = %v", err)
	}
	untrusted(t)
	root := repoWithOrigin(t, "https://gitlab.com/group/r.git")
	restrict(root, restrictGuard)
	defer restrict(root, restrictOff)
	if err := checkoutPR(root, &PrInfo{ID: "5", Number: 7}); !errors.Is(err, errRestricted) {
		t.Errorf("the checkout in a folder that is not trusted: err = %v", err)
	}
}

// glabCall is one run of glab in a test.
type glabCall struct {
	args  string // the arguments, joined by spaces
	stdin string
}

func (c glabCall) String() string {
	if c.stdin == "" {
		return c.args
	}
	return c.args + " <<< " + c.stdin
}

// fakeGlab replaces glab for the test. answer gives what glab prints for a
// run (the method and the endpoint of `glab api`), or an error. It returns
// the runs so far.
func fakeGlab(t *testing.T, answer func(method, endpoint string) (string, error)) *[]glabCall {
	t.Helper()
	var calls []glabCall
	old := glabRun
	glabRun = func(dir string, stdin []byte, name string, args ...string) ([]byte, error) {
		if name != "glab" || len(args) < 4 || args[0] != "api" || args[1] != "--method" {
			t.Errorf("ran %s %v", name, args)
			return nil, errors.New("not glab api")
		}
		calls = append(calls, glabCall{strings.Join(args, " "), string(stdin)})
		out, err := answer(args[2], args[3])
		return []byte(out), err
	}
	t.Cleanup(func() { glabRun = old })
	return &calls
}

func checkCalls(t *testing.T, what string, calls *[]glabCall, want ...string) {
	t.Helper()
	got := *calls
	*calls = nil
	if len(got) != len(want) {
		t.Errorf("%s: %d runs of glab, want %d:\n%v", what, len(got), len(want), got)
		return
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Errorf("%s: run %d is\n%s\nwant\n%s", what, i, got[i], want[i])
		}
	}
}

const glHead = "1111111111111111111111111111111111111111"

const jsonIn = " --header Content-Type: application/json --input -"

// The list, the lookup and the fetch of a merge request on GitLab: the
// requests glab is run with, and what is read from the answers.
func TestGitLabMergeRequests(t *testing.T) {
	one := `{"iid":7,"project_id":42,"title":"t","web_url":"https://gitlab.com/g/r/-/merge_requests/7","sha":"` + glHead + `","source_branch":"feature","target_branch":"main","state":"opened","draft":true,"author":{"username":"u"},"diff_refs":{"base_sha":"b","start_sha":"s","head_sha":"` + glHead + `"}}`
	state := "opened"
	calls := fakeGlab(t, func(method, endpoint string) (string, error) {
		if strings.Contains(endpoint, "merge_requests?") {
			return `[` + one + `,{"iid":8,"title":"old","source_branch":"b","work_in_progress":true,"author":{"username":"v"}}]`, nil
		}
		return strings.Replace(one, `"opened"`, `"`+state+`"`, 1), nil
	})
	h := gitlabHost{root: t.TempDir()}

	prs, err := h.listPRs()
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 || !prs[1].IsDraft {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	checkCalls(t, "list", calls, "api --method GET projects/:fullpath/merge_requests?state=opened&per_page=100")

	if _, err := h.branchPRs("feat/a b&state=all:id#x"); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "branch", calls, "api --method GET projects/:fullpath/merge_requests?state=opened&per_page=100&source_branch=feat%2Fa+b%26state%3Dall%3Aid%23x")

	pr, err := h.viewPR(7)
	if err != nil {
		t.Fatal(err)
	}
	want := PrInfo{ID: "42", Number: 7, Title: "t", URL: "https://gitlab.com/g/r/-/merge_requests/7", HeadRefOid: glHead, HeadRefName: "feature", BaseRefName: "main", State: "OPEN", IsDraft: true, Host: hostGitLab}
	want.Author.Login = "u"
	if *pr != want {
		t.Errorf("pr = %+v", *pr)
	}
	checkCalls(t, "view", calls, "api --method GET projects/:fullpath/merge_requests/7")
	for gl, want := range map[string]string{"merged": "MERGED", "closed": "CLOSED", "locked": "OPEN", "opened": "OPEN"} {
		state = gl
		if pr, err := h.viewPR(7); err != nil || pr.State != want {
			t.Errorf("state %s = %+v, %v", gl, pr, err)
		}
	}
}

// The merge request of the current branch, and one git would misread.
func TestGitLabViewOfBranch(t *testing.T) {
	root := repoWithOrigin(t, "https://gitlab.com/g/r.git")
	os.WriteFile(filepath.Join(root, "a"), nil, 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "init")
	glGit(t, root, "checkout", "-qb", "feature")
	list, one := `[{"iid":9,"source_branch":"feature"}]`, `{"iid":9,"project_id":1,"sha":"`+glHead+`","target_branch":"main","state":"opened"}`
	calls := fakeGlab(t, func(method, endpoint string) (string, error) {
		if strings.Contains(endpoint, "merge_requests?") {
			return list, nil
		}
		return one, nil
	})
	pr, err := viewPR(root, 0)
	if err != nil || pr.Number != 9 {
		t.Fatalf("pr = %+v, %v", pr, err)
	}
	checkCalls(t, "view of the branch", calls,
		"api --method GET projects/:fullpath/merge_requests?state=opened&per_page=100&source_branch=feature",
		"api --method GET projects/:fullpath/merge_requests/9")
	list = `[]`
	if _, err := viewPR(root, 0); err == nil || !strings.Contains(tt(msg.Of(err)), "gl.nomr") {
		t.Errorf("no merge request: err = %v", err)
	}
	for _, bad := range []string{
		`{"iid":9,"project_id":1,"sha":"` + glHead + `","target_branch":"--upload-pack=x"}`,
		`{"iid":9,"project_id":1,"sha":"HEAD","target_branch":"main"}`,
		`{"iid":9,"project_id":1,"target_branch":"main"}`,
	} {
		one = bad
		if _, err := viewPR(root, 9); err == nil || !strings.Contains(tt(msg.Of(err)), "gl.badpr") {
			t.Errorf("%s: err = %v", bad, err)
		}
	}
}

// What GitLab says when a request fails is the error; without it, what glab
// says.
func TestGitLabErrors(t *testing.T) {
	answer := `{"message":"404 Project Not Found\nmore"}`
	fakeGlab(t, func(method, endpoint string) (string, error) {
		return answer, errors.New("glab: 404 Not Found (HTTP 404)")
	})
	h := gitlabHost{root: t.TempDir()}
	for body, want := range map[string]string{
		`{"message":"404 Project Not Found\nmore"}`:  "GitLab: 404 Project Not Found",
		`{"error":"insufficient_scope"}`:             "GitLab: insufficient_scope",
		`{"message":{"position":["is incomplete"]}}`: `GitLab: {"position":["is incomplete"]}`,
		``:            "glab: 404 Not Found (HTTP 404)",
		`<html>`:      "glab: 404 Not Found (HTTP 404)",
		`{"other":1}`: "glab: 404 Not Found (HTTP 404)",
		`[{"message":"an item of a list is not a word"}]`: "glab: 404 Not Found (HTTP 404)",
	} {
		answer = body
		if _, err := h.listPRs(); err == nil || err.Error() != want {
			t.Errorf("%s: err = %v, want %s", body, err, want)
		}
	}
}

// The checkout runs `glab mr checkout`, and the fetch takes the head of the
// merge request from the ref GitLab keeps it at.
func TestGitLabCheckoutAndFetch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in glab is a shell script")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	// the server: a repository with the head of merge request 7 at its ref
	server := t.TempDir()
	glGit(t, server, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(server, "a"), []byte("a\n"), 0o644)
	glGit(t, server, "add", ".")
	glGit(t, server, "commit", "-qm", "base")
	root := t.TempDir()
	glGit(t, root, "clone", "-q", server, ".")
	os.WriteFile(filepath.Join(server, "a"), []byte("b\n"), 0o644)
	glGit(t, server, "commit", "-qam", "base moved on")
	base := glGit(t, server, "rev-parse", "HEAD")
	glGit(t, server, "checkout", "-q", "--detach")
	os.WriteFile(filepath.Join(server, "a"), []byte("c\n"), 0o644)
	glGit(t, server, "commit", "-qam", "the merge request")
	head := glGit(t, server, "rev-parse", "HEAD")
	glGit(t, server, "update-ref", "refs/merge-requests/7/head", head)
	glGit(t, server, "update-ref", "refs/pull/7/head", base) // not the ref of GitLab

	h := gitlabHost{root: root}
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: head, BaseRefName: "main"}
	if SyncWith(root, head).Known {
		t.Fatal("the head is there before the fetch")
	}
	h.fetchPR(pr)
	if s := SyncWith(root, head); !s.Known || s.Behind != 2 || s.Ahead != 0 {
		t.Errorf("after the fetch: %+v", s)
	}
	if got := glGit(t, root, "rev-parse", "FETCH_HEAD"); got != head {
		t.Errorf("fetched %s, want the head of the merge request %s", got, head)
	}

	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	os.WriteFile(filepath.Join(bin, "glab"), []byte("#!/bin/sh\nprintf '%s ' \"$@\" >> "+log+"\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := h.checkoutPR(pr); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(log); string(b) != "mr checkout 7 " {
		t.Errorf("checkout ran glab with %q", b)
	}
}

// The discussions of a merge request as review threads: only those on the
// diff, with the line, the side, the range, and whether they are resolved or
// outdated; every page is read.
func TestGitLabLoadReview(t *testing.T) {
	note := func(body, pos string, more string) string {
		p := "null"
		if pos != "" {
			p = `{"head_sha":"` + glHead + `","old_path":"old.go","new_path":"a.go",` + pos + `}`
		}
		return `{"body":"` + body + `","created_at":"2026-01-02T03:04:05.678Z","author":{"username":"u"},"position":` + p + more + `}`
	}
	page1 := `[` + strings.Join([]string{
		// a line of the new side, resolved, with a reply
		`{"id":"aa01","notes":[` + note("line", `"position_type":"text","old_line":null,"new_line":9`, `,"resolvable":true,"resolved":true`) + `,{"body":"reply","author":{"username":""},"resolvable":true,"resolved":true}]}`,
		// a range of lines, one of its notes not resolved
		`{"id":"aa02","notes":[` + note("range", `"position_type":"text","old_line":4,"new_line":5,"line_range":{"start":{"line_code":"x_2_3","type":"new","old_line":null,"new_line":3},"end":{"line_code":"x_4_5","old_line":4,"new_line":5}}`, `,"resolvable":true,"resolved":true`) + `,` + note("again", "", `,"resolvable":true,"resolved":false`) + `]}`,
		// a removed line of a file whose name changed (old.go to a.go): the
		// thread is of the file as the diff names it, a.go
		`{"id":"aa03","notes":[` + note("left", `"position_type":"text","old_line":2,"new_line":null`, "") + `]}`,
		// a removed line of a file that has no new path
		`{"id":"aa08","notes":[{"body":"gone","author":{"username":"u"},"position":{"head_sha":"` + glHead + `","old_path":"gone.go","new_path":"","position_type":"text","old_line":4,"new_line":null}}]}`,
		// a file
		`{"id":"aa04","notes":[` + note("file", `"position_type":"file","old_line":null,"new_line":null`, "") + `]}`,
		// a comment on the merge request, and what GitLab wrote: not threads
		`{"id":"aa05","individual_note":true,"notes":[` + note("general", "", "") + `]}`,
		`{"id":"aa06","notes":[{"body":"added 1 commit","system":true,"position":null}]}`,
		// on an older version of the diff
		`{"id":"aa07","notes":[{"body":"old","author":{"username":"u"},"position":{"head_sha":"0000","new_path":"a.go","position_type":"text","new_line":3}}]}`,
	}, ",") + strings.Repeat(`,{"id":"ff","notes":[]}`, 92) + `]`
	page2 := `[{"id":"bb01","notes":[` + note("second page", `"position_type":"text","new_line":1`, "") + `]}]`
	calls := fakeGlab(t, func(method, endpoint string) (string, error) {
		if strings.HasSuffix(endpoint, "page=1") {
			return page1, nil
		}
		return page2, nil
	})
	prSettingsFor(t, nil, "")
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glHead, Host: hostGitLab}
	d, err := gitlabHost{root: t.TempDir()}.loadReview(pr)
	if err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "load", calls,
		"api --method GET projects/42/merge_requests/7/discussions?per_page=100&page=1",
		"api --method GET projects/42/merge_requests/7/discussions?per_page=100&page=2")
	var got []string
	for _, th := range d.threads {
		side, start, line := sideLines(th)
		s := fmt.Sprintf("%s %s:%d-%d %s file=%v resolved=%v outdated=%v", th.ID, th.Path, start, line, side, th.File, th.Resolved, th.Outdated)
		for _, c := range th.Comments {
			s += " [" + c.Author + ": " + c.Body + "]"
		}
		got = append(got, s)
	}
	want := []string{
		"aa01 a.go:0-9 RIGHT file=false resolved=true outdated=false [u: line] [ghost: reply]",
		"aa02 a.go:3-5 RIGHT file=false resolved=false outdated=false [u: range] [u: again]",
		"aa03 a.go:0-2 LEFT file=false resolved=false outdated=false [u: left]",
		"aa08 gone.go:0-4 LEFT file=false resolved=false outdated=false [u: gone]",
		"aa04 a.go:0-0 RIGHT file=true resolved=false outdated=false [u: file]",
		"aa07 a.go:0-0 RIGHT file=false resolved=false outdated=true [u: old]",
		"bb01 a.go:0-1 RIGHT file=false resolved=false outdated=false [u: second page]",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("threads =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if c := d.threads[0].Comments[0].Created; c.UTC().Format("2006-01-02 15:04:05") != "2026-01-02 03:04:05" {
		t.Errorf("created = %v", c)
	}
	if len(d.viewed) != 0 {
		t.Errorf("viewed = %v", d.viewed)
	}
}

// A reply and resolving send these requests; a pull request or a thread
// whose id is not what GitLab gives is not put into a request.
func TestGitLabReplyAndResolve(t *testing.T) {
	calls := fakeGlab(t, func(method, endpoint string) (string, error) { return `{}`, nil })
	h := gitlabHost{root: t.TempDir()}
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glHead}
	if err := h.replyThread(pr, "0a1b2c", "hello\n@file \"quoted\""); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "reply", calls, `api --method POST projects/42/merge_requests/7/discussions/0a1b2c/notes`+jsonIn+` <<< {"body":"hello\n@file \"quoted\""}`)
	if err := h.resolveThread(pr, "0a1b2c", true); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "resolve", calls, `api --method PUT projects/42/merge_requests/7/discussions/0a1b2c`+jsonIn+` <<< {"resolved":true}`)
	if err := h.resolveThread(pr, "0a1b2c", false); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "reopen", calls, `api --method PUT projects/42/merge_requests/7/discussions/0a1b2c`+jsonIn+` <<< {"resolved":false}`)
	for _, id := range []string{"", "../../7", ":id", "a/b", "abc?x=1", "PRRT_x"} {
		if err := h.replyThread(pr, id, "x"); err == nil {
			t.Errorf("thread %q was replied to", id)
		}
		if err := h.resolveThread(pr, id, true); err == nil {
			t.Errorf("thread %q was resolved", id)
		}
	}
	for _, bad := range []*PrInfo{{ID: "PR_abc", Number: 7}, {ID: ":id", Number: 7}, {ID: "", Number: 7}, {ID: "42/../1", Number: 7}, {ID: "42", Number: 0}, {ID: "-1", Number: 7}} {
		if err := h.replyThread(bad, "0a", "x"); err == nil {
			t.Errorf("pull request %+v was replied to", bad)
		}
		if _, err := h.loadReview(bad); err == nil {
			t.Errorf("pull request %+v was read", bad)
		}
		if err := h.submitReview(bad, "COMMENT", "x", nil); err == nil {
			t.Errorf("pull request %+v was reviewed", bad)
		}
	}
	checkCalls(t, "bad ids", calls)
}

// Where a line of the new side is in a diff, as GitLab names lines.
func TestGlLineOf(t *testing.T) {
	// old: 1 a, 2 b, 3 c, 4 d, 5 e, 6 f, 7 g, 8 h, 9 i, 10 j, 11 k, 12 l
	// new: a, B1, B2 (for b), c, d, e, f, g, h, i (j removed), k, l, M
	text := "@@ -1,4 +1,5 @@\n a\n-b\n+B1\n+B2\n c\n d\n@@ -7,6 +8,6 @@\n g\n h\n i\n-j\n k\n l\n+M\n\\ No newline at end of file\n"
	for line, want := range map[int]glLine{
		1:  {new: 1, old: 1},
		2:  {new: 2, old: 3, added: true}, // the old side stands after b there
		3:  {new: 3, old: 3, added: true},
		4:  {new: 4, old: 3},
		5:  {new: 5, old: 4},
		6:  {new: 6, old: 5}, // between the hunks
		7:  {new: 7, old: 6},
		8:  {new: 8, old: 7},
		10: {new: 10, old: 9},
		11: {new: 11, old: 11},
		12: {new: 12, old: 12},
		13: {new: 13, old: 13, added: true},
		20: {new: 20, old: 19}, // past the diff
	} {
		if got := glLineOf(text, prline.Head, line); got != want {
			t.Errorf("line %d = %+v, want %+v", line, got, want)
		}
	}
	// a new file: GitLab counts its old side from 0
	if got := glLineOf("@@ -0,0 +1,2 @@\n+x\n+y\n", prline.Head, 2); got != (glLine{new: 2, old: 0, added: true}) {
		t.Errorf("new file: %+v", got)
	}
	// no diff (a file only renamed): every line is unchanged
	if got := glLineOf("", prline.Head, 4); got != (glLine{new: 4, old: 4}) {
		t.Errorf("no diff: %+v", got)
	}
	// the output of git: the headers of the file are not lines
	git := "diff --git a/a.go b/a.go\nindex 1..2 100644\n--- a/a.go\n+++ b/a.go\n@@ -3,3 +3,4 @@ func x() {\n c\n+N\n d\n e\n"
	if got := glLineOf(git, prline.Head, 4); got != (glLine{new: 4, old: 4, added: true}) {
		t.Errorf("git diff, added: %+v", got)
	}
	if got := glLineOf(git, prline.Head, 5); got != (glLine{new: 5, old: 4}) {
		t.Errorf("git diff, unchanged: %+v", got)
	}
	if got := glLineOf(git, prline.Head, 2); got != (glLine{new: 2, old: 2}) {
		t.Errorf("git diff, before the hunk: %+v", got)
	}
}

// glReview answers the requests of a review for the tests: the merge request
// at glHead, no drafts, GitLab 19.2, not yet approved, and the diff of a.go
// (line 2 added, the others unchanged) and b.go.
type glReview struct {
	version   string
	drafts    string
	mr        string
	approved  bool
	diffs     string
	reviewers string
	failOn    string // the run (method and endpoint) that fails
	nextDraft int
}

func newGlReview() *glReview {
	return &glReview{
		version: "19.2.0-ee",
		drafts:  `[]`,
		// the user (id 5) is a reviewer, and GitLab takes a request for changes
		reviewers: `[{"user":{"id":4,"username":"other"},"state":"reviewed"},{"user":{"id":5,"username":"me"},"state":"requested_changes"}]`,
		mr:        `{"iid":7,"project_id":42,"sha":"` + glHead + `","diff_refs":{"base_sha":"BASE","start_sha":"START","head_sha":"` + glHead + `"}}`,
		diffs:     `[{"old_path":"a.go","new_path":"a.go","diff":"@@ -1,3 +1,4 @@\n a\n+N\n b\n c\n"},{"old_path":"was.go","new_path":"b.go","diff":""}]`,
	}
}

func newGlReviewWith(reviewers, failOn string) *glReview {
	r := newGlReview()
	r.reviewers, r.failOn = reviewers, failOn
	return r
}

func (r *glReview) answer(method, endpoint string) (string, error) {
	if r.failOn != "" && strings.HasPrefix(method+" "+endpoint, r.failOn) {
		return `{"message":"no"}`, errors.New("glab: failed")
	}
	const mr = "projects/42/merge_requests/7"
	switch method + " " + endpoint {
	case "GET version":
		return `{"version":"` + r.version + `"}`, nil
	case "GET " + mr + "/draft_notes?per_page=1":
		return r.drafts, nil
	case "GET " + mr:
		return r.mr, nil
	case "GET " + mr + "/diffs?per_page=100&page=1":
		return r.diffs, nil
	case "POST " + mr + "/draft_notes":
		r.nextDraft++
		return fmt.Sprintf(`{"id":%d}`, 100+r.nextDraft), nil
	case "GET user":
		return `{"id":5,"username":"me"}`, nil
	case "GET " + mr + "/reviewers?per_page=100&page=1":
		return r.reviewers, nil
	case "GET " + mr + "/approvals":
		return fmt.Sprintf(`{"user_has_approved":%v}`, r.approved), nil
	}
	return "", nil
}

// What is sent to GitLab for a review: the drafts with their places, the
// approval, and the publishing, to the letter.
func TestGitLabSubmitReview(t *testing.T) {
	const mr = "api --method %s projects/42/merge_requests/7"
	get := func(rest string) string { return fmt.Sprintf(mr, "GET") + rest }
	post := func(rest, body string) string {
		if body == "" {
			return fmt.Sprintf(mr, "POST") + rest
		}
		return fmt.Sprintf(mr, "POST") + rest + jsonIn + " <<< " + body
	}
	r := newGlReview()
	calls := fakeGlab(t, r.answer)
	h := gitlabHost{root: t.TempDir()}
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glHead, URL: "https://gitlab.com/g/r/-/merge_requests/7", Host: hostGitLab}
	threads := []*PrThread{
		{Path: "a.go", Lines: prline.Lines(prline.Head, 2, 3), Comments: []PrComment{{Body: "range"}}},
		{Path: "a.go", Lines: prline.Line(prline.Head, 2), Comments: []PrComment{{Body: "added"}}},
		{Path: "a.go", Lines: prline.Line(prline.Head, 9), Comments: []PrComment{{Body: "unchanged"}}},
		{Path: "b.go", Lines: prline.Line(prline.Head, 5), Comments: []PrComment{{Body: "renamed"}}},
		{Path: "b.go", File: true, Comments: []PrComment{{Body: "file"}}},
	}
	// the SHA-1 of "a.go" (printf a.go | sha1sum) starts the line codes
	const sha = "1bf4fdcca6c69b16320601b75601e06a8a68d102"
	shas := `"base_sha":"BASE","head_sha":"` + glHead + `",`
	if err := h.submitReview(pr, "REQUEST_CHANGES", "body", threads); err != nil {
		t.Fatal(err)
	}
	prelude := []string{get("/draft_notes?per_page=1"), get("")}
	checkCalls(t, "request changes", calls, append(append([]string{"api --method GET version"}, prelude...),
		get("/diffs?per_page=100&page=1"),
		post("/draft_notes", `{"note":"range","position":{`+shas+`"line_range":{"end":{"line_code":"`+sha+`_2_3","new_line":3,"old_line":2},"start":{"line_code":"`+sha+`_2_2","new_line":2,"type":"new"}},"new_line":3,"new_path":"a.go","old_line":2,"old_path":"a.go","position_type":"text","start_sha":"START"}}`),
		post("/draft_notes", `{"note":"added","position":{`+shas+`"new_line":2,"new_path":"a.go","old_path":"a.go","position_type":"text","start_sha":"START"}}`),
		post("/draft_notes", `{"note":"unchanged","position":{`+shas+`"new_line":9,"new_path":"a.go","old_line":8,"old_path":"a.go","position_type":"text","start_sha":"START"}}`),
		post("/draft_notes", `{"note":"renamed","position":{`+shas+`"new_line":5,"new_path":"b.go","old_line":5,"old_path":"was.go","position_type":"text","start_sha":"START"}}`),
		post("/draft_notes", `{"note":"file","position":{`+shas+`"new_path":"b.go","old_path":"was.go","position_type":"file","start_sha":"START"}}`),
		post("/draft_notes", `{"note":"body"}`),
		post("/draft_notes/bulk_publish", `{"reviewer_state":"requested_changes"}`),
		// whether GitLab took the request for changes
		"api --method GET user",
		get("/reviewers?per_page=100&page=1"),
	)...)

	if err := h.submitReview(pr, "COMMENT", "only a word", nil); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "comment", calls, append(prelude,
		post("/draft_notes", `{"note":"only a word"}`),
		post("/draft_notes/bulk_publish", ""),
	)...)

	if err := h.submitReview(pr, "APPROVE", "", nil); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "approve", calls, append(prelude,
		get("/approvals"),
		post("/approve", `{"sha":"`+glHead+`"}`),
	)...)

	// one who has approved is not made to approve again
	r.approved = true
	if err := h.submitReview(pr, "APPROVE", "fine", nil); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "approve again", calls, append(prelude,
		post("/draft_notes", `{"note":"fine"}`),
		get("/approvals"),
		post("/draft_notes/bulk_publish", ""),
	)...)
}

// A review that cannot be sent whole leaves nothing on GitLab: the drafts it
// made are deleted and its approval is taken back.
func TestGitLabSubmitReviewFailures(t *testing.T) {
	const mr = "projects/42/merge_requests/7"
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glHead, URL: "https://gitlab.com/g/r/-/merge_requests/7", Host: hostGitLab}
	threads := []*PrThread{
		{Path: "a.go", Lines: prline.Line(prline.Head, 2), Comments: []PrComment{{Body: "one"}}},
		{Path: "a.go", Lines: prline.Line(prline.Head, 3), Comments: []PrComment{{Body: "two"}}},
	}
	h := gitlabHost{root: t.TempDir()}
	// tail returns the runs after the first n, as "METHOD endpoint"
	tail := func(calls *[]glabCall, n int) string {
		var out []string
		for _, c := range (*calls)[min(n, len(*calls)):] {
			f := strings.Fields(c.args)
			out = append(out, f[2]+" "+strings.TrimPrefix(f[3], mr))
		}
		*calls = nil
		return strings.Join(out, ", ")
	}

	// a draft left on GitLab would go out with the review: nothing is sent
	r := newGlReview()
	r.drafts = `[{"id":1}]`
	calls := fakeGlab(t, r.answer)
	err := h.submitReview(pr, "COMMENT", "body", threads)
	if err == nil || !strings.Contains(tt(msg.Of(err)), "gl.pendingdraft") {
		t.Errorf("a draft left over: err = %v", err)
	}
	if got := tail(calls, 0); got != "GET /draft_notes?per_page=1" {
		t.Errorf("a draft left over: ran %s", got)
	}

	// the merge request moved on since it was read: the lines may not agree
	for _, moved := range []string{
		`{"sha":"2222222222222222222222222222222222222222","diff_refs":{"base_sha":"B","start_sha":"S","head_sha":"2222222222222222222222222222222222222222"}}`,
		`{"sha":"` + glHead + `","diff_refs":null}`,
		`{"sha":"` + glHead + `","diff_refs":{"base_sha":"B","start_sha":"S","head_sha":"2222222222222222222222222222222222222222"}}`,
	} {
		r = newGlReview()
		r.mr = moved
		calls = fakeGlab(t, r.answer)
		err = h.submitReview(pr, "APPROVE", "body", threads)
		if err == nil || !strings.Contains(tt(msg.Of(err)), "gl.moved") {
			t.Errorf("moved on: err = %v", err)
		}
		if got := tail(calls, 0); got != "GET /draft_notes?per_page=1, GET " {
			t.Errorf("moved on: ran %s", got)
		}
	}

	// an old GitLab would drop the request for changes without a word
	for version, refused := range map[string]bool{"19.0.5-ee": true, "17.11.2": true, "18.9.0-pre": true, "19.1.6-ee": true, "19.2.0": false, "19.10.1-ee": false, "20.0.0": false, "unknown": false} {
		r = newGlReview()
		r.version = version
		calls = fakeGlab(t, r.answer)
		err = h.submitReview(pr, "REQUEST_CHANGES", "body", nil)
		if got := err != nil && strings.Contains(tt(msg.Of(err)), "gl.norequest"); got != refused {
			t.Errorf("GitLab %s: err = %v", version, err)
		}
		if got := tail(calls, 0); refused && got != "GET version" {
			t.Errorf("GitLab %s: ran %s", version, got)
		}
		// a comment does not ask for the version
		if err := h.submitReview(pr, "COMMENT", "body", nil); err != nil {
			t.Errorf("GitLab %s, a comment: err = %v", version, err)
		}
		if got := tail(calls, 0); strings.Contains(got, "version") {
			t.Errorf("GitLab %s, a comment: ran %s", version, got)
		}
	}
	// the version cannot be read: GitLab decides
	r = newGlReview()
	r.failOn = "GET version"
	fakeGlab(t, r.answer)
	if err := h.submitReview(pr, "REQUEST_CHANGES", "body", nil); err != nil {
		t.Errorf("no version: err = %v", err)
	}

	// a file that is not in the diff
	r = newGlReview()
	calls = fakeGlab(t, r.answer)
	err = h.submitReview(pr, "COMMENT", "", append(threads[:1:1], &PrThread{Path: "zzz.go", Lines: prline.Line(prline.Head, 1), Comments: []PrComment{{Body: "x"}}}))
	if err == nil || !strings.HasPrefix(err.Error(), "zzz.go: ") {
		t.Errorf("not in the diff: err = %v", err)
	}
	if got := tail(calls, 3); got != "POST /draft_notes, DELETE /draft_notes/101" {
		t.Errorf("not in the diff: ran %s", got)
	}

	// each step that can fail, and what is undone after it
	for _, c := range []struct{ event, failOn, undone string }{
		{"COMMENT", "GET " + mr + "/diffs", ""},
		{"COMMENT", "POST " + mr + "/draft_notes/bulk_publish", "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{"APPROVE", "GET " + mr + "/approvals", "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{"APPROVE", "POST " + mr + "/approve", "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{"APPROVE", "POST " + mr + "/draft_notes/bulk_publish", "POST /unapprove, DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{"REQUEST_CHANGES", "POST " + mr + "/draft_notes/bulk_publish", "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
	} {
		r = newGlReview()
		r.failOn = c.failOn
		calls = fakeGlab(t, r.answer)
		err = h.submitReview(pr, c.event, "body", threads)
		if err == nil || err.Error() != "GitLab: no" {
			t.Errorf("%s, %s fails: err = %v", c.event, c.failOn, err)
		}
		all := tail(calls, 0)
		_, after, _ := strings.Cut(all, strings.TrimPrefix(strings.Replace(c.failOn, mr, "", 1), ""))
		after = strings.TrimPrefix(after, "?per_page=100&page=1")
		if strings.TrimPrefix(after, ", ") != c.undone {
			t.Errorf("%s, %s fails: then ran %q, want %q (all: %s)", c.event, c.failOn, after, c.undone, all)
		}
	}
	// the second draft fails: the first is deleted, and the file is named
	r = newGlReview()
	calls = fakeGlab(t, func(method, endpoint string) (string, error) {
		if method == "POST" && strings.HasSuffix(endpoint, "/draft_notes") && r.nextDraft == 1 {
			return `{"message":"400 Bad request - Note {:line_code=>[\"can't be blank\"]}"}`, errors.New("glab: failed")
		}
		return r.answer(method, endpoint)
	})
	err = h.submitReview(pr, "COMMENT", "body", threads)
	if err == nil || !strings.HasPrefix(err.Error(), "a.go: GitLab: 400 Bad request") {
		t.Errorf("a draft fails: err = %v", err)
	}
	if got := tail(calls, 3); got != "POST /draft_notes, POST /draft_notes, DELETE /draft_notes/101" {
		t.Errorf("a draft fails: ran %s", got)
	}
}

// GitLab publishes the comments of a request for changes also when it does
// not take the request (it answers the same). The review is then sent, and
// the user is told that it is not a request for changes: nothing is undone.
func TestGitLabRequestNotTaken(t *testing.T) {
	root := repoWithOrigin(t, "https://gitlab.com/g/r.git")
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glHead, URL: "https://gitlab.com/g/r/-/merge_requests/7", Host: hostGitLab}
	threads := []*PrThread{{Path: "a.go", Lines: prline.Line(prline.Head, 2), Comments: []PrComment{{Body: "one"}}}}
	for _, c := range []struct{ what, reviewers, failOn string }{
		{"lowered to reviewed", `[{"user":{"id":5},"state":"reviewed"}]`, ""},
		{"not a reviewer", `[{"user":{"id":4},"state":"requested_changes"}]`, ""},
		{"no reviewers", `[]`, ""},
		{"the reviewers cannot be read", "", "GET projects/42/merge_requests/7/reviewers"},
		{"the user cannot be read", "", "GET user"},
	} {
		calls := fakeGlab(t, newGlReviewWith(c.reviewers, c.failOn).answer)
		err := gitlabHost{root: root}.submitReview(pr, "REQUEST_CHANGES", "body", threads)
		var but *reviewSentBut
		if !errors.As(err, &but) || but.Msg.Key != "gl.notrequested" || len(but.Msg.Args) != 1 || but.Msg.Args[0] != pr.URL {
			t.Errorf("%s: err = %v", c.what, err)
		}
		for _, call := range *calls {
			if strings.Contains(call.args, "DELETE") || strings.Contains(call.args, "unapprove") {
				t.Errorf("%s: undid what was sent: %s", c.what, call.args)
			}
		}
		// to the editor it is a sent review, with these words
		fakeGlab(t, newGlReviewWith(c.reviewers, c.failOn).answer)
		m := sendReview(root, pr, "REQUEST_CHANGES", "body", threads)
		if m.err != nil || m.done.Key != "gl.notrequested" || len(m.sent) != 1 {
			t.Errorf("%s: the end of sending is %+v", c.what, m)
		}
	}
	// taken: the usual words
	fakeGlab(t, newGlReview().answer)
	if m := sendReview(root, pr, "REQUEST_CHANGES", "body", threads); m.err != nil || m.done.Key != "rv.submitted" {
		t.Errorf("a request GitLab took: the end of sending is %+v", m)
	}
	// a comment and an approval do not ask who requested changes
	for _, event := range []string{"COMMENT", "APPROVE"} {
		calls := fakeGlab(t, newGlReviewWith(`[]`, "").answer)
		if m := sendReview(root, pr, event, "body", nil); m.err != nil || m.done.Key != "rv.submitted" {
			t.Errorf("%s: the end of sending is %+v", event, m)
		}
		for _, call := range *calls {
			if strings.Contains(call.args, "reviewers") || strings.HasSuffix(call.args, " user") {
				t.Errorf("%s: ran %s", event, call.args)
			}
		}
	}
	// a failure stays a failure
	fakeGlab(t, newGlReviewWith(`[]`, "POST projects/42/merge_requests/7/draft_notes/bulk_publish").answer)
	if m := sendReview(root, pr, "REQUEST_CHANGES", "body", threads); m.err == nil {
		t.Errorf("a failed send: the end of sending is %+v", m)
	}
}

// The diff of a large file, which GitLab leaves out, is made by git.
func TestGitLabPositionOfLargeFile(t *testing.T) {
	root := repoWithOrigin(t, "https://gitlab.com/g/r.git")
	os.WriteFile(filepath.Join(root, "big.txt"), []byte("a\nb\nc\n"), 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "base")
	base := glGit(t, root, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(root, "big.txt"), []byte("N\na\nb\nc\n"), 0o644)
	glGit(t, root, "commit", "-qam", "head")
	head := glGit(t, root, "rev-parse", "HEAD")
	h := gitlabHost{root: root}
	refs := glDiffRefs{BaseSha: base, StartSha: base, HeadSha: head}
	diffs := map[string]glFileDiff{"big.txt": {OldPath: "big.txt", NewPath: "big.txt", TooLarge: true}}
	pos, err := h.position(refs, diffs, &PrThread{Path: "big.txt", Lines: prline.Line(prline.Head, 1)})
	if err != nil || pos["new_line"] != 1 || pos["old_line"] != nil {
		t.Errorf("the added line: %v, %v", pos, err)
	}
	pos, err = h.position(refs, diffs, &PrThread{Path: "big.txt", Lines: prline.Line(prline.Head, 3)})
	if err != nil || pos["new_line"] != 3 || pos["old_line"] != 2 {
		t.Errorf("an unchanged line: %v, %v", pos, err)
	}
	// without the commits there is no diff to read the line from
	refs.BaseSha = strings.Repeat("0", 40)
	if _, err := h.position(refs, diffs, &PrThread{Path: "big.txt", Lines: prline.Line(prline.Head, 3)}); err == nil {
		t.Error("a diff of a commit that is not there gave a place")
	}
}

// The viewed marks of a merge request are kept by the editor: they come back
// when the review is read again, and a file that changed since is not viewed
// any more.
func TestGitLabViewed(t *testing.T) {
	state := t.TempDir()
	prSettingsFor(t, nil, state)
	fakeGlab(t, func(method, endpoint string) (string, error) { return `[]`, nil })
	root := repoWithOrigin(t, "https://gitlab.com/g/r.git")
	os.WriteFile(filepath.Join(root, "a.go"), []byte("a\n"), 0o644)
	os.WriteFile(filepath.Join(root, "b.go"), []byte("b\n"), 0o644)
	os.WriteFile(filepath.Join(root, "-x"), []byte("x\n"), 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "one")
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glGit(t, root, "rev-parse", "HEAD"), URL: "https://gitlab.com/g/r/-/merge_requests/7", Host: hostGitLab}
	viewed := func(pr *PrInfo) string {
		t.Helper()
		d, err := loadReview(root, pr)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range []string{"-x", "a.go", "b.go", "gone.go"} {
			if d.viewed[p] {
				got = append(got, p)
			}
		}
		return strings.Join(got, " ")
	}
	if got := viewed(pr); got != "" {
		t.Fatalf("viewed at first: %s", got)
	}
	for _, p := range []string{"a.go", "b.go", "-x", "gone.go"} {
		if err := setViewed(root, pr, p, true); err != nil {
			t.Fatal(err)
		}
	}
	if got := viewed(pr); got != "-x a.go b.go gone.go" {
		t.Errorf("viewed after marking: %s", got)
	}
	if err := setViewed(root, pr, "-x", false); err != nil {
		t.Fatal(err)
	}
	if got := viewed(pr); got != "a.go b.go gone.go" {
		t.Errorf("viewed after taking one away: %s", got)
	}
	// another merge request has its own marks
	other := *pr
	other.Number, other.URL = 8, "https://gitlab.com/g/r/-/merge_requests/8"
	if got := viewed(&other); got != "" {
		t.Errorf("viewed of another merge request: %s", got)
	}
	// a new commit changes a.go: b.go stays viewed, a.go does not, and a
	// file that was never in the commit is not known to be the same
	os.WriteFile(filepath.Join(root, "a.go"), []byte("changed\n"), 0o644)
	glGit(t, root, "commit", "-qam", "two")
	next := *pr
	next.HeadRefOid = glGit(t, root, "rev-parse", "HEAD")
	if got := viewed(&next); got != "b.go" {
		t.Errorf("viewed after a new commit: %s", got)
	}
	// the marks are files of the user's own, in the state directory only
	entries, _ := os.ReadDir(filepath.Join(state, "pr-viewed"))
	if len(entries) != 1 {
		t.Errorf("files of marks: %v", entries)
	}
	if st, err := os.Stat(filepath.Join(state, "pr-viewed")); err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0o700 {
		t.Errorf("the folder of the marks: %v, %v", st, err)
	}
	if out := glGit(t, root, "status", "--porcelain"); out != "" {
		t.Errorf("the repository changed: %s", out)
	}
	// a file of marks that cannot be read is as none
	os.WriteFile(filepath.Join(state, "pr-viewed", entries[0].Name()), []byte("{"), 0o600)
	if got := viewed(pr); got != "" {
		t.Errorf("viewed from a broken file: %s", got)
	}
	// without a state directory the mark is refused, not lost in silence
	prSettingsFor(t, nil, "")
	if err := setViewed(root, pr, "a.go", true); err == nil || msg.Of(err).Key != "rv.viewed.nostate" {
		t.Errorf("a mark with nowhere to keep it: err = %v", err)
	}
}

// With a merge request shown, the words that name GitHub are not used.
func TestGitLabWords(t *testing.T) {
	if got := tt(createPRPrompt("b", "main", true)); !strings.Contains(got, "sg.prompt.createmr") {
		t.Errorf("the prompt on GitLab: %s", got)
	}
	if got := tt(createPRPrompt("b", "main", false)); !strings.Contains(got, "sg.prompt.createpr") {
		t.Errorf("the prompt on GitHub: %s", got)
	}
	a, _ := gitDiffApp(t)
	a.Gd.On, a.Gd.Base = true, BasePR
	for host, want := range map[string]string{hostGitLab: "rv.viewedon.local", "": "rv.viewedon"} {
		a.Gd.Pr = &PrInfo{ID: "42", Number: 7, Host: host}
		a.handleViewed(viewedMsg{num: 7, path: "a.txt", viewed: true})
		if got := a.Msg.Key; got != want {
			t.Errorf("viewed on host %q says %s, want %s", host, got, want)
		}
		a.handleViewed(viewedMsg{num: 7, path: "a.txt", viewed: false})
		if got := a.Msg.Key; got != "rv.viewedoff" {
			t.Errorf("not viewed on host %q says %s", host, got)
		}
	}
}
