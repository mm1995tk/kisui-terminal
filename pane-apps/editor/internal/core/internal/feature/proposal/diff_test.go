package proposal_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
)

func TestUnifiedDiff(t *testing.T) {
	var old, cur []string
	for i := 1; i <= 20; i++ {
		old = append(old, "l"+string(rune('a'+i)))
	}
	cur = append(cur, old...)
	cur[10] = "CHANGED"
	got := proposal.UnifiedDiff(strings.Join(old, "\n")+"\n", strings.Join(cur, "\n")+"\n")
	var sb strings.Builder
	for _, l := range got {
		if l.Kind == '@' {
			sb.WriteString(l.Text.String())
			sb.WriteString("\n")
			continue
		}
		sb.WriteString(string(l.Kind))
		sb.WriteString(l.Text.String())
		sb.WriteString("\n")
	}
	want := "@@ -8,7 +8,7 @@\n li\n lj\n lk\n-ll\n+CHANGED\n lm\n ln\n lo\n"
	if sb.String() != want {
		t.Errorf("diff =\n%s\nwant\n%s", sb.String(), want)
	}
	if d := proposal.UnifiedDiff("a\n", "a\n"); len(d) != 1 {
		t.Errorf("no-change diff = %v", d)
	}
	if d := proposal.UnifiedDiff("", "x\ny\n"); d[0].Text.String() != "@@ -1,0 +1,2 @@" || len(d) != 3 {
		t.Errorf("new file diff = %v", d)
	}
}
