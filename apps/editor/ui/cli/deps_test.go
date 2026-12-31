package cli

import (
	"os/exec"
	"strings"
	"testing"
)

// The editor imports nothing of kisui, though they are in one module: a shj in a
// terminal and kisui meet through the agreement in
// docs/design/kisui-shj-protocol.md (the types are copied, in
// internal/core/internal/protocol/ctl). So shj builds without kisui, and works in any
// terminal. What kisui may import of the editor is in ui/cli/deps_test.go of the
// repository. What the two share is in support/, which knows neither of them
// (support/deps_test.go).
func TestNoDependencyOnKisui(t *testing.T) {
	const module = "github.com/mm1995tk/kisui-terminal/"
	out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "../../...", "../../../../cmd/shj", "../../../../cmd/shijimi").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for dep := range strings.Lines(string(out)) {
		p, ok := strings.CutPrefix(strings.TrimSpace(dep), module)
		if ok && !strings.HasPrefix(p, "apps/editor/") && !strings.HasPrefix(p, "support/") && !strings.HasPrefix(p, "cmd/sh") { // the entries, cmd/shj and cmd/shijimi
			t.Errorf("the editor imports %s", dep)
		}
	}
}
