package cli_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/db-client/cli"
	"github.com/mm1995tk/kisui-terminal/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/cli/subcommand"
)

// The kisui of these tests has only the commands under "db".
func TestMain(m *testing.M) {
	clitest.Main(m, func() {
		i := slices.IndexFunc(cli.Command.Sub, func(c subcommand.Command) bool { return c.Name == os.Args[2] })
		os.Exit(cli.Command.Sub[i].Run(os.Args[3:]))
	})
}

// The skill of kisui (cli/skill/SKILL.md), which a coding agent reads, has a
// heading for every command, as for those of cli (cli/skill_test.go).
func TestSkillCoversCommands(t *testing.T) {
	text, err := os.ReadFile("../../../cli/skill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cli.Command.Sub {
		if synopsis := "### kisui db " + c.Name + " " + c.Args; !strings.Contains(string(text), synopsis+"\n") {
			t.Errorf("SKILL.md has no heading %q: add the usage of the new command", synopsis)
		}
	}
}
