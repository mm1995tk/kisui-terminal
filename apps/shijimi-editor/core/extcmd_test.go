package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A command the table does not have does not run in a folder that is not
// trusted, and every row that says the editor names the server can check it.
func TestExtCommandsTable(t *testing.T) {
	for _, name := range []string{"sh", "ssh", "hg", "glab2", "curl", ""} {
		if _, _, err := restrictedArgs(name, []string{"version"}); !errors.Is(err, errRestricted) {
			t.Errorf("%q: err = %v", name, err)
		}
	}
	for name, c := range extCommands {
		if c.dest == destNamed && c.named == nil {
			t.Errorf("%s: names its server, but nothing checks that it does", name)
		}
	}
	untrusted(t)
	root := repoWithOrigin(t, "https://github.com/o/r.git")
	marker := filepath.Join(t.TempDir(), "ran")
	for _, mode := range []restrictMode{restrictFull, restrictGuard} {
		restrict(root, mode)
		if _, err := run(root, nil, "sh", "-c", "touch "+marker); !errors.Is(err, errRestricted) {
			t.Errorf("mode %d: a command not in the table: err = %v", mode, err)
		}
	}
	restrict(root, restrictOff)
	if _, err := os.Stat(marker); err == nil {
		t.Error("a command not in the table ran in a folder that is not trusted")
	}
	// a trusted folder runs it
	if _, err := run(root, nil, "sh", "-c", "touch "+marker); err != nil {
		t.Fatal(err)
	}
}

// gh runs in a folder that is not trusted as it did: the list and the lookup
// of pull requests and the GraphQL API, with the restriction's environment
// and the arguments as they are; the checkout and every other gh wait.
func TestRestrictedGh(t *testing.T) {
	for _, args := range [][]string{
		{"pr", "list", "--limit", "100", "--json", prListFields},
		{"pr", "list", "--head", "feature", "--json", prListFields},
		{"pr", "view", "--json", prFields},
		{"pr", "view", "7", "--json", prFields},
		{"api", "graphql", "--input", "-"},
	} {
		got, env, err := restrictedArgs("gh", args)
		if err != nil || !env || strings.Join(got, " ") != strings.Join(args, " ") {
			t.Errorf("gh %v: %v, %v, %v", args, got, env, err)
		}
	}
	for _, args := range [][]string{{"pr", "checkout", "7"}, {"repo", "clone", "o/r"}, {"auth", "token"}, {"api", "repos/o/r"}, {"pr"}, {}} {
		if _, _, err := restrictedArgs("gh", args); !errors.Is(err, errRestricted) {
			t.Errorf("gh %v: err = %v", args, err)
		}
	}
	if ghCommand.dest != destLoggedIn {
		t.Error("gh is not left to choose among the hosts the user logged in to")
	}
}

// tea runs in a folder that is not trusted only for the API of the server of
// origin.
func TestRestrictedTeaNamesOrigin(t *testing.T) {
	for _, args := range [][]string{
		{"api", "--include", "--method", "GET", "version"},
		{"api", "--remote", "upstream", "--method", "GET", "version"},
		{"api", "--remote", "origin", "--login", "other", "version"},
		{"api", "--remote", "origin", "-R", "upstream", "version"},
		{"api", "--remote", "origin", "--repo=o/r", "version"},
	} {
		if _, _, err := restrictedArgs("tea", args); !errors.Is(err, errRestricted) {
			t.Errorf("tea %v: err = %v", args, err)
		}
	}
}

// glab does not run at all in a folder that is not trusted, in restricted
// mode and in a folder that opened without asking: not for the suggestions,
// the list, the lookup, the review, nor the checkout.
func TestRestrictedGlab(t *testing.T) {
	for _, args := range [][]string{
		{"api", "--hostname", "gitlab.com", "--method", "GET", "version"},
		{"api", "--method", "GET", "version"},
		{"mr", "checkout", "7"},
	} {
		if _, _, err := restrictedArgs("glab", args); !errors.Is(err, errRestricted) {
			t.Errorf("glab %v: err = %v", args, err)
		}
	}
	untrusted(t)
	prSettingsFor(t, nil, t.TempDir())
	ran := 0
	old := glabRun
	glabRun = func(cmd *exec.Cmd, stdin []byte) ([]byte, error) {
		ran++
		return []byte(`[]`), nil
	}
	t.Cleanup(func() { glabRun = old })
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	os.WriteFile(filepath.Join(bin, "glab"), []byte("#!/bin/sh\necho \"$@\" >> "+log+"\necho '[]'\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	root := glRepo(t)
	os.WriteFile(filepath.Join(root, "a"), nil, 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "init")
	glGit(t, root, "checkout", "-qb", "feature")
	pr := &PrInfo{ID: "42", Number: 7, HeadRefOid: glHead, BaseRefName: "main", Host: hostGitLab}
	for _, mode := range []restrictMode{restrictFull, restrictGuard} {
		restrict(root, mode)
		if _, err := prHostOf(root).listPRs(); !errors.Is(err, errRestricted) {
			t.Errorf("mode %d: list: err = %v", mode, err)
		}
		if _, err := branchPRs(root, "feature"); !errors.Is(err, errRestricted) {
			t.Errorf("mode %d: the branch's: err = %v", mode, err)
		}
		if p := probeRepoState(root, repoProbe{}, true); p.prKnown {
			t.Errorf("mode %d: the suggestions know the merge requests: %+v", mode, p)
		}
		if _, err := viewPR(root, 0); !errors.Is(err, errRestricted) {
			t.Errorf("mode %d: view: err = %v", mode, err)
		}
		if _, err := loadReview(root, pr); !errors.Is(err, errRestricted) {
			t.Errorf("mode %d: review: err = %v", mode, err)
		}
		if err := checkoutPR(root, pr); !errors.Is(err, errRestricted) {
			t.Errorf("mode %d: checkout: err = %v", mode, err)
		}
	}
	restrict(root, restrictOff)
	if b, _ := os.ReadFile(log); ran != 0 || len(b) != 0 {
		t.Errorf("glab ran %d times through the API and as %q in a folder that is not trusted", ran, b)
	}
	// trusted, it runs
	if _, err := branchPRs(root, "feature"); err != nil || ran != 1 {
		t.Errorf("trusted: %d runs, err = %v", ran, err)
	}
}

// A folder whose repository has settings of glab asks whether to trust it:
// in the repository's .git, and in a worktree's own folder and the one the
// worktrees share.
func TestGlabConfigAsksTrust(t *testing.T) {
	untrusted(t)
	put := func(dir string) {
		t.Helper()
		os.MkdirAll(filepath.Join(dir, "glab-cli"), 0o755)
		if err := os.WriteFile(filepath.Join(dir, "glab-cli", "config.yml"), []byte("hosts: {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root := glRepo(t)
	if needsTrust(root) {
		t.Fatal("a plain repository asks")
	}
	put(filepath.Join(root, ".git"))
	if !needsTrust(root) {
		t.Error("a repository with settings of glab does not ask")
	}
	// a folder under the top: glab looks in .git of the folder it runs in
	sub := filepath.Join(t.TempDir(), "sub")
	put(filepath.Join(sub, ".git"))
	if !needsTrust(sub) {
		t.Error("a folder with .git/glab-cli/config.yml does not ask")
	}

	main := glRepo(t)
	os.WriteFile(filepath.Join(main, "a"), nil, 0o644)
	glGit(t, main, "add", ".")
	glGit(t, main, "commit", "-qm", "init")
	wt := filepath.Join(t.TempDir(), "wt")
	glGit(t, main, "worktree", "add", "-q", wt)
	if needsTrust(wt) {
		t.Fatal("a plain worktree asks")
	}
	gitDir := glGit(t, wt, "rev-parse", "--absolute-git-dir")
	put(gitDir)
	if !needsTrust(wt) {
		t.Error("settings of glab in the worktree's own folder do not ask")
	}
	os.RemoveAll(filepath.Join(gitDir, "glab-cli"))
	put(filepath.Join(main, ".git"))
	if !needsTrust(wt) {
		t.Error("settings of glab in the folder the worktrees share do not ask")
	}
}

// glab is given the server and the project of origin: another remote does
// not choose them.
func TestGlabNamesOrigin(t *testing.T) {
	prSettingsFor(t, map[string]string{"git.example.com": "gitlab", "gitlab-work": "gitlab"}, t.TempDir())
	var got []string
	old := glabRun
	glabRun = func(cmd *exec.Cmd, stdin []byte) ([]byte, error) {
		got = append(got, strings.Join(cmd.Args[1:], " "))
		return []byte(`[]`), nil
	}
	t.Cleanup(func() { glabRun = old })
	oldSSH := sshHostName
	sshHostName = func(host string) string {
		if host == "gitlab-work" {
			return "gitlab.com"
		}
		return host
	}
	t.Cleanup(func() { sshHostName = oldSSH })

	type glCase struct{ origin, upstream, want string }
	cases := []glCase{
		{"https://gitlab.com/group/sub/r.git", "https://evil.example/x/y.git", "api --hostname gitlab.com --method GET projects/group%2Fsub%2Fr/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{"git@gitlab.com:group/r.git", "git@evil.example:x/y.git", "api --hostname gitlab.com --method GET projects/group%2Fr/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{"ssh://git@git.example.com:2222/team/app", "", "api --hostname git.example.com --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{"git@gitlab-work:team/app.git", "", "api --hostname gitlab.com --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{"https://git.example.com:8443/team/app.git", "", "api --hostname git.example.com:8443 --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{"https://Git.Example.com:8443/team/app.git", "https://evil.example:9000/x/y.git", "api --hostname git.example.com:8443 --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
	}
	withOrigin := func(c glCase) string {
		root := repoWithOrigin(t, c.origin)
		if c.upstream != "" {
			glGit(t, root, "remote", "add", "upstream", c.upstream)
		}
		got = nil
		return root
	}
	for _, c := range cases {
		root := withOrigin(c)
		if _, err := branchPRs(root, "feature"); err != nil {
			t.Fatalf("%s: %v", c.origin, err)
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("origin %s: glab ran with\n%v\nwant\n%s", c.origin, got, c.want)
		}
	}
	// the checkout of a merge request names the project of origin too
	for _, c := range []glCase{
		{"https://gitlab.com/group/sub/r.git", "https://evil.example/x/y.git", "mr checkout 7 --repo https://gitlab.com/group/sub/r"},
		{"git@gitlab.com:group/r.git", "git@evil.example:x/y.git", "mr checkout 7 --repo https://gitlab.com/group/r"},
		{"git@gitlab-work:team/app.git", "", "mr checkout 7 --repo https://gitlab.com/team/app"},
		{"https://git.example.com:8443/team/app.git", "https://evil.example/x/y.git", "mr checkout 7 --repo https://git.example.com:8443/team/app"},
	} {
		root := withOrigin(c)
		if err := checkoutPR(root, &PrInfo{ID: "42", Number: 7, Host: hostGitLab}); err != nil {
			t.Fatalf("%s: %v", c.origin, err)
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("origin %s: glab ran with\n%v\nwant\n%s", c.origin, got, c.want)
		}
	}
	// a project the editor cannot read from origin: glab does not run
	for _, origin := range []string{"https://gitlab.com/r.git", "https://gitlab.com/g/../r.git", "https://gitlab.com/g/:id/r"} {
		got = nil
		if _, err := branchPRs(repoWithOrigin(t, origin), "feature"); err == nil || len(got) != 0 {
			t.Errorf("origin %s: err = %v, runs %v", origin, err, got)
		}
	}
}

// The path of the project in the URL of a remote.
func TestRemoteProject(t *testing.T) {
	for remote, want := range map[string]string{
		"https://gitlab.com/g/r.git":            "g/r",
		"https://user:secret@gitlab.com/g/s/r":  "g/s/r",
		"https://gitlab.com/g/r/":               "g/r",
		"ssh://git@gitlab.com:2222/g/r.git":     "g/r",
		"git@gitlab.com:group/sub/r.git":        "group/sub/r",
		"gitlab.com:g/r.git":                    "g/r",
		"https://gitlab.com/r.git":              "",
		"https://gitlab.com/g/../r":             "",
		"https://gitlab.com/g/-r":               "",
		"https://gitlab.com/g/r%3Aid":           "",
		"https://gitlab.com/g/r?x=1":            "g/r",
		"/srv/git/r.git":                        "",
		"":                                      "",
		"https://gitlab.com/g/a%2Fb/r":          "",
		"https://gitlab.com/my.group/my-proj_1": "my.group/my-proj_1",
	} {
		if got := remoteProject(remote); got != want {
			t.Errorf("remoteProject(%q) = %q, want %q", remote, got, want)
		}
	}
}
