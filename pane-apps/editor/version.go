// Package editor holds the version of shj, for the rest of pane-apps/editor/. It is
// here because go:embed only reads files in the directory of its package or
// below it.
package editor

import _ "embed"

// Version is the content of the file VERSION: X.Y.Z and a newline. The file is
// the only place that says the version: Nix, npm and the release workflows read
// it too. It is embedded, not passed in when shj is built, so that a shj from
// go install knows it as well. It is not the version of the module, which go
// install records in the binary: that one is kisui-terminal's.
//
//go:embed VERSION
var Version string
