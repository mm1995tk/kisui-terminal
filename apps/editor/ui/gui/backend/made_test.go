package backend

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// A field of a line that sameLine forgets would leave an old line in the window.
func TestSameLineLooksAtEveryField(t *testing.T) {
	plain := row(1, "x")
	for i := range reflect.TypeFor[core.PaneLine]().NumField() {
		other := plain
		f := reflect.ValueOf(&other).Elem().Field(i)
		name := reflect.TypeFor[core.PaneLine]().Field(i).Name
		switch f.Kind() {
		case reflect.Int:
			f.SetInt(f.Int() + 1)
		case reflect.Bool:
			f.SetBool(!f.Bool())
		case reflect.String:
			f.SetString(f.String() + "y")
		case reflect.Slice:
			f.Set(reflect.Append(f, reflect.Zero(f.Type().Elem())))
		default:
			t.Fatalf("%s is a %v: say here how it differs", name, f.Kind())
		}
		if got, want := sameLine(plain, other), name == "No"; got != want {
			t.Errorf("with another %s, the same is %v, want %v", name, got, want)
		}
	}
	other := plain
	other.No = -1
	if sameLine(plain, other) {
		t.Error("a line with no number is the same as one with a number")
	}
}

// What a frame takes from the one before is what it would have made: after each
// key, the window shows what one that begins now is shown.
func TestLinesTakenFromTheFrameBeforeAreRight(t *testing.T) {
	src := "package a\n\nfunc f() {\n" + strings.Repeat("\tif x {\n\t\tprintln(\"あ\", x)\n\t}\n\n", 40) + "}\n"
	dir := folder(t, map[string]string{"a.go": src})
	s := newTestSession(t, dir, dir+"/a.go")
	w := newWindow()
	w.take(t, s.frame())
	keys := strings.Fields("j j j j l l k 1 0 j x o a b enter c esc u k k O z esc d d g g / x enter n n esc 2 0 j J u")
	for i, k := range keys {
		press(s, k)
		w.take(t, s.frame())
		w.same(t, s, "after "+strings.Join(keys[:i+1], " "))
	}
}

// A key that only moves the cursor makes no line again.
func TestMovingTheCursorMakesNoLine(t *testing.T) {
	dir := folder(t, map[string]string{"a.txt": strings.Repeat("a line\n", 60)})
	s := newTestSession(t, dir, dir+"/a.txt")
	s.frame()
	line := func() *schema.Span { return &s.texts["0.text"].made.rows[5].out.Spans[0] }
	was := line()
	press(s, "j", "l")
	s.frame()
	if line() != was {
		t.Error("the line is made again")
	}
}
