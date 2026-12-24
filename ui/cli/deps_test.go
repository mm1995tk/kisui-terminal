package cli

import (
	"os/exec"
	"strings"
	"testing"
)

// kisui and shj (apps/shijimi-editor/) are in one module but share no code: they
// meet only through the agreement in docs/protocol.md (the types are copied, in
// core/ctl). The other direction is in apps/shijimi-editor/cmd/deps_test.go.
func TestNoDependencyOnShijimiEditor(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}",
		"../../cmd/...", "../../core/...", "../../dict/...", "../../ui/...").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for dep := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(dep, "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor") {
			t.Errorf("kisui imports %s", dep)
		}
	}
}
