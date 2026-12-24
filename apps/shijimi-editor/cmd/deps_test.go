package cmd

import (
	"os/exec"
	"strings"
	"testing"
)

// shj and kisui are in one module but share no code: they meet only through
// the agreement in docs/design/kisui-shj-protocol.md (the types are copied, in
// core/internal/base/ctl). So shj builds without kisui, and works in any
// terminal. The other direction is in ui/cli/deps_test.go of the repository.
func TestNoDependencyOnKisui(t *testing.T) {
	const module = "github.com/mm1995tk/kisui-terminal/"
	out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "../...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for dep := range strings.Lines(string(out)) {
		if p, ok := strings.CutPrefix(strings.TrimSpace(dep), module); ok && !strings.HasPrefix(p, "apps/shijimi-editor/") {
			t.Errorf("shj imports %s", dep)
		}
	}
}
