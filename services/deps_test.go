package services

import (
	"os/exec"
	"strings"
	"testing"
)

// What supports the Apps knows neither them nor kisui serve: a package of
// services/ imports no other package of this repository outside services/.
func TestImportsNothingElseOfThisRepository(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./...").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	const repo = "github.com/mm1995tk/kisui-terminal/"
	for dep := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if strings.HasPrefix(dep, repo) && !strings.HasPrefix(dep, repo+"services") {
			t.Errorf("services/ imports %s", dep)
		}
	}
}
