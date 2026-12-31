package prhost

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost/glabfake"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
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
		"codeberg.org":            prdata.Forgejo,
		"gitlab.com.evil.example": hostGitHub, // a name that looks like GitLab is not enough
		"gitlab.example.org":      hostGitHub,
		"mygitlab.example.com":    hostGitHub,
		"example.com":             hostGitHub,
		"gitlab.com":              prdata.GitLab,
		"gitlab.example.com":      prdata.GitLab, // named by the user
		"git.example.com":         prdata.GitLab, // named by the user
		"gitlab-work":             prdata.GitLab, // an alias, named by the user
		"gitlab.internal":         hostGitHub,    // the user says otherwise
		"odd.example.com":         hostGitHub,    // a kind this version does not know
	} {
		if got := prHostKind(host, named); got != want {
			t.Errorf("prHostKind(%q) = %q, want %q", host, got, want)
		}
	}
	if got := prHostKind("git.example.com", nil); got != hostGitHub {
		t.Errorf("a host nobody named = %q", got)
	}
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
		if got := isGitLab(glabfake.Repo(t, url)); got != want {
			t.Errorf("origin %q: GitLab = %v, want %v", url, got, want)
		}
	}
	// only origin counts: it is the remote the pull request is fetched from
	root := glabfake.Repo(t, "https://github.com/o/r.git")
	glGit(t, root, "remote", "add", "upstream", "https://gitlab.com/g/r.git")
	if isGitLab(root) {
		t.Error("another remote on GitLab made the folder GitLab")
	}
	// the URL git would use: url.<base>.insteadOf is applied
	root = glabfake.Repo(t, "gl:group/r.git")
	if isGitLab(root) {
		t.Error("an alias nobody named is GitLab")
	}
	glGit(t, root, "config", "url.git@gitlab.com:.insteadOf", "gl:")
	if !isGitLab(root) {
		t.Error("origin rewritten to gitlab.com is not GitLab")
	}
	// a folder that is not trusted is read the same way
	untrusted(t)
	root = glabfake.Repo(t, "https://gitlab.com/group/r.git")
	extcmd.Restrict(root, extcmd.Full)
	defer extcmd.Restrict(root, extcmd.Off)
	if !isGitLab(root) {
		t.Error("a folder that is not trusted is not GitLab")
	}
}

// The settings name the kind of a host, and reading them again takes the
// names away again.
func TestUsePRSettings(t *testing.T) {
	prSettingsFor(t, nil, "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := glabfake.Repo(t, "https://git.example.com/g/r.git")
	if prHostKindOf(root) != hostGitHub {
		t.Fatal("a host nobody named is not GitHub")
	}
	config2 := settings.Config{
		PR: settings.PR{Hosts: map[string]string{"git.example.com": "gitlab"}},
		Editor: settings.Editor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      settings.Keys{Normal: nil, Insert: nil, Select: nil},
		Search:    settings.Search{Exclude: nil, Include: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	UseSettings(&config2, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if prHostKindOf(root) != prdata.GitLab {
		t.Error("the host the settings name is not GitLab")
	}
	if dir := filepath.Join(os.Getenv("XDG_STATE_HOME"), "shijimi-editor"); prSettings.stateDir != dir {
		t.Errorf("state directory = %q, want %q", prSettings.stateDir, dir)
	}
	config3 := settings.Config{
		Editor: settings.Editor{
			AutoSave:       false,
			AutoSaveDelay:  0,
			WatchFiles:     false,
			MermaidCommand: "",
			LineNumber:     "",
			FileIcons:      false,
			MouseHover:     false,
			IndentGuides:   false,
			Theme:          "",
		},
		Keys:      settings.Keys{Normal: nil, Insert: nil, Select: nil},
		Search:    settings.Search{Exclude: nil, Include: nil},
		PR:        settings.PR{Hosts: nil},
		Languages: nil,
		Servers:   nil,
		Sources:   nil,
		Warnings:  nil,
	}
	UseSettings(&config3, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if prHostKindOf(root) != hostGitHub {
		t.Error("the name stayed after the settings lost it")
	}
}

// glRepo is a repository whose remote origin is the project g/r on
// gitlab.com.
func glRepo(t *testing.T) string {
	t.Helper()
	return glabfake.Repo(t, "https://gitlab.com/g/r.git")
}

func checkCalls(t *testing.T, what string, calls *[]glabfake.Call, want ...string) {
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

const jsonIn = " --header Content-Type: application/json --input -"

// The list, the lookup and the fetch of a merge request on GitLab: the
// requests glab is run with, and what is read from the answers.
func TestGitLabMergeRequests(t *testing.T) {
	one := `{"iid":7,"project_id":42,"title":"t","web_url":"https://gitlab.com/g/r/-/merge_requests/7","sha":"` + glabfake.Head + `","source_branch":"feature","target_branch":"main","state":"opened","draft":true,"author":{"username":"u"},"diff_refs":{"base_sha":"b","start_sha":"s","head_sha":"` + glabfake.Head + `"}}`
	state := "opened"
	calls := fakeGlab(t, func(method, endpoint string) (string, error) {
		if strings.Contains(endpoint, "merge_requests?") {
			return `[` + one + `,{"iid":8,"title":"old","source_branch":"b","work_in_progress":true,"author":{"username":"v"}}]`, nil
		}
		return strings.Replace(one, `"opened"`, `"`+state+`"`, 1), nil
	})
	h := gitlabHost{root: glRepo(t)}

	prs, err := h.listPRs()
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 || !prs[1].IsDraft {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	checkCalls(t, "list", calls, "api --method GET projects/g%2Fr/merge_requests?state=opened&per_page=100")

	if _, err := h.branchPRs("feat/a b&state=all:id#x"); err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "branch", calls, "api --method GET projects/g%2Fr/merge_requests?state=opened&per_page=100&source_branch=feat%2Fa+b%26state%3Dall%3Aid%23x")

	pr, err := h.viewPR(7)
	if err != nil {
		t.Fatal(err)
	}
	want := prdata.Info{
		ID:          "42",
		Number:      7,
		Title:       "t",
		URL:         "https://gitlab.com/g/r/-/merge_requests/7",
		HeadRefOid:  glabfake.Head,
		HeadRefName: "feature",
		BaseRefName: "main",
		State:       "OPEN",
		IsDraft:     true,
		Host:        prdata.GitLab,
		Author: struct {
			Login string "json:\"login\""
		}{Login: "u"},
	}
	if *pr != want {
		t.Errorf("pr = %+v", *pr)
	}
	checkCalls(t, "view", calls, "api --method GET projects/g%2Fr/merge_requests/7")
	for gl, want := range map[string]string{"merged": "MERGED", "closed": "CLOSED", "locked": "OPEN", "opened": "OPEN"} {
		state = gl
		if pr, err := h.viewPR(7); err != nil || pr.State != want {
			t.Errorf("state %s = %+v, %v", gl, pr, err)
		}
	}
}

// The merge request of the current branch, and one git would misread.
func TestGitLabViewOfBranch(t *testing.T) {
	root := glabfake.Repo(t, "https://gitlab.com/g/r.git")
	os.WriteFile(filepath.Join(root, "a"), nil, 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "init")
	glGit(t, root, "checkout", "-qb", "feature")
	list, one := `[{"iid":9,"source_branch":"feature"}]`, `{"iid":9,"project_id":1,"sha":"`+glabfake.Head+`","target_branch":"main","state":"opened"}`
	calls := fakeGlab(t, func(method, endpoint string) (string, error) {
		if strings.Contains(endpoint, "merge_requests?") {
			return list, nil
		}
		return one, nil
	})
	pr, err := View(root, 0)
	if err != nil || pr.Number != 9 {
		t.Fatalf("pr = %+v, %v", pr, err)
	}
	checkCalls(t, "view of the branch", calls,
		"api --method GET projects/g%2Fr/merge_requests?state=opened&per_page=100&source_branch=feature",
		"api --method GET projects/g%2Fr/merge_requests/9")
	list = `[]`
	if _, err := View(root, 0); err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.GitLabNoMR) {
		t.Errorf("no merge request: err = %v", err)
	}
	for _, bad := range []string{
		`{"iid":9,"project_id":1,"sha":"` + glabfake.Head + `","target_branch":"--upload-pack=x"}`,
		`{"iid":9,"project_id":1,"sha":"HEAD","target_branch":"main"}`,
		`{"iid":9,"project_id":1,"target_branch":"main"}`,
	} {
		one = bad
		if _, err := View(root, 9); err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.GitLabBadPR) {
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
	h := gitlabHost{root: glRepo(t)}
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
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  head,
		BaseRefName: "main",
		Title:       "",
		URL:         "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	if prdata.SyncWith(root, head).Known {
		t.Fatal("the head is there before the fetch")
	}
	h.fetchPR(pr)
	if s := prdata.SyncWith(root, head); !s.Known || s.Behind != 2 || s.Ahead != 0 {
		t.Errorf("after the fetch: %+v", s)
	}
	if got := glGit(t, root, "rev-parse", "FETCH_HEAD"); got != head {
		t.Errorf("fetched %s, want the head of the merge request %s", got, head)
	}

	// glab is told the project of origin
	glGit(t, root, "remote", "set-url", "origin", "https://gitlab.com/team/app.git")
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	os.WriteFile(filepath.Join(bin, "glab"), []byte("#!/bin/sh\nprintf '%s ' \"$@\" >> "+log+"\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := h.checkoutPR(pr); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(log); string(b) != "mr checkout 7 --repo https://gitlab.com/team/app " {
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
			p = `{"head_sha":"` + glabfake.Head + `","old_path":"old.go","new_path":"a.go",` + pos + `}`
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
		`{"id":"aa08","notes":[{"body":"gone","author":{"username":"u"},"position":{"head_sha":"` + glabfake.Head + `","old_path":"gone.go","new_path":"","position_type":"text","old_line":4,"new_line":null}}]}`,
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
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
		Host:        prdata.GitLab,
		Title:       "",
		URL:         "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	d, err := gitlabHost{root: glRepo(t)}.loadReview(pr)
	if err != nil {
		t.Fatal(err)
	}
	checkCalls(t, "load", calls,
		"api --method GET projects/42/merge_requests/7/discussions?per_page=100&page=1",
		"api --method GET projects/42/merge_requests/7/discussions?per_page=100&page=2")
	var got []string
	for _, th := range d.Threads {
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
	if c := d.Threads[0].Comments[0].Created; c.UTC().Format("2006-01-02 15:04:05") != "2026-01-02 03:04:05" {
		t.Errorf("created = %v", c)
	}
	if len(d.Viewed) != 0 {
		t.Errorf("viewed = %v", d.Viewed)
	}
}

// A reply and resolving send these requests; a pull request or a thread
// whose id is not what GitLab gives is not put into a request.
func TestGitLabReplyAndResolve(t *testing.T) {
	calls := fakeGlab(t, func(method, endpoint string) (string, error) { return `{}`, nil })
	h := gitlabHost{root: glRepo(t)}
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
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
	pr := &info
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
	for _, bad := range []*prdata.Info{{
		ID:          "PR_abc",
		Number:      7,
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
	}, {
		ID:          ":id",
		Number:      7,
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
	}, {
		ID:          "",
		Number:      7,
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
	}, {
		ID:          "42/../1",
		Number:      7,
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
	}, {
		ID:          "42",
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
	}, {
		ID:          "-1",
		Number:      7,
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
	}} {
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
		1: {
			new:     1,
			old:     1,
			added:   false,
			removed: false,
		},
		2: {
			new:     2,
			old:     3,
			added:   true,
			removed: false,
		}, // the old side stands after b there
		3: {
			new:     3,
			old:     3,
			added:   true,
			removed: false,
		},
		4: {
			new:     4,
			old:     3,
			added:   false,
			removed: false,
		},
		5: {
			new:     5,
			old:     4,
			added:   false,
			removed: false,
		},
		6: {
			new:     6,
			old:     5,
			added:   false,
			removed: false,
		}, // between the hunks
		7: {
			new:     7,
			old:     6,
			added:   false,
			removed: false,
		},
		8: {
			new:     8,
			old:     7,
			added:   false,
			removed: false,
		},
		10: {
			new:     10,
			old:     9,
			added:   false,
			removed: false,
		},
		11: {
			new:     11,
			old:     11,
			added:   false,
			removed: false,
		},
		12: {
			new:     12,
			old:     12,
			added:   false,
			removed: false,
		},
		13: {
			new:     13,
			old:     13,
			added:   true,
			removed: false,
		},
		20: {
			new:     20,
			old:     19,
			added:   false,
			removed: false,
		}, // past the diff
	} {
		if got := glLineOf(text, prline.Head, line); got != want {
			t.Errorf("line %d = %+v, want %+v", line, got, want)
		}
	}
	// a new file: GitLab counts its old side from 0
	if got := glLineOf("@@ -0,0 +1,2 @@\n+x\n+y\n", prline.Head, 2); got != (glLine{
		new:     2,
		old:     0,
		added:   true,
		removed: false,
	}) {
		t.Errorf("new file: %+v", got)
	}
	// no diff (a file only renamed): every line is unchanged
	if got := glLineOf("", prline.Head, 4); got != (glLine{
		new:     4,
		old:     4,
		added:   false,
		removed: false,
	}) {
		t.Errorf("no diff: %+v", got)
	}
	// the output of git: the headers of the file are not lines
	git := "diff --git a/a.go b/a.go\nindex 1..2 100644\n--- a/a.go\n+++ b/a.go\n@@ -3,3 +3,4 @@ func x() {\n c\n+N\n d\n e\n"
	if got := glLineOf(git, prline.Head, 4); got != (glLine{
		new:     4,
		old:     4,
		added:   true,
		removed: false,
	}) {
		t.Errorf("git diff, added: %+v", got)
	}
	if got := glLineOf(git, prline.Head, 5); got != (glLine{
		new:     5,
		old:     4,
		added:   false,
		removed: false,
	}) {
		t.Errorf("git diff, unchanged: %+v", got)
	}
	if got := glLineOf(git, prline.Head, 2); got != (glLine{
		new:     2,
		old:     2,
		added:   false,
		removed: false,
	}) {
		t.Errorf("git diff, before the hunk: %+v", got)
	}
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
	r := glabfake.New()
	calls := fakeGlab(t, r.Answer)
	h := gitlabHost{root: glRepo(t)}
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
		URL:         "https://gitlab.com/g/r/-/merge_requests/7",
		Host:        prdata.GitLab,
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	threads := []*prdata.Thread{
		{
			Path:     "a.go",
			Lines:    prline.Lines(prline.Head, 2, 3),
			Comments: []prdata.Comment{{Body: "range", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Head, 2),
			Comments: []prdata.Comment{{Body: "added", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Head, 9),
			Comments: []prdata.Comment{{Body: "unchanged", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "b.go",
			Lines:    prline.Line(prline.Head, 5),
			Comments: []prdata.Comment{{Body: "renamed", Author: "", Created: time.Time{}}},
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
	// the SHA-1 of "a.go" (printf a.go | sha1sum) starts the line codes
	const sha = "1bf4fdcca6c69b16320601b75601e06a8a68d102"
	shas := `"base_sha":"BASE","head_sha":"` + glabfake.Head + `",`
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
		post("/approve", `{"sha":"`+glabfake.Head+`"}`),
	)...)

	// one who has approved is not made to approve again
	r.Approved = true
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
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
		URL:         "https://gitlab.com/g/r/-/merge_requests/7",
		Host:        prdata.GitLab,
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	threads := []*prdata.Thread{
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Head, 2),
			Comments: []prdata.Comment{{Body: "one", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "a.go",
			Lines:    prline.Line(prline.Head, 3),
			Comments: []prdata.Comment{{Body: "two", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
	}
	h := gitlabHost{root: glRepo(t)}
	// tail returns the runs after the first n, as "METHOD endpoint"
	tail := func(calls *[]glabfake.Call, n int) string {
		var out []string
		for _, c := range (*calls)[min(n, len(*calls)):] {
			f := strings.Fields(c.Args)
			out = append(out, f[2]+" "+strings.TrimPrefix(f[3], mr))
		}
		*calls = nil
		return strings.Join(out, ", ")
	}

	// a draft left on GitLab would go out with the review: nothing is sent
	r := glabfake.New()
	r.Drafts = `[{"id":1}]`
	calls := fakeGlab(t, r.Answer)
	err := h.submitReview(pr, "COMMENT", "body", threads)
	if err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.GitLabPendingDraft) {
		t.Errorf("a draft left over: err = %v", err)
	}
	if got := tail(calls, 0); got != "GET /draft_notes?per_page=1" {
		t.Errorf("a draft left over: ran %s", got)
	}

	// the merge request moved on since it was read: the lines may not agree
	for _, moved := range []string{
		`{"sha":"2222222222222222222222222222222222222222","diff_refs":{"base_sha":"B","start_sha":"S","head_sha":"2222222222222222222222222222222222222222"}}`,
		`{"sha":"` + glabfake.Head + `","diff_refs":null}`,
		`{"sha":"` + glabfake.Head + `","diff_refs":{"base_sha":"B","start_sha":"S","head_sha":"2222222222222222222222222222222222222222"}}`,
	} {
		r = glabfake.New()
		r.MR = moved
		calls = fakeGlab(t, r.Answer)
		err = h.submitReview(pr, "APPROVE", "body", threads)
		if err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.GitLabMoved) {
			t.Errorf("moved on: err = %v", err)
		}
		if got := tail(calls, 0); got != "GET /draft_notes?per_page=1, GET " {
			t.Errorf("moved on: ran %s", got)
		}
	}

	// an old GitLab would drop the request for changes without a word
	for version, refused := range map[string]bool{"19.0.5-ee": true, "17.11.2": true, "18.9.0-pre": true, "19.1.6-ee": true, "19.2.0": false, "19.10.1-ee": false, "20.0.0": false, "unknown": false} {
		r = glabfake.New()
		r.Version = version
		calls = fakeGlab(t, r.Answer)
		err = h.submitReview(pr, "REQUEST_CHANGES", "body", nil)
		if got := err != nil && dicttest.In(msg.Of(err).String(), dict.Dict.GitLabNoRequest); got != refused {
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
	r = glabfake.New()
	r.FailOn = "GET version"
	fakeGlab(t, r.Answer)
	if err := h.submitReview(pr, "REQUEST_CHANGES", "body", nil); err != nil {
		t.Errorf("no version: err = %v", err)
	}

	// a file that is not in the diff
	r = glabfake.New()
	calls = fakeGlab(t, r.Answer)
	thread := prdata.Thread{
		Path:     "zzz.go",
		Lines:    prline.Line(prline.Head, 1),
		Comments: []prdata.Comment{{Body: "x", Author: "", Created: time.Time{}}},
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	err = h.submitReview(pr, "COMMENT", "", append(threads[:1:1], &thread))
	if err == nil || !strings.HasPrefix(err.Error(), "zzz.go: ") {
		t.Errorf("not in the diff: err = %v", err)
	}
	if got := tail(calls, 3); got != "POST /draft_notes, DELETE /draft_notes/101" {
		t.Errorf("not in the diff: ran %s", got)
	}

	// each step that can fail, and what is undone after it
	for _, c := range []struct{ event, failOn, undone string }{
		{event: "COMMENT", failOn: "GET " + mr + "/diffs", undone: ""},
		{event: "COMMENT", failOn: "POST " + mr + "/draft_notes/bulk_publish", undone: "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{event: "APPROVE", failOn: "GET " + mr + "/approvals", undone: "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{event: "APPROVE", failOn: "POST " + mr + "/approve", undone: "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{event: "APPROVE", failOn: "POST " + mr + "/draft_notes/bulk_publish", undone: "POST /unapprove, DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
		{event: "REQUEST_CHANGES", failOn: "POST " + mr + "/draft_notes/bulk_publish", undone: "DELETE /draft_notes/101, DELETE /draft_notes/102, DELETE /draft_notes/103"},
	} {
		r = glabfake.New()
		r.FailOn = c.failOn
		calls = fakeGlab(t, r.Answer)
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
	r = glabfake.New()
	drafts := 0
	calls = fakeGlab(t, func(method, endpoint string) (string, error) {
		if method == "POST" && strings.HasSuffix(endpoint, "/draft_notes") {
			drafts++
		}
		if method == "POST" && strings.HasSuffix(endpoint, "/draft_notes") && drafts == 2 {
			return `{"message":"400 Bad request - Note {:line_code=>[\"can't be blank\"]}"}`, errors.New("glab: failed")
		}
		return r.Answer(method, endpoint)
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
	root := glabfake.Repo(t, "https://gitlab.com/g/r.git")
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
		URL:         "https://gitlab.com/g/r/-/merge_requests/7",
		Host:        prdata.GitLab,
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	threads := []*prdata.Thread{{
		Path:     "a.go",
		Lines:    prline.Line(prline.Head, 2),
		Comments: []prdata.Comment{{Body: "one", Author: "", Created: time.Time{}}},
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}}
	for _, c := range []struct{ what, reviewers, failOn string }{
		{what: "lowered to reviewed", reviewers: `[{"user":{"id":5},"state":"reviewed"}]`, failOn: ""},
		{what: "not a reviewer", reviewers: `[{"user":{"id":4},"state":"requested_changes"}]`, failOn: ""},
		{what: "no reviewers", reviewers: `[]`, failOn: ""},
		{what: "the reviewers cannot be read", reviewers: "", failOn: "GET projects/42/merge_requests/7/reviewers"},
		{what: "the user cannot be read", reviewers: "", failOn: "GET user"},
	} {
		calls := fakeGlab(t, glabfake.NewWith(c.reviewers, c.failOn).Answer)
		err := gitlabHost{root: root}.submitReview(pr, "REQUEST_CHANGES", "body", threads)
		var but *SentBut
		if !errors.As(err, &but) || !dicttest.Is(but.Msg, dict.Dict.GitLabNotRequested) || !strings.Contains(but.Error(), pr.URL) {
			t.Errorf("%s: err = %v", c.what, err)
		}
		for _, call := range *calls {
			if strings.Contains(call.Args, "DELETE") || strings.Contains(call.Args, "unapprove") {
				t.Errorf("%s: undid what was sent: %s", c.what, call.Args)
			}
		}
	}
}

// The diff of a large file, which GitLab leaves out, is made by git.
func TestGitLabPositionOfLargeFile(t *testing.T) {
	root := glabfake.Repo(t, "https://gitlab.com/g/r.git")
	os.WriteFile(filepath.Join(root, "big.txt"), []byte("a\nb\nc\n"), 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "base")
	base := glGit(t, root, "rev-parse", "HEAD")
	os.WriteFile(filepath.Join(root, "big.txt"), []byte("N\na\nb\nc\n"), 0o644)
	glGit(t, root, "commit", "-qam", "head")
	head := glGit(t, root, "rev-parse", "HEAD")
	h := gitlabHost{root: root}
	refs := glDiffRefs{BaseSha: base, StartSha: base, HeadSha: head}
	diffs := map[string]glFileDiff{"big.txt": {
		OldPath:   "big.txt",
		NewPath:   "big.txt",
		TooLarge:  true,
		Diff:      "",
		Collapsed: false,
	}}
	thread := prdata.Thread{
		Path:     "big.txt",
		Lines:    prline.Line(prline.Head, 1),
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	pos, err := h.position(refs, diffs, &thread)
	if err != nil || pos["new_line"] != 1 || pos["old_line"] != nil {
		t.Errorf("the added line: %v, %v", pos, err)
	}
	thread2 := prdata.Thread{
		Path:     "big.txt",
		Lines:    prline.Line(prline.Head, 3),
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	pos, err = h.position(refs, diffs, &thread2)
	if err != nil || pos["new_line"] != 3 || pos["old_line"] != 2 {
		t.Errorf("an unchanged line: %v, %v", pos, err)
	}
	// without the commits there is no diff to read the line from
	refs = glDiffRefs{BaseSha: strings.Repeat("0", 40), StartSha: base, HeadSha: head}
	thread3 := prdata.Thread{
		Path:     "big.txt",
		Lines:    prline.Line(prline.Head, 3),
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	if _, err := h.position(refs, diffs, &thread3); err == nil {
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
	root := glabfake.Repo(t, "https://gitlab.com/g/r.git")
	os.WriteFile(filepath.Join(root, "a.go"), []byte("a\n"), 0o644)
	os.WriteFile(filepath.Join(root, "b.go"), []byte("b\n"), 0o644)
	os.WriteFile(filepath.Join(root, "-x"), []byte("x\n"), 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "one")
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glGit(t, root, "rev-parse", "HEAD"),
		URL:         "https://gitlab.com/g/r/-/merge_requests/7",
		Host:        prdata.GitLab,
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	viewed := func(pr *prdata.Info) string {
		t.Helper()
		d, err := LoadReview(root, pr)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range []string{"-x", "a.go", "b.go", "gone.go"} {
			if d.Viewed[p] {
				got = append(got, p)
			}
		}
		return strings.Join(got, " ")
	}
	if got := viewed(pr); got != "" {
		t.Fatalf("viewed at first: %s", got)
	}
	for _, p := range []string{"a.go", "b.go", "-x", "gone.go"} {
		if err := SetViewed(root, pr, p, true); err != nil {
			t.Fatal(err)
		}
	}
	if got := viewed(pr); got != "-x a.go b.go gone.go" {
		t.Errorf("viewed after marking: %s", got)
	}
	if err := SetViewed(root, pr, "-x", false); err != nil {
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
	if err := SetViewed(root, pr, "a.go", true); err == nil || !dicttest.Is(msg.Of(err), dict.Dict.ReviewViewedNoState) {
		t.Errorf("a mark with nowhere to keep it: err = %v", err)
	}
}

// fakeGlab replaces glab for the test with glabfake.Runner. It returns the
// runs so far.
func fakeGlab(t *testing.T, answer func(method, endpoint string) (string, error)) *[]glabfake.Call {
	t.Helper()
	var calls []glabfake.Call
	t.Cleanup(StubGlab(glabfake.Runner(t, answer, &calls)))
	return &calls
}
