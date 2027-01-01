package backend

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	goimage "image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// open starts a session on a.txt of a folder of files, with a window that has
// its first frame.
func open(t *testing.T, files map[string]string) (*Session, *window) {
	t.Helper()
	dir := folder(t, files)
	s := newTestSession(t, dir, filepath.Join(dir, "a.txt"))
	w := newWindow()
	w.take(t, s.frame())
	return s, w
}

// next is the last message of kind in the next frame, "" when there is none.
func next(t *testing.T, s *Session, w *window, kind string) string {
	t.Helper()
	w.take(t, s.frame())
	if name, _, _ := strings.Cut(kind, " "); !has(w.kinds, name) {
		return ""
	}
	return string(w.last[kind])
}

func TestTypedText(t *testing.T) {
	s, _ := open(t, map[string]string{"a.txt": "\n"})
	press(s, "i")
	send(s, `{"t":"text","text":"é"}`, `{"t":"text","text":"日本"}`, `{"t":"text","text":"j\nk"}`, `{"t":"paste","text":"!"}`, `{"t":"text","text":""}`)
	if got := s.core.Facts().Cur.Text().Buf.Text(); got != "é日本j\nk!\n" {
		t.Errorf("typed %q", got)
	}
}

func TestKeyOf(t *testing.T) {
	k, ok := keyOf(schema.KeyPress{Code: "a", Shifted: "A", Base: "a", Text: "", Mods: []string{"ctrl", "shift"}, Repeat: true})
	if want := (core.Key{Code: 'a', ShiftedCode: 'A', BaseCode: 'a', Text: "", Mod: core.ModCtrl | core.ModShift, Repeat: true}); !ok || k != want {
		t.Errorf("%v %v, want %v", k, ok, want)
	}
	if _, ok := keyOf(schema.KeyPress{Code: "AudioVolumeUp", Shifted: "", Base: "", Text: "", Mods: nil, Repeat: false}); ok {
		t.Error("a key with no name is taken")
	}
}

// A press in the other pane gives it the keys, and moves its cursor.
func TestPressInTheOtherPane(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": numbered(9)})
	s.apply(s.core.TwoPanes().Split)
	press(s, "esc")
	w.take(t, s.frame())
	if _, ok := w.lines["1.text"]; !ok {
		t.Fatalf("no second pane: %v", w.lines)
	}
	if inside(s).Desk.PaneSide() != 1 {
		t.Fatal("the new pane does not have the keys")
	}
	send(s, `{"t":"press","key":"0.text","row":4,"col":2,"clicks":1}`)
	if at := s.core.Facts().Cur.Text().Buf.Cur; inside(s).Desk.PaneSide() != 0 || at.Row != 4 || at.Col != 2 {
		t.Errorf("the keys are in pane %d, at %v", inside(s).Desk.PaneSide(), at)
	}
	w.take(t, s.frame())
	w.same(t, s, "after the press")
}

// In insert mode a press on the right half of a cell puts the cursor after its
// character.
func TestPressOnTheRightHalf(t *testing.T) {
	s, _ := open(t, map[string]string{"a.txt": "one two\n"})
	press(s, "i")
	for col, want := range map[int]int{2: 3, 6: 7} {
		send(s, fmt.Sprintf(`{"t":"press","key":"0.text","row":0,"col":%d,"right":true,"clicks":1}`, col), `{"t":"release","key":"0.text"}`)
		if at := s.core.Facts().Cur.Text().Buf.Cur; at.Col != want {
			t.Errorf("a press on the right half of column %d puts the cursor at %v, want column %d", col, at, want)
		}
	}
}

// The panes can be of different widths: what is far right in the wide one is where
// the pointer is, though the narrow one had the keys until the press.
func TestPressInAWiderPane(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": strings.Repeat(strings.Repeat("words ", 11)+"\n", 60)})
	send(s, `{"t":"size","cols":120,"rows":40,"main":{"cols":95,"rows":30},"side":{"cols":24,"rows":36},"borders":{"panes":0.8}}`)
	s.apply(s.core.TwoPanes().Split)
	press(s, "esc")
	for _, c := range []struct {
		clicks     int
		start, end core.Pos
	}{
		{clicks: 1, start: core.Pos{Row: 40, Col: 50}, end: core.Pos{Row: 41, Col: 61}},
		{clicks: 2, start: core.Pos{Row: 40, Col: 48}, end: core.Pos{Row: 41, Col: 61}},
	} {
		s.apply(func() []core.Effect { s.core.TwoPanes().Focus(1); return nil }) // the narrow one
		w.take(t, s.frame())
		if inside(s).Desk.PaneSide() != 1 {
			t.Fatal("the narrow pane does not have the keys")
		}
		send(s, `{"t":"view","key":"0.text","top":20,"left":0}`)
		send(s, fmt.Sprintf(`{"t":"press","key":"0.text","row":40,"col":50,"clicks":%d}`, c.clicks), `{"t":"drag","key":"0.text","row":41,"col":60}`)
		b := s.core.Facts().Cur.Text().Buf
		if start, end, ok := b.Selection(); inside(s).Desk.PaneSide() != 0 || !ok || start != c.start || end != c.end {
			t.Errorf("%d clicks select %v to %v in pane %d, want %v to %v", c.clicks, start, end, inside(s).Desk.PaneSide(), c.start, c.end)
		}
		if got := next(t, s, w, "scroll 0.text"); got != "" {
			t.Errorf("the pane scrolls to where its cursor was: %s", got)
		}
	}
}

// A press is on what the window shows, which the editor may not know yet: the
// cursor goes there, and the text stays where it is.
func TestPressBeforeTheViewIsTold(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": strings.Repeat(strings.Repeat("words ", 40)+"\n", 200)})
	for _, row := range []int{30, 100, 29, 0} { // the first is the row that is half in view at the bottom
		send(s, fmt.Sprintf(`{"t":"press","key":"0.text","row":%d,"col":150,"clicks":1}`, row), `{"t":"release","key":"0.text"}`)
		if at := s.core.Facts().Cur.Text().Buf.Cur; at.Row != row || at.Col != 150 {
			t.Errorf("a press on row %d puts the cursor at %v", row, at)
		}
		w.take(t, s.frame())
		if has(w.kinds, "scroll") {
			t.Errorf("a press on row %d scrolls: %s", row, w.last["scroll 0.text"])
		}
		w.same(t, s, fmt.Sprint("a press on row ", row))
	}
	press(s, "l") // a key moves the cursor: it is shown
	if got := next(t, s, w, "scroll 0.text"); got == "" {
		t.Error("a key does not scroll to the cursor")
	}
}

// A press on a text that is not in the pane any more, which the window is about to
// be told, is not one on the text that is there now.
func TestPressOnTheTextBefore(t *testing.T) {
	s, _ := open(t, map[string]string{"a.txt": numbered(9), "b.txt": numbered(9)})
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "b.txt")); return nil })
	send(s, `{"t":"press","key":"0.text","row":4,"col":2,"clicks":2}`, `{"t":"drag","key":"0.text","row":6,"col":2}`)
	if at := s.core.Facts().Cur.Text().Buf.Cur; at.Row != 0 || at.Col != 0 {
		t.Errorf("the cursor of the other file is at %v", at)
	}
	s.frame()
	send(s, `{"t":"press","key":"0.text","row":4,"col":2,"clicks":1}`)
	if at := s.core.Facts().Cur.Text().Buf.Cur; at.Row != 4 {
		t.Errorf("a press on the file that is shown puts the cursor at %v", at)
	}
}

// Sizes that no window has do not stop the editor.
func TestWrongSizes(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n", "b.md": "# a\n\n---\n\n| a | b |\n|---|---|\n| c | d |\n"})
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "b.md")); return nil })
	press(s, "i", "x", "esc")
	s.apply(s.core.Preview().Toggle)
	for _, n := range []string{"-9", "2000000000000", "9000000000000000000"} {
		size := strings.ReplaceAll(`{"t":"size","cols":N,"rows":N,"main":{"cols":N,"rows":N},"side":{"cols":N,"rows":N},"borders":{"preview":N,"panes":N},"cellW":N,"cellH":N}`, "N", n)
		send(s, size)
		w.take(t, s.frame())
		press(s, "j")
		w.take(t, s.frame())
	}
	if got := s.core.Facts().Cur.Text().Buf.Text(); !strings.HasPrefix(got, "x# a") {
		t.Errorf("the text is %q", got)
	}
}

// The borders are the window's: the keys of the resize mode ask it to move them.
func TestResizeKeys(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n", "b.md": "# b\n"})
	shares := func() map[core.Border]float64 {
		var m schema.BordersMsg
		if text := next(t, s, w, "borders"); text != "" {
			if err := json.Unmarshal([]byte(text), &m); err != nil {
				t.Fatal(err)
			}
		}
		return m.Borders
	}
	s.apply(s.core.Regions().StartResize)
	press(s, "l")
	if got := shares(); len(got) != 1 || got[core.BorderSide] != 26.0/120 {
		t.Errorf("right moves %v, want the side bar to 26 of 120", got)
	}
	press(s, "down")
	if got := shares(); got != nil {
		t.Errorf("down moves %v, with no border below", got)
	}
	press(s, "=")
	if got := shares(); len(got) != 5 || got[core.BorderSide] != 0 {
		t.Errorf("= gives %v", got)
	}
	press(s, "esc", "l")
	if got := shares(); got != nil {
		t.Errorf("after esc a key moves %v", got)
	}
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "b.md")); return nil })
	s.apply(s.core.Preview().Toggle)
	s.apply(s.core.Regions().StartResize)
	press(s, "h")
	if got := shares(); got[core.BorderPreview] >= 0.5 || got[core.BorderPreview] < 0.4 {
		t.Errorf("left moves %v, want the preview wider", got)
	}
}

func TestOpenURL(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n"})
	s.OpenURL(core.URLToOpen{URL: "https://example.com", CopyIfNot: true})
	if got := next(t, s, w, "openUrl"); !strings.Contains(got, "https://example.com") {
		t.Errorf("asked %q", got)
	}
	send(s, `{"t":"opened","error":"no browser"}`, `{"t":"opened","error":"asked by nobody"}`)
	if got := next(t, s, w, "copy"); !strings.Contains(got, "https://example.com") {
		t.Errorf("one that does not open is not copied: %q", got)
	}
}

func TestTheme(t *testing.T) {
	was := core.CurTheme()
	defer core.ActivateTheme(was)
	s, w := open(t, map[string]string{"a.txt": "x\n"})
	before := string(w.last["colors"])
	other := *was
	other.EditorBg = "#123456"
	core.ActivateTheme(&other)
	if got := next(t, s, w, "colors"); got == "" || got == before {
		t.Error("the colors of the new theme are not sent")
	}
}

func TestImage(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, goimage.NewRGBA(goimage.Rect(0, 0, 4, 2))); err != nil {
		t.Fatal(err)
	}
	s, w := open(t, map[string]string{"a.txt": "x\n", "p.png": b.String()})
	send(s, `{"t":"size","cols":120,"rows":40,"main":{"cols":95,"rows":30},"side":{"cols":24,"rows":36},"borders":{},"cellW":8.2,"cellH":17}`)
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "p.png")); return nil })
	blob := ""
	until(t, s, func() bool {
		w.take(t, s.frame())
		var m struct {
			View struct {
				Images []struct {
					Blob string `json:"blob"`
				} `json:"images"`
			} `json:"view"`
		}
		w.get(t, "main", &m)
		if len(m.View.Images) == 0 {
			return false
		}
		blob = m.View.Images[0].Blob
		return true
	})
	send(s, `{"t":"blob","blob":"`+blob+`"}`)
	var got schema.ImageMsg
	until(t, s, func() bool { return len(s.said) > 0 })
	if err := json.Unmarshal([]byte(next(t, s, w, "image")), &got); err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(got.Data)
	if err != nil || got.Blob != blob {
		t.Fatalf("%q, %v", got.Blob, err)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil || im.Bounds().Dx() != 4 {
		t.Errorf("the image is %v, %v", im, err)
	}
	send(s, `{"t":"blob","blob":"none"}`)
	if got := next(t, s, w, "image"); !strings.Contains(got, `"data":""`) {
		t.Errorf("an image that is not there is %q", got)
	}
}

// The window may say of an image what it says of any text. An image has no lines:
// nothing comes of it.
func TestPointerAndScrollOnAnImage(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, goimage.NewRGBA(goimage.Rect(0, 0, 4, 2))); err != nil {
		t.Fatal(err)
	}
	s, w := open(t, map[string]string{"a.txt": "x\n", "p.png": b.String()})
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "p.png")); return nil })
	w.take(t, s.frame())
	if s.core.Facts().Cur.Tab.IsText() || w.lines["0.text"] == nil {
		t.Fatal("the image is not shown")
	}
	for _, m := range []string{
		`{"t":"view","key":"0.text","top":0,"left":0,"n":9}`, `{"t":"view","key":"0.text","top":7,"left":3}`, `{"t":"hold","key":"0.text","from":0,"to":300}`,
		`{"t":"press","key":"0.text","row":2,"col":3,"clicks":1}`, `{"t":"drag","key":"0.text","row":9,"col":9}`, `{"t":"release","key":"0.text","row":9,"col":9}`,
		`{"t":"rest","key":"0.text","row":2,"col":3}`,
	} {
		send(s, m)
		w.take(t, s.frame())
		w.same(t, s, m)
	}
}

// A drag past the end of the preview scrolls it, and what it selects is copied.
func TestDragInThePreview(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n", "b.md": strings.Repeat("words\n\n", 100)})
	s.apply(func() []core.Effect { inside(s).Files.Open(filepath.Join(*inside(s).Root, "b.md")); return nil })
	s.apply(s.core.Preview().Toggle)
	w.take(t, s.frame())
	send(s, `{"t":"press","key":"0.preview","row":2,"col":0,"clicks":1}`)
	for range 3 {
		send(s, `{"t":"drag","key":"0.preview","row":200,"col":3}`)
		if got := next(t, s, w, "scroll 0.preview"); got == "" {
			t.Errorf("a drag past the end does not scroll: %v", w.kinds)
		}
	}
	send(s, `{"t":"release","key":"0.preview","row":4,"col":4}`)
	if got := next(t, s, w, "copy"); !strings.Contains(got, `"words\n\nwords"`) || !slices.Contains(w.kinds, "copied") {
		t.Errorf("copied %q, told %v", got, w.kinds)
	}
}

// A press on the space around the text of the hover popup selects from its edge.
func TestPressAroundTheHoverText(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n"})
	s.update(coretest.Hovered("first words\n\nsecond", s.core.Facts().Cur.Text().Buf))
	w.take(t, s.frame())
	for _, c := range []struct { // row 0 is the heading
		from, to string
		want     string
	}{
		{from: `"row":-1,"col":-3`, to: `"row":1,"col":4`, want: "first"},
		{from: `"row":1,"col":6`, to: `"row":-5,"col":-5`, want: "first w"},
		{from: `"row":3,"col":0`, to: `"row":900,"col":900`, want: "second"},
	} {
		send(s, `{"t":"press","name":"hover",`+c.from+`,"clicks":1}`, `{"t":"drag","name":"hover",`+c.to+`}`, `{"t":"release","name":"hover",`+c.to+`}`)
		var m schema.TextMsg
		if err := json.Unmarshal([]byte(next(t, s, w, "copy")), &m); err != nil || m.Text != c.want {
			t.Errorf("from %s to %s copies %q, want %q (%v)", c.from, c.to, m.Text, c.want, err)
		}
	}
}

func TestTerminal(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n"})
	for _, c := range []struct {
		do   func()
		want string
	}{
		{do: s.TermToggle, want: `{"t":"terminal","do":"toggle"}`},
		{do: func() { s.ShowTerm(true) }, want: `{"t":"terminal","do":"show"}`},
		{do: func() { s.ShowTerm(false) }, want: `{"t":"terminal","do":"hide"}`},
		{do: func() { s.TermRun("go test") }, want: `{"t":"terminal","do":"run","text":"go test"}`},
		{do: func() { s.TermPaste("x") }, want: `{"t":"terminal","do":"paste","text":"x"}`},
	} {
		c.do()
		if got := next(t, s, w, "terminal"); got != c.want {
			t.Errorf("%s, want %s", got, c.want)
		}
	}
}

// The menu of a node of the file tree does what the keys of the tree do, on that node.
func TestMenuOfANode(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n", "it's/b.txt": "y\n"})
	ids := []string{"it's", "a.txt"}
	do := func(row int, act string) {
		t.Helper()
		send(s, fmt.Sprintf(`{"t":"nodeDo","key":"files","row":%d,"id":%q,"do":%q}`, row, ids[row], act))
	}
	dir := filepath.Join(*inside(s).Root, "it's")
	for _, c := range []struct {
		row           int
		act, of, want string
	}{
		{row: 0, act: "copyName", of: "copy", want: `{"t":"copy","text":"it's"}`},
		{row: 1, act: "copyRel", of: "copy", want: `{"t":"copy","text":"a.txt"}`},
		{row: 1, act: "copyAbs", of: "copy", want: fmt.Sprintf(`{"t":"copy","text":%q}`, filepath.Join(*inside(s).Root, "a.txt"))},
		{row: 0, act: "cd", of: "terminal", want: fmt.Sprintf(`{"t":"terminal","do":"cd","text":%q}`, dir)},
	} {
		do(c.row, c.act)
		if got := next(t, s, w, c.of); got != c.want {
			t.Errorf("%s: %s, want %s", c.act, got, c.want)
		}
	}
	for _, c := range []struct{ act, initial string }{
		{act: "newFile", initial: dir + "/"}, {act: "newDir", initial: dir + "/"}, {act: "rename", initial: dir},
	} {
		do(0, c.act)
		if !inside(s).Pal.Open() || inside(s).Regions.Focus() != core.FocusExplorer {
			t.Errorf("%s asks nothing", c.act)
		}
		if got := next(t, s, w, "popups"); !strings.Contains(got, fmt.Sprintf(`"text":%q`, c.initial)) {
			t.Errorf("%s asks with %s", c.act, got)
		}
		press(s, "esc")
	}

	answer := func(row int) { // a press on an answer of the question
		send(s, fmt.Sprintf(`{"t":"item","name":"confirm","list":0,"row":%d,"clicks":1}`, row))
	}
	do(0, "delete")
	if got := next(t, s, w, "popups"); !strings.Contains(got, `"name":"confirm"`) || !strings.Contains(got, `{"s":"Delete"}`) || !strings.Contains(got, `{"s":"Keep"}`) {
		t.Errorf("delete asks with %s", got)
	}
	answer(1)
	if _, err := os.Stat(dir); err != nil || inside(s).Ask.Asking() {
		t.Errorf("n: %v, asked %v", err, inside(s).Ask.Current())
	}
	do(0, "delete")
	answer(0)
	if _, err := os.Stat(dir); err == nil {
		t.Error("y does not delete")
	}
}

// The person sees why the window did not do something with the terminal, until it
// is asked for again.
func TestTerminalFailed(t *testing.T) {
	s, w := open(t, map[string]string{"d/a.txt": "x\n"})
	send(s, `{"t":"terminalFailed","error":"a program is running"}`)
	if got := next(t, s, w, "foot"); !strings.Contains(got, "a program is running") {
		t.Errorf("the status line is %s", got)
	}
	send(s, `{"t":"nodeDo","key":"files","row":0,"id":"d","do":"cd"}`)
	if got := next(t, s, w, "foot"); strings.Contains(got, "a program is running") {
		t.Errorf("after the next cd the status line is still %s", got)
	}
}

// A control character edits the line of a shell also inside quotes: the name of a
// folder must not run anything.
func TestMenuCdOfAControlCharacter(t *testing.T) {
	for _, name := range []string{"d\x15touch pwned\r", "d\x03", "d\x1b[A", "d\x7f", "d\u0085x"} {
		s, w := open(t, map[string]string{name + "/a.txt": "x\n"})
		id, err := json.Marshal(name)
		if err != nil {
			t.Fatal(err)
		}
		send(s, fmt.Sprintf(`{"t":"nodeDo","key":"files","row":0,"id":%s,"do":"cd"}`, id))
		foot := next(t, s, w, "foot")
		if slices.Contains(w.kinds, "terminal") {
			t.Errorf("%q is typed: %s", name, w.last["terminal"])
		}
		if !strings.Contains(foot, "Did not cd") {
			t.Errorf("%q: the status line does not tell: %s", name, foot)
		}
	}
}

// What is chosen in the menu is done with the node that the menu opened on, also
// when the tree changed under it.
func TestMenuOfANodeThatMoved(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n", "b.txt": "y\n"})
	do := func(act string) { // the menu of b.txt, which was the second row
		send(s, fmt.Sprintf(`{"t":"nodeDo","key":"files","row":1,"id":"b.txt","do":%q}`, act))
	}
	if err := os.WriteFile(filepath.Join(*inside(s).Root, "aa.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	inside(s).Explorer.Refresh()
	do("copyName")
	if got := next(t, s, w, "copy"); got != `{"t":"copy","text":"b.txt"}` {
		t.Errorf("after aa.txt came above it: %s", got)
	}
	if err := os.Remove(filepath.Join(*inside(s).Root, "b.txt")); err != nil {
		t.Fatal(err)
	}
	inside(s).Explorer.Refresh()
	do("delete")
	if inside(s).Ask.Asking() {
		t.Error("asks about another file when b.txt is gone")
	}
	if got := next(t, s, w, "foot"); !strings.Contains(got, "b.txt") {
		t.Errorf("the status line does not tell: %s", got)
	}
}

// The window is asked for the side bar when the keys go into it, also when they are there already.
func TestShowSide(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n"})
	w.take(t, s.frame())
	if slices.Contains(w.kinds, "showSide") {
		t.Error("opening asks for the side bar")
	}
	for range 2 {
		press(s, "space", "e")
		if got := next(t, s, w, "showSide"); got != `{"t":"showSide"}` {
			t.Errorf("Space e: %q", got)
		}
	}
	press(s, "esc", "j")
	w.take(t, s.frame())
	if slices.Contains(w.kinds, "showSide") {
		t.Error("a key of the text asks for the side bar")
	}
}

// The keys do not stay in a side bar that is closed.
func TestSideClosed(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "x\n"})
	press(s, "space", "e")
	next(t, s, w, "showSide")
	send(s, `{"t":"focus","on":false}`)
	if inside(s).Regions.Focus() != core.FocusExplorer {
		t.Error("the pane without the keys takes them out of the tree")
	}
	send(s, `{"t":"focus","on":true}`, `{"t":"sideOpen","on":false}`)
	if inside(s).Regions.Focus() != core.FocusEditor {
		t.Error("the keys stay in the tree that is closed")
	}
	// The core that puts them there by itself does not open it
	send(s, `{"t":"key","press":{"code":"space","text":" "}}`, `{"t":"key","press":{"code":"b","text":"b"}}`, `{"t":"key","press":{"code":"d","text":"d"}}`)
	if inside(s).Regions.Focus() != core.FocusExplorer {
		t.Fatal("closing the last file does not move the keys to the tree")
	}
	if next(t, s, w, "showSide"); slices.Contains(w.kinds, "showSide") || inside(s).Regions.Focus() != core.FocusEditor {
		t.Error("closing the last file leaves the keys in the tree that is closed")
	}
	// The person who moves them there does, and they stay while it opens
	press(s, "esc")
	if got := next(t, s, w, "showSide"); got == "" {
		t.Error("the closed side bar is not asked for")
	}
	press(s, "j")
	w.take(t, s.frame())
	send(s, `{"t":"sideOpen","on":true}`)
	if inside(s).Regions.Focus() != core.FocusExplorer {
		t.Error("the keys do not stay in the tree while it opens")
	}
}

// A window with no room yet is told nothing of the text, and one of a cell does
// not stop the editor.
func TestSmallWindow(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": numbered(50)})
	send(s, `{"t":"size","cols":0,"rows":0,"main":{"cols":0,"rows":0},"side":{"cols":0,"rows":0},"borders":{}}`)
	press(s, "j")
	if b := s.frame(); len(b) > 0 {
		t.Errorf("a window with no room is sent %s", b)
	}
	send(s, `{"t":"size","cols":3,"rows":2,"main":{"cols":1,"rows":1},"side":{"cols":1,"rows":1},"borders":{}}`)
	press(s, "G", "i", "x", "esc")
	w.take(t, s.frame())
	w.same(t, s, "in a window of a cell")
}

// The window has the clipboard: Space p asks it, and what is typed meanwhile waits.
func TestReadClipboard(t *testing.T) {
	s, w := open(t, map[string]string{"a.txt": "ab\n"})
	press(s, "space", "p", "i", "c")
	if got := next(t, s, w, "readClipboard"); got != `{"t":"readClipboard","n":1}` {
		t.Fatalf("asked %q", got)
	}
	send(s, `{"t":"clipboard","n":1,"text":"XY"}`)
	if got := s.core.Facts().Cur.Text().Buf.Text(); got != "acXYb\n" {
		t.Errorf("pasted %q", got)
	}
	press(s, "esc", "space", "p")
	send(s, `{"t":"clipboard","n":2,"error":"not for a remote machine"}`)
	if st := inside(s).Status; !st.Bad() || !strings.Contains(st.Msg().String(), "not for a remote machine") {
		t.Errorf("status %q", st.Msg())
	}
}

// What the person does while the clipboard is read waits for the paste, in its turn among the keys.
func TestReadClipboardThenPointer(t *testing.T) {
	texts := func(s *Session) map[string]string {
		got := map[string]string{}
		for _, tab := range inside(s).Desk.All() {
			got[filepath.Base(tab.Buf.Path)] = tab.Buf.Text()
		}
		return got
	}
	files := map[string]string{"a.txt": "abcdef\n", "b.txt": "uvwxyz\n"}
	const openB, answer = `{"t":"node","key":"files","row":1,"clicks":2}`, `{"t":"clipboard","n":1,"text":"XY"}`

	t.Run("another file is opened", func(t *testing.T) {
		s, _ := open(t, files)
		press(s, "space", "p", "i", "c")
		send(s, openB)
		press(s, "i", "d")
		send(s, answer)
		if got := texts(s); got["a.txt"] != "acXYbcdef\n" || got["b.txt"] != "duvwxyz\n" {
			t.Errorf("%q", got)
		}
		if got := filepath.Base(s.core.Facts().Cur.Text().Buf.Path); got != "b.txt" {
			t.Errorf("%s is shown", got)
		}
	})
	t.Run("the cursor is put elsewhere", func(t *testing.T) {
		s, w := open(t, files)
		w.take(t, s.frame())
		press(s, "space", "p")
		send(s, `{"t":"press","key":"0.text","row":0,"col":5,"clicks":1}`, `{"t":"release","key":"0.text","row":0,"col":5}`, answer)
		if got := texts(s)["a.txt"]; got != "aXYbcdef\n" {
			t.Errorf("%q", got)
		}
	})
	t.Run("the pane is closed", func(t *testing.T) {
		s, _ := open(t, files)
		press(s, "space", "p", "i", "c")
		send(s, `{"t":"close"}`)
		if got := texts(s)["a.txt"]; got != "cabcdef\n" || s.leaving {
			t.Errorf("%q, leaving %v", got, s.leaving)
		}
		send(s, answer)
		if got := texts(s)["a.txt"]; got != "cabcdef\n" {
			t.Errorf("after the answer: %q", got)
		}
	})
	// Closing gives the paste up: what was copied before does not stand in for it, and the
	// keys to save do not write a text the person has not seen.
	for name, c := range map[string]struct {
		keys    string // after y, which copies the a
		text    string
		leaving bool
	}{
		"Ctrl+V is saved":              {keys: "i ^v ^s", text: "abcdef\n", leaving: true},
		"Ctrl+V twice is saved":        {keys: "i ^v ^v ^s", text: "abcdef\n", leaving: true},
		"Ctrl+V and a letter is saved": {keys: "i ^v c ^s", text: "cabcdef\n", leaving: false},
		"the paste is deleted":         {keys: "space p d ^s", text: "bcdef\n", leaving: false},
		"every file is saved":          {keys: "space p i c esc space b S", text: "cabcdef\n", leaving: false},
		"every file is saved to quit":  {keys: "space p i c esc space q w", text: "cabcdef\n", leaving: false},
	} {
		t.Run("the pane is closed: "+name, func(t *testing.T) {
			s, _ := open(t, files)
			path := inside(s).Desk.CurText().Buf.Path
			press(s, "y")
			for k := range strings.FieldsSeq(c.keys) {
				if ctrl, ok := strings.CutPrefix(k, "^"); ok {
					send(s, `{"t":"key","press":{"code":"`+ctrl+`","mods":["ctrl"]}}`)
				} else {
					press(s, k)
				}
			}
			send(s, `{"t":"close"}`, answer)
			disk, err := os.ReadFile(path)
			if got := texts(s)["a.txt"]; got != c.text || s.leaving != c.leaving || string(disk) != files["a.txt"] || err != nil {
				t.Errorf("%q, leaving %v, on disk %q, %v", got, s.leaving, disk, err)
			}
			if c.leaving {
				return
			}
			press(s, "n") // keep editing: the file can be saved again
			send(s, `{"t":"key","press":{"code":"s","mods":["ctrl"]}}`)
			if disk, err = os.ReadFile(path); string(disk) != c.text || err != nil {
				t.Errorf("saved after the question: %q, %v", disk, err)
			}
		})
	}
	t.Run("the text of a field is read and replaced", func(t *testing.T) {
		s, w := newField(t, "")
		press(s, "a")
		send(s, `{"t":"key","press":{"code":"v","mods":["ctrl"]}}`)
		press(s, "b")
		send(s, `{"t":"fieldPick","n":7}`, `{"t":"fieldStart","n":2,"text":"other"}`, answer)
		m, now := heard(t, s, w, "fieldPicked")
		if !now || m["text"] != "aXYb" {
			t.Errorf("picked %v", m)
		}
		if got, _, _ := s.core.Field().Text(); got != "other" {
			t.Errorf("the field has %q", got)
		}
	})
}
