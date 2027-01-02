package remote_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost/internal/remote"
)

// The host of the URL of a remote, in the forms git takes.
func TestHost(t *testing.T) {
	for url, want := range map[string]string{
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
		if got := remote.Host(url); got != want {
			t.Errorf("Host(%q) = %q, want %q", url, got, want)
		}
	}
}

// The path of the project in the URL of a remote.
func TestProject(t *testing.T) {
	for url, want := range map[string]string{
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
		if got := remote.Project(url); got != want {
			t.Errorf("Project(%q) = %q, want %q", url, got, want)
		}
	}
}

// Which URLs of a remote ssh reaches.
func TestSSH(t *testing.T) {
	for url, want := range map[string]bool{
		"git@gitlab.com:g/r.git":                true,
		"gitlab-work:g/r.git":                   true,
		"ssh://git@gitlab.com:2222/g/r.git":     true,
		"SSH://git@gitlab.com/g/r.git":          true,
		"git+ssh://git@gitlab.com/g/r.git":      true,
		"ssh+git://git@gitlab.com/g/r.git":      true,
		"https://gitlab.com/g/r.git":            false,
		"http://git@gitlab.com/g/r.git":         false,
		"git://gitlab.com/g/r.git":              false,
		"https://gitlab.com/ssh://gitlab.com/r": false,
	} {
		if got := remote.SSH(url); got != want {
			t.Errorf("SSH(%q) = %v, want %v", url, got, want)
		}
	}
}
