package cli

import (
	"os/exec"
	"strings"
	"testing"
)

// kisui and shj (apps/editor/) are in one module but share no code: they
// meet only through the agreement in docs/protocol.md (the types are copied, in
// core/ctl). The other direction is in apps/editor/shj/deps_test.go.
func TestNoDependencyOnShijimiEditor(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}",
		"../../cmd/kisui/...", "../../core/...", "../../dict/...", "../../services/...", "../../ui/...").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for dep := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(dep, "github.com/mm1995tk/kisui-terminal/apps/editor") {
			t.Errorf("kisui imports %s", dep)
		}
	}
}
