package prhost_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost/glabfake"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
)

// glab does not run at all in a folder that is not trusted, in restricted
// mode and in a folder that opened without asking: not for the suggestions,
// the list, the lookup, the review, nor the checkout.
func TestRestrictedGlab(t *testing.T) {
	untrusted(t)
	prSettingsFor(t, nil, t.TempDir())
	ran := 0
	t.Cleanup(prhost.StubGlab(func(*exec.Cmd, []byte) ([]byte, error) {
		ran++
		return []byte(`[]`), nil
	}))
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	os.WriteFile(filepath.Join(bin, "glab"), []byte("#!/bin/sh\necho \"$@\" >> "+log+"\necho '[]'\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	root := glRepo(t)
	os.WriteFile(filepath.Join(root, "a"), nil, 0o644)
	glGit(t, root, "add", ".")
	glGit(t, root, "commit", "-qm", "init")
	glGit(t, root, "checkout", "-qb", "feature")
	info := prdata.Info{
		ID:          "42",
		Number:      7,
		HeadRefOid:  glabfake.Head,
		BaseRefName: "main",
		Host:        prdata.GitLab,
		Title:       "",
		URL:         "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	for _, mode := range []extcmd.Mode{extcmd.Full, extcmd.Guard} {
		extcmd.Restrict(root, mode)
		if _, err := prhost.List(root); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("mode %d: list: err = %v", mode, err)
		}
		if _, err := prhost.OfBranch(root, "feature"); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("mode %d: the branch's: err = %v", mode, err)
		}
		if _, err := prhost.View(root, 0); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("mode %d: view: err = %v", mode, err)
		}
		if _, err := prhost.LoadReview(root, pr); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("mode %d: review: err = %v", mode, err)
		}
		if err := prhost.Checkout(root, pr); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("mode %d: checkout: err = %v", mode, err)
		}
	}
	extcmd.Restrict(root, extcmd.Off)

	// A GitLab of one's own as origin: the project is read from the folder
	// the server is installed under, which glab's settings give. That read
	// is a run of glab too, so it must not happen either (it would run the
	// fake glab on PATH).
	prSettingsFor(t, map[string]string{"git.example.com": "gitlab"}, t.TempDir())
	own := glabfake.Repo(t, "https://git.example.com/gitlab/g/r.git")
	os.WriteFile(filepath.Join(own, "a"), nil, 0o644)
	glGit(t, own, "add", ".")
	glGit(t, own, "commit", "-qm", "init")
	glGit(t, own, "checkout", "-qb", "feature")
	for _, mode := range []extcmd.Mode{extcmd.Full, extcmd.Guard} {
		extcmd.Restrict(own, mode)
		if _, err := prhost.List(own); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("own GitLab, mode %d: list: err = %v", mode, err)
		}
		if _, err := prhost.OfBranch(own, "feature"); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("own GitLab, mode %d: the branch's: err = %v", mode, err)
		}
		if _, err := prhost.LoadReview(own, pr); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("own GitLab, mode %d: review: err = %v", mode, err)
		}
		if err := prhost.Checkout(own, pr); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("own GitLab, mode %d: checkout: err = %v", mode, err)
		}
	}
	extcmd.Restrict(own, extcmd.Off)
	if b, _ := os.ReadFile(log); ran != 0 || len(b) != 0 {
		t.Errorf("glab ran %d times through the API and as %q in a folder that is not trusted", ran, b)
	}
	// trusted, it runs
	if _, err := prhost.OfBranch(root, "feature"); err != nil || ran != 1 {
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
	if extcmd.NeedTrust(root) {
		t.Fatal("a plain repository asks")
	}
	put(filepath.Join(root, ".git"))
	if !extcmd.NeedTrust(root) {
		t.Error("a repository with settings of glab does not ask")
	}
	// a folder under the top: glab looks in .git of the folder it runs in
	sub := filepath.Join(t.TempDir(), "sub")
	put(filepath.Join(sub, ".git"))
	if !extcmd.NeedTrust(sub) {
		t.Error("a folder with .git/glab-cli/config.yml does not ask")
	}

	main := glRepo(t)
	os.WriteFile(filepath.Join(main, "a"), nil, 0o644)
	glGit(t, main, "add", ".")
	glGit(t, main, "commit", "-qm", "init")
	wt := filepath.Join(t.TempDir(), "wt")
	glGit(t, main, "worktree", "add", "-q", wt)
	if extcmd.NeedTrust(wt) {
		t.Fatal("a plain worktree asks")
	}
	gitDir := glGit(t, wt, "rev-parse", "--absolute-git-dir")
	put(gitDir)
	if !extcmd.NeedTrust(wt) {
		t.Error("settings of glab in the worktree's own folder do not ask")
	}
	os.RemoveAll(filepath.Join(gitDir, "glab-cli"))
	put(filepath.Join(main, ".git"))
	if !extcmd.NeedTrust(wt) {
		t.Error("settings of glab in the folder the worktrees share do not ask")
	}
}

// glab is given the server and the project of origin: another remote does
// not choose them.
func TestGlabNamesOrigin(t *testing.T) {
	prSettingsFor(t, map[string]string{"git.example.com": "gitlab", "gitlab-work": "gitlab"}, t.TempDir())
	var got []string
	t.Cleanup(prhost.StubGlab(func(cmd *exec.Cmd, _ []byte) ([]byte, error) {
		got = append(got, strings.Join(cmd.Args[1:], " "))
		return []byte(`[]`), nil
	}))
	sshTo(t, map[string]string{"gitlab-work": "gitlab.com"})
	fakeSubfolders(t, nil)

	type glCase struct{ origin, upstream, want string }
	cases := []glCase{
		{origin: "https://gitlab.com/group/sub/r.git", upstream: "https://evil.example/x/y.git", want: "api --hostname gitlab.com --method GET projects/group%2Fsub%2Fr/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{origin: "git@gitlab.com:group/r.git", upstream: "git@evil.example:x/y.git", want: "api --hostname gitlab.com --method GET projects/group%2Fr/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{origin: "ssh://git@git.example.com:2222/team/app", upstream: "", want: "api --hostname git.example.com --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{origin: "git@gitlab-work:team/app.git", upstream: "", want: "api --hostname gitlab.com --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{origin: "https://git.example.com:8443/team/app.git", upstream: "", want: "api --hostname git.example.com:8443 --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
		{origin: "https://Git.Example.com:8443/team/app.git", upstream: "https://evil.example:9000/x/y.git", want: "api --hostname git.example.com:8443 --method GET projects/team%2Fapp/merge_requests?state=opened&per_page=100&source_branch=feature"},
	}
	withOrigin := func(c glCase) string {
		root := glabfake.Repo(t, c.origin)
		if c.upstream != "" {
			glGit(t, root, "remote", "add", "upstream", c.upstream)
		}
		got = nil
		return root
	}
	for _, c := range cases {
		root := withOrigin(c)
		if _, err := prhost.OfBranch(root, "feature"); err != nil {
			t.Fatalf("%s: %v", c.origin, err)
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("origin %s: glab ran with\n%v\nwant\n%s", c.origin, got, c.want)
		}
	}
	// the checkout of a merge request names the project of origin too
	for _, c := range []glCase{
		{origin: "https://gitlab.com/group/sub/r.git", upstream: "https://evil.example/x/y.git", want: "mr checkout 7 --repo https://gitlab.com/group/sub/r"},
		{origin: "git@gitlab.com:group/r.git", upstream: "git@evil.example:x/y.git", want: "mr checkout 7 --repo https://gitlab.com/group/r"},
		{origin: "git@gitlab-work:team/app.git", upstream: "", want: "mr checkout 7 --repo https://gitlab.com/team/app"},
		{origin: "https://git.example.com:8443/team/app.git", upstream: "https://evil.example/x/y.git", want: "mr checkout 7 --repo https://git.example.com:8443/team/app"},
	} {
		root := withOrigin(c)
		info := prdata.Info{
			ID:          "42",
			Number:      7,
			Host:        prdata.GitLab,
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
		}
		if err := prhost.Checkout(root, &info); err != nil {
			t.Fatalf("%s: %v", c.origin, err)
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("origin %s: glab ran with\n%v\nwant\n%s", c.origin, got, c.want)
		}
	}
	// a project the editor cannot read from origin: glab does not run
	for _, origin := range []string{"https://gitlab.com/r.git", "https://gitlab.com/g/../r.git", "https://gitlab.com/g/:id/r"} {
		got = nil
		if _, err := prhost.OfBranch(glabfake.Repo(t, origin), "feature"); err == nil || len(got) != 0 {
			t.Errorf("origin %s: err = %v, runs %v", origin, err, got)
		}
	}
}

// fakeSubfolders puts a glab in PATH for the test, whose settings say the
// folder the GitLab of each host is installed under. It returns the hosts
// asked.
func fakeSubfolders(t *testing.T, subs map[string]string) *[]string {
	t.Helper()
	var asked []string
	standIn(t, "glab", func(r run) printed {
		host, ok := "", false
		if len(r.Args) == 4 && r.Args[0] == "config" && r.Args[1] == "get" {
			host, ok = strings.CutPrefix(r.Args[2], "--host=")
		}
		if !ok {
			t.Errorf("ran glab %v", r.Args)
			return printed{Out: "", Err: "", Status: 1}
		}
		asked = append(asked, host)
		if r.Args[3] != "subfolder" {
			return said("")
		}
		return said(subs[host] + "\n")
	})
	return &asked
}

// A GitLab installed under a folder of its server: the project sent to the
// API is the path after that folder, and --repo of the checkout has the
// folder, which glab takes off itself.
func TestGlabSubfolder(t *testing.T) {
	prSettingsFor(t, map[string]string{"git.example.com": "gitlab", "gl.example.com": "gitlab"}, t.TempDir())
	var got []string
	t.Cleanup(prhost.StubGlab(func(cmd *exec.Cmd, _ []byte) ([]byte, error) {
		got = append(got, strings.Join(cmd.Args[1:], " "))
		return []byte(`[]`), nil
	}))
	sshTo(t, nil)
	asked := fakeSubfolders(t, map[string]string{
		"git.example.com":      "gitlab",
		"git.example.com:8443": "/apps/gitlab/",
		"gitlab.com":           "gitlab",
		"gl.example.com":       "../x",
	})

	for _, c := range []struct{ origin, api, repo string }{
		{origin: "https://git.example.com/gitlab/team/app.git", api: "projects/team%2Fapp/", repo: "https://git.example.com/gitlab/team/app"},
		{origin: "https://git.example.com/gitlab/gitlab/app.git", api: "projects/gitlab%2Fapp/", repo: "https://git.example.com/gitlab/gitlab/app"},
		{origin: "https://git.example.com:8443/apps/gitlab/g/sub/app", api: "projects/g%2Fsub%2Fapp/", repo: "https://git.example.com:8443/apps/gitlab/g/sub/app"},
		// the URL of ssh has no folder before the project
		{origin: "git@git.example.com:gitlab/app.git", api: "projects/gitlab%2Fapp/", repo: "https://git.example.com/gitlab/gitlab/app"},
		// a path that does not start with the folder is the project as it is
		{origin: "https://git.example.com/team/app.git", api: "projects/team%2Fapp/", repo: "https://git.example.com/gitlab/team/app"},
		// gitlab.com is installed under no folder
		{origin: "https://gitlab.com/gitlab/team/app.git", api: "projects/gitlab%2Fteam%2Fapp/", repo: "https://gitlab.com/gitlab/team/app"},
		// a folder that cannot be in a URL is not taken
		{origin: "https://gl.example.com/team/app.git", api: "projects/team%2Fapp/", repo: "https://gl.example.com/team/app"},
	} {
		root := glabfake.Repo(t, c.origin)
		got = nil
		if _, err := prhost.OfBranch(root, "feature"); err != nil {
			t.Fatalf("%s: %v", c.origin, err)
		}
		if len(got) != 1 || !strings.Contains(got[0], " "+c.api) {
			t.Errorf("origin %s: glab api ran with %v, want the endpoint %s", c.origin, got, c.api)
		}
		got = nil
		info := prdata.Info{
			ID:          "42",
			Number:      7,
			Host:        prdata.GitLab,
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
		}
		if err := prhost.Checkout(root, &info); err != nil {
			t.Fatalf("%s: %v", c.origin, err)
		}
		if want := "mr checkout 7 --repo " + c.repo; len(got) != 1 || got[0] != want {
			t.Errorf("origin %s: glab ran with %v, want %s", c.origin, got, want)
		}
	}
	if slices.Contains(*asked, "gitlab.com") {
		t.Errorf("the settings of glab were read for gitlab.com: %v", *asked)
	}

	// only the folder is before the project: the editor cannot read one
	got = nil
	if _, err := prhost.OfBranch(glabfake.Repo(t, "https://git.example.com/gitlab/app.git"), "feature"); err == nil || len(got) != 0 {
		t.Errorf("err = %v, runs %v", err, got)
	}
}

// The folder GitLab is installed under is read from the user's settings of
// glab, with glab run outside the folder: the settings of the repository do
// not say it.
func TestGlabSubfolderFromSettings(t *testing.T) {
	prSettingsFor(t, map[string]string{"sub.example.com": "gitlab", "old.example.com": "gitlab", "none.example.com": "gitlab"}, "")
	var asked []string
	t.Cleanup(prhost.StubGlab(func(cmd *exec.Cmd, _ []byte) ([]byte, error) {
		asked = append(asked, cmd.Args[len(cmd.Args)-1])
		return []byte(`[]`), nil
	}))
	outside, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	standIn(t, "glab", func(r run) printed {
		if dir, err := filepath.EvalSymlinks(r.Dir); err != nil || dir != outside {
			t.Errorf("glab ran in %s, not outside the folder", r.Dir)
		}
		switch r.line() {
		case "config get --host=sub.example.com subfolder":
			return said("gitlab\n")
		case "config get --host=old.example.com api_host":
			return said("old.example.com/apps/gitlab\n")
		case "config get --host=none.example.com api_host":
			return said("none.example.com\n")
		}
		return said("")
	})
	for origin, want := range map[string]string{
		"https://sub.example.com/gitlab/g/r.git":      "projects/g%2Fr/",
		"https://old.example.com/apps/gitlab/g/r.git": "projects/g%2Fr/",
		"https://none.example.com/gitlab/g/r.git":     "projects/gitlab%2Fg%2Fr/",
	} {
		asked = nil
		if _, err := prhost.OfBranch(glabfake.Repo(t, origin), "feature"); err != nil {
			t.Fatalf("%s: %v", origin, err)
		}
		if len(asked) != 1 || !strings.HasPrefix(asked[0], want) {
			t.Errorf("origin %s: asked for %v, want %s", origin, asked, want)
		}
	}
}
