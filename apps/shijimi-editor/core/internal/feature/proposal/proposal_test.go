package proposal

import (
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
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

func TestQueue(t *testing.T) {
	var q Queue[int]
	p1 := New("one", "/a", "/a", "x\n", "y\n", 1)
	p2 := New("two", "/b", "/b", "x\n", "y\n", 2)
	p3 := New("three", "/c", "/c", "x\n", "y\n", 3)
	q.Add(p1)
	q.Add(p2)
	q.Add(p3)
	if q.First() != p1 || q.Len() != 3 {
		t.Fatalf("first = %v len = %d", q.First(), q.Len())
	}
	q.Drop(p1)
	if q.First() != p2 {
		t.Errorf("first after the drop = %v", q.First())
	}
	q.Drop(q.Named("two")[0])
	q.DropFrom(3)
	if q.Len() != 0 || q.First() != nil {
		t.Errorf("left %d", q.Len())
	}
}

// tt is the plain text of m.
func tt(m msg.Msg) string { return m.String() }
