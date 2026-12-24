package cli

import (
	"os"
	"os/exec"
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
