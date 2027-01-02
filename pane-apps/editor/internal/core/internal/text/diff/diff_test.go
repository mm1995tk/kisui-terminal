package diff_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

const sample = `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -1,4 +1,5 @@ package main
 package main
-import "fmt"
+import (
+	"fmt"
+)

 func main() {}
diff --git a/new.txt b/new.txt
new file mode 100644
--- /dev/null
+++ b/new.txt
@@ -0,0 +1 @@
+hello
`

func TestParse(t *testing.T) {
	files := diff.Parse(sample)
	if len(files) != 2 {
		t.Fatalf("files = %d", len(files))
	}
	f := files[0]
	if f.Path() != "main.go" || f.Added != 3 || f.Deleted != 1 {
		t.Fatalf("file0 = %+v", f)
	}
	h := f.Hunks[0]
	if h.Lines[0].OldNo != 1 || h.Lines[0].NewNo != 1 {
		t.Fatalf("line0 = %+v", h.Lines[0])
	}
	if l := h.Lines[3]; l.Kind != diff.Add || l.NewNo != 3 {
		t.Fatalf("line3 = %+v", l)
	}
	if l := h.Lines[5]; l.Kind != diff.Context || l.OldNo != 3 || l.NewNo != 5 {
		t.Fatalf("line5 = %+v", l)
	}
	if files[1].Status != "added" || files[1].Path() != "new.txt" {
		t.Fatalf("file1 = %+v", files[1])
	}
}

func TestLines(t *testing.T) {
	split := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(s, ",")
	}
	cases := []struct {
		old, cur string
		want     []diff.Block
	}{
		{old: "a,b,c", cur: "a,b,c", want: nil},
		{old: "", cur: "a,b", want: []diff.Block{{OldStart: 0, OldEnd: 0, NewStart: 0, NewEnd: 2}}},
		{old: "a,b", cur: "", want: []diff.Block{{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 0}}},
		{old: "a,b,c", cur: "a,x,c", want: []diff.Block{{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2}}},
		{old: "a,b,c,d,e", cur: "a,c,d,x,y,e", want: []diff.Block{{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 1}, {OldStart: 4, OldEnd: 4, NewStart: 3, NewEnd: 5}}},
		{old: "a,b,c", cur: "x,a,b,c,y", want: []diff.Block{{OldStart: 0, OldEnd: 0, NewStart: 0, NewEnd: 1}, {OldStart: 3, OldEnd: 3, NewStart: 4, NewEnd: 5}}},
		{old: "a,a,a", cur: "a,a", want: []diff.Block{{OldStart: 2, OldEnd: 3, NewStart: 2, NewEnd: 2}}},
	}
	for _, c := range cases {
		got := diff.Lines(split(c.old), split(c.cur))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Lines(%q, %q) = %v, want %v", c.old, c.cur, got, c.want)
		}
	}
}

func TestLinesRebuilds(t *testing.T) {
	old := strings.Split("a b c d e f g h i j", " ")
	cur := strings.Split("a c d x y f g i j k", " ")
	var out []string
	pos := 0
	for _, b := range diff.Lines(old, cur) {
		out = append(out, old[pos:b.OldStart]...)
		out = append(out, cur[b.NewStart:b.NewEnd]...)
		pos = b.OldEnd
	}
	out = append(out, old[pos:]...)
	if !reflect.DeepEqual(out, cur) {
		t.Errorf("rebuilt %v, want %v", out, cur)
	}
}
