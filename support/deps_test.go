package support

import (
	"os/exec"
	"strings"
	"testing"
)

// What the two apps share knows neither of them: a package of support/
// imports no package of this repository outside support/.
func TestImportsNothingOfTheApps(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "./...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	const repo = "github.com/mm1995tk/kisui-terminal/"
	for dep := range strings.Lines(string(out)) {
		dep = strings.TrimSpace(dep)
		if strings.HasPrefix(dep, repo) && !strings.HasPrefix(dep, repo+"support") {
			t.Errorf("support/ imports %s", dep)
		}
	}
}
