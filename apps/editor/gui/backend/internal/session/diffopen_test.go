package session_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The bars of a diff take rows from the text, which the window measures after it has drawn
// them. The cursor on the last line stays in view.
func TestCursorStaysInViewWhenADiffTakesRows(t *testing.T) {
	text := numbered(200)
	dir := folder(t, map[string]string{"a.txt": text})
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "base"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	file := filepath.Join(dir, "a.txt")
	lines := strings.SplitAfter(text, "\n")
	kept := strings.Join(slices.Delete(lines, 40, 100), "")
	if err := os.WriteFile(file, []byte(kept), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newTestSession(t, dir, file)
	size := func(rows string) {
		send(s, `{"t":"size","cols":120,"rows":40,"main":{"cols":95,"rows":`+rows+`},"side":{"cols":24,"rows":36},"borders":{}}`)
	}
	size("33")
	s.core.Facts().Cur.Text().Buf.GotoLine(140)
	s.core.Scroll().Follow()
	s.Frame()
	press(s, "space", "g", "h")
	until(t, s, func() bool { return s.core.Facts().Cur.Diff != nil })
	s.Frame()
	size("30")
	s.Frame()

	cur := s.core.Facts().Cur
	top := s.core.Scroll().Top(cur.Text())
	if at := s.core.Panes().Texts.Cursor(cur.Text()); at.Row < top || at.Row >= top+30 {
		t.Errorf("the cursor is on row %d, and the view has the rows from %d to %d", at.Row, top, top+30)
	}
}
