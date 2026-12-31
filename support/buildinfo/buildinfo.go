// Package buildinfo is what the build says about a binary of this repository:
// its commit and its release channel, set with ldflags. A stable binary and the
// nightly one are the same program; the channel only changes the names that
// keep the two apart when both are installed, such as the user's
// configuration directory and the socket directory.
//
// The version is not here, because each app has its own: core/buildinfo
// (kisui-terminal) and apps/editor/internal/buildinfo (shijimi-editor) say where
// theirs comes from, and show it with Label.
package buildinfo

import (
	"regexp"
	"runtime/debug"
	"strings"
	"testing"
)

// Commit and Channel are set at build time with
// -ldflags "-X github.com/mm1995tk/kisui-terminal/support/buildinfo.Commit=... -X github.com/mm1995tk/kisui-terminal/support/buildinfo.Channel=nightly".
// An empty Channel means the stable channel.
var Commit, Channel = "", ""

// Nightly is the name of the nightly channel.
const Nightly = "nightly"

// IsNightly reports whether this is a nightly build.
func IsNightly() bool { return Channel == Nightly }

// Suffix returns "-" followed by the channel name, such as "-nightly", or ""
// on the stable channel. It is appended to names shared with the stable
// build, such as "shijimi-editor" + Suffix() for the configuration directory.
func Suffix() string {
	if Channel == "" {
		return ""
	}
	return "-" + Channel
}

// SetForTest makes the rest of a test run as a build of channel ch and
// restores the real channel when the test ends.
func SetForTest(t testing.TB, ch string) {
	t.Helper()
	old := Channel
	Channel = ch
	t.Cleanup(func() { Channel = old })
}

// ResolveCommit is Commit, or the commit go build recorded in the binary (with
// "-dirty" when the tree had changes). It may be empty.
func ResolveCommit() string {
	if Commit != "" {
		return Commit
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	c := setting(bi, "vcs.revision")
	if c != "" && setting(bi, "vcs.modified") == "true" {
		c += "-dirty"
	}
	return c
}

// ModuleVersion is the version of the module that go install recorded in the
// binary, or "" when it recorded none.
func ModuleVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok || bi.Main.Version == "(devel)" {
		return ""
	}
	return bi.Main.Version
}

func setting(bi *debug.BuildInfo, key string) string {
	for _, s := range bi.Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}

// pseudoVersion matches the tail go install gives an untagged commit, such as
// the "-0.20261018160725-a2c02cb46b0c" in "v0.2.1-0.20261018160725-a2c02cb46b0c".
var pseudoVersion = regexp.MustCompile(`(-0\.|\.0\.|-)\d{14}-([0-9a-f]{12})$`)

// CutPseudoVersion splits a pseudo-version of a module into the part before its
// timestamp ("v0.2.1"), the separator in front of the timestamp ("-0.", ".0."
// or "-") and the commit. ok is false for the version of a tag.
func CutPseudoVersion(v string) (base, sep, commit string, ok bool) {
	m := pseudoVersion.FindStringSubmatch(v)
	if m == nil {
		return "", "", "", false
	}
	return strings.TrimSuffix(v, m[0]), m[1], m[2], true
}

// Label is a version as shown to the user: "v0.1 (be64521)", or
// "v0.1-nightly (be64521)" for the channel ch. version may begin with "v"; an
// empty one is shown as "dev", and an empty commit is left out.
func Label(version, commit, ch string) string {
	label := "dev"
	if version != "" {
		label = "v" + strings.TrimPrefix(version, "v")
	}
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
