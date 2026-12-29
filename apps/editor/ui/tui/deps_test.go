package tui

import (
	"os/exec"
	"strings"
	"testing"
)

// The packages under ui/tui/internal are the parts of the terminal UI that do
// not need App: the colors and styles (theme), the multiplexers that the
// terminal commands use (mux), the drawing of what core says to show (draw),
// the pointer (mouse), a shell on a PTY (term), and the built-in terminal panel (termpanel). App wires them together; they
// do not know it, and do not run the program (bubbletea). Under them are the terminal's
// cursor (caret), the images of a terminal (kittyproto) and the VT emulator (vt). Of the packages
// under ui/tui, a part may use only what tuiParts lists (paths under ui/tui).
var tuiParts = map[string][]string{
	"theme":      nil,
	"mux":        {"internal/term"},
	"mouse":      nil,
	"term":       nil,
	"caret":      nil,
	"kittyproto": nil,
	"vt":         nil,
	"draw":       {"internal/theme", "internal/kittyproto"},
	"termpanel":  {"internal/mouse", "internal/term", "internal/theme", "internal/vt"},
}

func TestTUIPartsStayBelowApp(t *testing.T) {
	const mod = "github.com/mm1995tk/kisui-terminal/apps/editor/"
	const parts = mod + "ui/tui/internal/"
	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}} {{join .Imports " "}}`, "./internal/...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	seen := map[string]bool{}
	for line := range strings.SplitSeq(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		name, ok := strings.CutPrefix(f[0], parts)
		if !ok {
			continue
		}
		allowed, known := tuiParts[name]
		if !known {
			t.Errorf("%s is not in tuiParts: say which parts it may use", f[0])
			continue
		}
		seen[name] = true
	imports:
		for _, imp := range f[1:] {
			if strings.HasPrefix(imp, "charm.land/bubbletea") {
				t.Errorf("%s imports %s", f[0], imp)
			}
			if !strings.HasPrefix(imp, mod+"ui/tui") {
				continue // core, internal/ and the libraries
			}
			for _, a := range allowed {
				if imp == mod+"ui/tui/"+a {
					continue imports
				}
			}
			t.Errorf("%s imports %s", f[0], imp)
		}
	}
	for name := range tuiParts {
		if !seen[name] {
			t.Errorf("tuiParts names %s, which go list did not find", name)
		}
	}
}
