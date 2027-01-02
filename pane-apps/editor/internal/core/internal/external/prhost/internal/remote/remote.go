// Package remote reads the URL of a remote of git: the host, the project, and
// whether ssh reaches it. It takes the text of the URL, and asks neither git
// nor the server.
package remote

import (
	"net/url"
	"regexp"
	"strings"
)

// Host is the host of the URL of a remote, in lower case and without
// the port, or "" when the URL has none (a path) or cannot be read.
func Host(remote string) string {
	host := ""
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil || u.Scheme == "file" {
			return ""
		}
		host = u.Hostname()
	} else if at, _, ok := strings.Cut(remote, ":"); ok && !strings.ContainsAny(at, `/\`) {
		// the scp form, user@host:path. A path with a colon after a slash is
		// a path, as git reads it.
		host = at[strings.LastIndex(at, "@")+1:]
	}
	host = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
	for _, c := range host {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune(".-_:", c)) {
			return ""
		}
	}
	return host
}

var projectPart = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.-]*$`)

// ProjectPart reports whether p can be a part of the path of a project on
// GitLab.
func ProjectPart(p string) bool {
	return p != "." && p != ".." && projectPart.MatchString(p)
}

// Project is the path of the project (group/sub/name) in the URL of a
// remote, without .git, or "" when the URL has none that GitLab could have.
func Project(remote string) string {
	var path string
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil {
			return ""
		}
		// as it is in the URL: an escaped character is not one GitLab has
		path = u.EscapedPath()
	} else if at, rest, ok := strings.Cut(remote, ":"); ok && !strings.ContainsAny(at, `/\`) {
		path = rest
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts {
		if !ProjectPart(p) {
			return ""
		}
	}
	return path
}

// SSH reports whether the URL of a remote is reached through ssh (the
// scp form, or ssh://).
func SSH(remote string) bool {
	scheme, _, ok := strings.Cut(remote, "://")
	if !ok {
		return true
	}
	switch strings.ToLower(scheme) {
	case "ssh", "git+ssh", "ssh+git":
		return true
	}
	return false
}
