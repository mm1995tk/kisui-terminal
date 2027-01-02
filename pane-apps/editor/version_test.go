package editor_test

import (
	"regexp"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor"
)

// The release workflows raise the version in the file and read it back, so it
// is X.Y.Z and nothing else.
func TestVersionFile(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+\n$`).MatchString(editor.Version) {
		t.Errorf("VERSION is %q, want X.Y.Z and a newline", editor.Version)
	}
}
