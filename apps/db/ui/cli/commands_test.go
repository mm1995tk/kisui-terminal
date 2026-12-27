package cli

import (
	"os"
	"strings"
	"testing"
)

// The skill of kisui (ui/cli/skill/SKILL.md), which a coding agent reads, has a
// heading for every command, as for those of ui/cli (ui/cli/skill_test.go).
func TestSkillCoversCommands(t *testing.T) {
	text, err := os.ReadFile("../../../../ui/cli/skill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range Command.Sub {
		if synopsis := "### kisui db " + c.Name + " " + c.Args; !strings.Contains(string(text), synopsis+"\n") {
			t.Errorf("SKILL.md has no heading %q: add the usage of the new command", synopsis)
		}
	}
}
