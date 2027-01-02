package launch

import (
	"strings"

	editor "github.com/mm1995tk/kisui-terminal/pane-apps/editor"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// Version is the build's version as shown on the status line, such as
// "v0.1.0 (be64521)", or "v0.1.0-nightly (be64521)" on the nightly channel.
func Version() string {
	return buildinfo.Label(strings.TrimSpace(editor.Version), commit(), buildinfo.Channel)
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
