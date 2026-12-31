// Package buildinfo is the version of shj. The commit and the channel of the
// build, and how a version is shown, are in support/buildinfo at the root of the
// repository, which kisui-terminal shares.
package buildinfo

import (
	_ "embed"
	"strings"

	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// version is the version of shj, X.Y.Z. The file next to this one is the only
// place that says it: Nix, npm and the release workflows read it too. It is
// not the version of the module, which go install records in the binary: that
// one is kisui-terminal's.
//
//go:embed VERSION
var version string

// Label is the build's version as shown on the status line, such as
// "v0.1.0 (be64521)", or "v0.1.0-nightly (be64521)" on the nightly channel.
func Label() string {
	return buildinfo.Label(strings.TrimSpace(version), commit(), buildinfo.Channel)
}

// commit is the commit of this build. go install does not record it, but
// keeps it in the version of the module. It may be empty.
func commit() string {
	if c := buildinfo.ResolveCommit(); c != "" {
		return c
	}
	_, _, c, _ := buildinfo.CutPseudoVersion(buildinfo.ModuleVersion())
	return c
}
