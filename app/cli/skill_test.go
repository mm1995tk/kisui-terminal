package cli_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// SKILL.md has a heading for every command of the help that runs in a pane. The
// commands that do not ("serve", "attach", "skill install") are not for the
// agent, and "proxy" is for a person who watches the exchanges in a terminal.
func TestSkillCoversCommands(t *testing.T) {
	t.Parallel()
	skip := []string{"serve", "attach", "relay", "proxy [--listen <addr>] [-v]", "skill install [dir]", "arecord [-f S16_LE -r 16000 -c 1 -t raw] [-|<file>]", "--version", "--help"}
	for _, c := range apps["mine"].Commands {
		skip = append(skip, c.Name) // not a command of kisui itself
	}
	text, err := os.ReadFile("skill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for l := range strings.Lines(clitest.Outside(t).Kisui("--help").Out) {
		l, ok := strings.CutPrefix(l, "  kisui ")
		if !ok {
			continue
		}
		synopsis, _, _ := strings.Cut(l, "  ")
		if slices.Contains(skip, synopsis) || slices.Contains(skip, strings.Fields(synopsis)[0]) {
			continue
		}
		checked++
		if !strings.Contains(string(text), "### kisui "+synopsis+"\n") {
			t.Errorf("SKILL.md has no heading %q: add the usage of the new command (or list it in skip)", "### kisui "+synopsis)
		}
	}
	if checked < 50 {
		t.Errorf("only %d commands were found in the help", checked)
	}
}

func TestSkillInstall(t *testing.T) {
	t.Parallel()
	skill, err := os.ReadFile("skill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	sh := clitest.Outside(t)
	given := filepath.Join(sh.Home, "a", "b")
	for _, c := range []struct {
		args []string
		dir  string
	}{
		{nil, filepath.Join(sh.Home, ".claude", "skills", "kisui-terminal")},
		{[]string{given}, given},
	} {
		path := filepath.Join(c.dir, "SKILL.md")
		if r := sh.Kisui(append([]string{"skill", "install"}, c.args...)...); r != (clitest.Result{Code: 0, Out: dict.Current().SkillInstallWritten(path) + "\n", Err: ""}) {
			t.Errorf("skill install %q: %+v", c.args, r)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != string(skill) {
			t.Errorf("skill install %q wrote another text: %v", c.args, err)
		}
	}
	clitest.CheckUsage(t, "skill install", dict.Current().SkillInstallUsage(), []string{"a", "b"})
}
