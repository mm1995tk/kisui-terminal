package proposal

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

func TestUnifiedDiff(t *testing.T) {
	var old, cur []string
	for i := 1; i <= 20; i++ {
		old = append(old, "l"+string(rune('a'+i)))
	}
	cur = append(cur, old...)
	cur[10] = "CHANGED"
	got := UnifiedDiff(strings.Join(old, "\n")+"\n", strings.Join(cur, "\n")+"\n")
	var sb strings.Builder
	for _, l := range got {
		if l.Kind == '@' {
			sb.WriteString(tt(l.Text))
			sb.WriteString("\n")
			continue
		}
		sb.WriteString(string(l.Kind))
		sb.WriteString(tt(l.Text))
		sb.WriteString("\n")
	}
	want := "@@ -8,7 +8,7 @@\n li\n lj\n lk\n-ll\n+CHANGED\n lm\n ln\n lo\n"
	if sb.String() != want {
		t.Errorf("diff =\n%s\nwant\n%s", sb.String(), want)
	}
	if d := UnifiedDiff("a\n", "a\n"); len(d) != 1 {
		t.Errorf("no-change diff = %v", d)
	}
	if d := UnifiedDiff("", "x\ny\n"); tt(d[0].Text) != "@@ -1,0 +1,2 @@" || len(d) != 3 {
		t.Errorf("new file diff = %v", d)
	}
}

// tt is the plain text of m.
func tt(m msg.Msg) string { return m.String() }
