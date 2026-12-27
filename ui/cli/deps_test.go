package cli

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const appsPath = "github.com/mm1995tk/kisui-terminal/apps/"

// goList runs go list with args and returns its lines.
func goList(t *testing.T, args ...string) []string {
	t.Helper()
	out, err := exec.Command("go", append([]string{"list"}, args...)...).Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	return strings.Fields(string(out))
}

// testedWith are the packages of the Apps that a test of the base may import, by
// the package under test. Keep it empty but for what is on its way out: the test
// runs a real shell with the prompt marks of core/server/shell_integration.go,
// and goes to apps/terminal with that file.
var testedWith = map[string][]string{
	"github.com/mm1995tk/kisui-terminal/core/server": {appsPath + "terminal/core/emulator"},
}

// The tests of the base know no App either. What a test needs of an App is
// played by a fake (core/server/faketerm_test.go); the real ones are tested with
// the serve in cmd/kisui.
func TestTestsOfBaseKnowNoApp(t *testing.T) {
	const format = `{{$p := .ImportPath}}{{range .TestImports}}{{$p}}={{.}}{{"\n"}}{{end}}{{range .XTestImports}}{{$p}}={{.}}{{"\n"}}{{end}}`
	for _, line := range goList(t, "-f", format, "../../core/...", "../../dict/...", "../../services/...", "../../ui/...") {
		pkg, dep, _ := strings.Cut(line, "=")
		if strings.HasPrefix(dep, appsPath) && !slices.Contains(testedWith[pkg], dep) {
			t.Errorf("the tests of %s import %s", pkg, dep)
		}
	}
}

// The base of kisui (core, dict, services, ui/...) does not know the apps of apps/: the
// startup entry cmd/kisui hands them to cli.Main. What the base and an app say
// to each other is JSON between two processes. That an app imports nothing of
// kisui is checked on its side (apps/editor/shj/deps_test.go).
func TestBaseKnowsNoApp(t *testing.T) {
	for _, dep := range goList(t, "-deps", "-f", "{{.ImportPath}}", "../../core/...", "../../dict/...", "../../services/...", "../../ui/...") {
		if strings.HasPrefix(dep, appsPath) {
			t.Errorf("the base of kisui imports %s", dep)
		}
	}
}

// cmd/kisui imports only the entry of an app, apps/<name>/app.
func TestEntryImportsOnlyApps(t *testing.T) {
	for _, dep := range goList(t, "-f", `{{range .Imports}}{{.}}{{"\n"}}{{end}}`, "../../cmd/kisui") {
		if name, ok := strings.CutPrefix(dep, appsPath); ok && !(strings.Count(name, "/") == 1 && strings.HasSuffix(name, "/app")) {
			t.Errorf("cmd/kisui imports %s", dep)
		}
	}
}

// An app does not import another app.
func TestAppsDoNotImportEachOther(t *testing.T) {
	dirs, err := os.ReadDir("../../apps")
	if err != nil {
		t.Skip(err)
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		for _, dep := range goList(t, "-deps", "-f", "{{.ImportPath}}", "../../apps/"+d.Name()+"/...") {
			if strings.HasPrefix(dep, appsPath) && !strings.HasPrefix(dep, appsPath+d.Name()+"/") {
				t.Errorf("the app %s imports %s", d.Name(), dep)
			}
		}
	}
}
