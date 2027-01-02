package cli

import (
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// Version is the version of kisui-terminal. The commit and the channel of the build,
// and how a version is shown, are in support/buildinfo, which shijimi-editor shares.
// It is set at build time with
// -ldflags "-X github.com/mm1995tk/kisui-terminal/app/cli.Version=...".
var Version = ""

// versionLabel is the build's version as shown to the user, such as
// "v0.1 (be64521)", or "v0.1-nightly (be64521)" on the nightly channel.
func versionLabel() string {
	v, commit := resolveVersion()
	return labelOf(v, commit, buildinfo.Channel)
}

// resolveVersion is the version and commit of this build before they are formatted
// by versionLabel. Values missing from ldflags come from the build info: the module
// version recorded by go install and the commit recorded by go build. Either
// may be empty.
func resolveVersion() (version, commit string) {
	v := Version
	if v == "" {
		v = buildinfo.ModuleVersion()
	}
	return v, buildinfo.ResolveCommit()
}

// labelOf is buildinfo.Label for a version that may be a pseudo-version. That
// names a commit after the latest tag, so it is shown as that tag plus "+",
// such as "v0.2.0+ (a2c02cb)".
func labelOf(v, commit, ch string) string {
	if base, sep, c, ok := buildinfo.CutPseudoVersion(v); ok {
		if commit == "" {
			commit = c
		}
		v = latestTag(base, sep)
		if v != "" {
			v += "+"
		}
	}
	return buildinfo.Label(v, commit, ch)
}

// latestTag returns the tag a pseudo-version was made from, given the part
// before its timestamp and the separator in front of the timestamp.
// "v0.2.1" with "-0." comes from v0.2.0, "v1.0.0-rc.1" with ".0." from
// v1.0.0-rc.1, and a "-" means no tag came before.
func latestTag(base, sep string) string {
	switch sep {
	case ".0.":
		return base
	case "-0.":
		i := strings.LastIndex(base, ".")
		patch, err := strconv.Atoi(base[i+1:])
		if i < 0 || err != nil || patch == 0 {
			return ""
		}
		return base[:i+1] + strconv.Itoa(patch-1)
	}
	return ""
}
