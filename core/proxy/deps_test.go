package proxy

import (
	"os/exec"
	"strings"
	"testing"
)

// The proxy knows neither the Apps nor kisui serve: it imports no other
// package of this repository.
func TestImportsNothingElseOfThisRepository(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	const repo = "github.com/mm1995tk/kisui-terminal/"
	for dep := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(dep, repo) && dep != repo+"core/proxy" {
			t.Errorf("core/proxy imports %s", dep)
		}
	}
}
