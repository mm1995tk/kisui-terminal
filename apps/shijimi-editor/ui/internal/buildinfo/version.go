package buildinfo

import (
	_ "embed"
	"regexp"
	"runtime/debug"
	"strings"
)

// version is the version of shj, X.Y.Z. The file next to this one is the only
// place that says it: Nix, npm and the release workflows read it too. It is
// not the version of the module, which go install records in the binary: that
// one is kisui-terminal's.
//
//go:embed VERSION
var version string

// Commit is set at build time with
// -ldflags "-X github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/buildinfo.Commit=...".
// The channel (stable or nightly) is Channel, set the same way.
var Commit = ""

// Label is the build's version as shown on the status line, such as
// "v0.1.0 (be64521)", or "v0.1.0-nightly (be64521)" on the nightly channel.
func Label() string {
	v, c := Resolve()
	return formatVersion(v, c, Channel)
}

// Resolve is the version and commit of this build before they are formatted
// for the status line. A commit missing from ldflags comes from the build
// info: go build records it, and go install keeps it in the version of the
// module. It may be empty.
func Resolve() (v, commit string) {
	c := Commit
	if bi, ok := debug.ReadBuildInfo(); ok && c == "" {
		c = buildSetting(bi, "vcs.revision")
		if c != "" && buildSetting(bi, "vcs.modified") == "true" {
			c += "-dirty"
		}
		if c == "" {
			c = pseudoVersionCommit(bi.Main.Version)
		}
	}
	return strings.TrimSpace(version), c
}

func buildSetting(bi *debug.BuildInfo, key string) string {
	for _, s := range bi.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}

// pseudoVersion matches the tail go install gives an untagged commit, such as
// the "-0.20261018160725-a2c02cb46b0c" in "v0.2.1-0.20261018160725-a2c02cb46b0c".
var pseudoVersion = regexp.MustCompile(`(?:-0\.|\.0\.|-)\d{14}-([0-9a-f]{12})$`)

// pseudoVersionCommit is the commit a pseudo-version of the module names, or
// "" for the version of a tag.
func pseudoVersionCommit(v string) string {
	m := pseudoVersion.FindStringSubmatch(v)
	if m == nil {
		return ""
	}
	return m[1]
}

// formatVersion puts version v, a channel name (as in "v0.1.0-nightly") and
// the short form of commit together.
func formatVersion(v, commit, ch string) string {
	label := "v" + v
	if ch != "" {
		label += "-" + ch
	}
	if commit == "" {
		return label
	}
	hash, dirty := strings.CutSuffix(commit, "-dirty")
	if len(hash) > 7 {
		hash = hash[:7]
	}
	if dirty {
		hash += "-dirty"
	}
	return label + " (" + hash + ")"
}
