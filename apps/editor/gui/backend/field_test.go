package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// newField is the session of a field that holds text, and a window that has read
// what it said so far.
func newField(t *testing.T, text string) (*Session, *window) {
	t.Helper()
	s := newSession(noHost())
	c, err := core.NewField(s, s, "query.sql", build())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	dict.SetLang(dict.En)
	s.start(c)
	send(s, `{"t":"size","cols":80,"rows":8,"main":{"cols":80,"rows":7}}`, `{"t":"attach"}`, fmt.Sprintf(`{"t":"fieldStart","n":1,"text":%q}`, text))
	w := newWindow()
	w.take(t, s.frame())
	return s, w
}

// heard is the last message of the kind, decoded, and whether it came in the last frame.
func heard(t *testing.T, s *Session, w *window, kind string) (m map[string]any, now bool) {
	t.Helper()
	w.take(t, s.frame())
	for _, k := range w.kinds {
		now = now || k == kind
	}
	if raw := w.last[kind]; raw != nil {
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
	}
	return m, now
}

func picked(t *testing.T, s *Session, w *window) string {
	t.Helper()
	send(s, `{"t":"fieldPick","n":7}`)
	m, now := heard(t, s, w, "fieldPicked")
	if !now || m["n"] != 7.0 {
		t.Fatalf("no answer to fieldPick: %v", m)
	}
	return fmt.Sprintf("%v-%v", m["from"], m["to"])
}

func TestFieldStartsReadyToType(t *testing.T) {
	s, _ := newField(t, "")
	if inside(s).EditKeys.Mode() != core.ModeInsert {
		t.Error("an empty field is not in insert mode")
	}
	s, w := newField(t, "select 1")
	if inside(s).EditKeys.Mode() != core.ModeNormal {
		t.Error("a field with text is not in normal mode")
	}
	if w.last["fieldText"] != nil {
		t.Errorf("the window is told its own text: %s", w.last["fieldText"])
	}
	press(s, "u")
	if text, _, _ := s.core.Field().Text(); text != "select 1" {
		t.Errorf("the text it starts with was undone: %q", text)
	}
	if s.core.Facts().Unsaved {
		t.Error("a field has unsaved changes")
	}
}

func TestFieldTellsItsText(t *testing.T) {
	s, w := newField(t, "")
	press(s, "a", "あ")
	if m, _ := heard(t, s, w, "fieldText"); m["text"] != "aあ" || m["n"] != 1.0 {
		t.Errorf("told %v", m)
	}
	press(s, "left")
	if _, now := heard(t, s, w, "fieldText"); now {
		t.Error("told again with no change")
	}
	send(s, `{"t":"fieldSet","n":2,"text":"b\r\nc"}`)
	if _, now := heard(t, s, w, "fieldText"); now {
		t.Error("the window is told the text it set")
	}
	press(s, "x")
	if m, _ := heard(t, s, w, "fieldText"); m["text"] != "b\ncx" || m["n"] != 2.0 {
		t.Errorf("told %v", m)
	}
	press(s, "esc", "u", "u")
	if m, _ := heard(t, s, w, "fieldText"); m["text"] != "aあ" {
		t.Errorf("undoing what was set gives %v", m)
	}
}

func TestFieldPicked(t *testing.T) {
	const text = "select 😀 from t;\nselect 2"
	for _, c := range []struct {
		name string
		keys []string
		want string
	}{
		{name: "the cursor", keys: nil, want: "0-0"},
		{name: "a motion picks nothing", keys: []string{"w"}, want: "6-6"},
		{name: "select mode", keys: []string{"v", "w"}, want: "0-7"},
		{name: "a line", keys: []string{"x"}, want: "0-18"},
		{name: "everything", keys: []string{"%"}, want: "0-26"},
		{name: "a motion after a line", keys: []string{"x", "j", "b"}, want: "25-25"},
		{name: "a word", keys: []string{"m", "i", "w"}, want: "0-6"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, w := newField(t, text)
			press(s, c.keys...)
			if got := picked(t, s, w); got != c.want {
				t.Errorf("picked %s, want %s", got, c.want)
			}
		})
	}
	s, w := newField(t, text)
	send(s, `{"t":"press","key":"0.text","row":0,"col":0,"clicks":1}`, `{"t":"drag","row":0,"col":3}`, `{"t":"release","row":0,"col":3}`)
	if got := picked(t, s, w); !strings.HasPrefix(got, "0-") || got == "0-0" {
		t.Errorf("the pointer picked %s", got)
	}
}

func TestFieldCompletion(t *testing.T) {
	s, w := newField(t, "")
	labels := func() string {
		w.take(t, s.frame())
		var m struct {
			Popups []struct {
				Name string `json:"name"`
				Body []struct {
					Items []struct {
						Label []struct {
							S string `json:"s"`
						} `json:"label"`
					} `json:"items"`
				} `json:"body"`
			} `json:"popups"`
		}
		if err := json.Unmarshal(w.last["popups"], &m); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range m.Popups {
			for _, it := range p.Body[0].Items {
				text := ""
				for _, l := range it.Label {
					text += l.S
				}
				out = append(out, text)
			}
		}
		return strings.Join(out, " ")
	}
	offer := func(from int, items string) {
		m, now := heard(t, s, w, "fieldComplete")
		if !now {
			t.Fatal("nothing was asked")
		}
		send(s, fmt.Sprintf(`{"t":"fieldOffer","n":%v,"from":%d,"items":%s}`, m["n"], from, items))
	}

	press(s, "a", " ", "o")
	if m, _ := heard(t, s, w, "fieldComplete"); m["text"] != "a o" || m["at"] != 3.0 || m["explicit"] != nil {
		t.Fatalf("asked %v", m)
	}
	send(s, `{"t":"fieldOffer","n":1,"from":0,"items":[{"label":"stale"}]}`)
	if got := labels(); got != "" {
		t.Errorf("an old answer is shown: %s", got)
	}
	press(s, "r")
	// neither sorted nor filtered
	offer(2, `[{"label":"zebra","detail":"table"},{"label":"Order","insert":"\"Order\""},{"label":"alpha"}]`)
	if got := labels(); got != "zebra Order alpha" {
		t.Errorf("shown: %s", got)
	}
	press(s, "down", "tab")
	if text, _, _ := s.core.Field().Text(); text != `a "Order"` {
		t.Errorf("accepting gives %q", text)
	}
	if _, now := heard(t, s, w, "fieldComplete"); now {
		t.Error("accepting asks again")
	}

	// Tab on a list that the last key has not brought up to date waits for the answer
	send(s, `{"t":"fieldStart","n":2,"text":""}`)
	press(s, "s")
	offer(0, `[{"label":"select"},{"label":"sum"}]`)
	press(s, "u", "tab")
	if text, _, _ := s.core.Field().Text(); text != "su" {
		t.Errorf("Tab takes a candidate of the text before: %q", text)
	}
	offer(0, `[{"label":"sum"}]`)
	if text, _, _ := s.core.Field().Text(); text != "sum" {
		t.Errorf("the answer is not accepted: %q", text)
	}
	press(s, "x")
	offer(0, `[{"label":"sumx1"}]`)
	press(s, "y", "tab", "z")
	offer(0, `[{"label":"sumxyz1"}]`)
	if text, _, _ := s.core.Field().Text(); text != "sumxyz" {
		t.Errorf("a key after Tab does not go before it: %q", text)
	}
	send(s, `{"t":"fieldStart","n":3,"text":""}`)
	press(s, "a", " ", "o", "r")
	offer(2, `[{"label":"Order","insert":"\"Order\""}]`)
	press(s, "tab")

	press(s, " ")
	offer(10, `[{"label":"x"}]`)
	press(s, "enter")
	if text, _, _ := s.core.Field().Text(); text != "a \"Order\" \n" {
		t.Errorf("Enter gives %q", text)
	}
	press(s, "b")
	offer(11, `[{"label":"bb"}]`)
	press(s, "esc")
	if got := labels(); got != "" || inside(s).EditKeys.Mode() != core.ModeInsert {
		t.Errorf("the first Esc leaves %q in mode %v", got, inside(s).EditKeys.Mode())
	}
	press(s, "esc")
	if _, now := heard(t, s, w, "fieldEscaped"); now || inside(s).EditKeys.Mode() != core.ModeNormal {
		t.Error("the second Esc is not the one to normal mode")
	}
	press(s, "esc")
	if _, now := heard(t, s, w, "fieldEscaped"); !now {
		t.Error("the third Esc is not told")
	}
	press(s, "i")
	send(s, `{"t":"key","press":{"code":"space","mods":["ctrl"]}}`)
	if m, now := heard(t, s, w, "fieldComplete"); !now || m["explicit"] != true {
		t.Errorf("Ctrl+Space asks %v", m)
	}
}

// The Space tree of a field has only what works on its text.
func TestFieldSpaceTree(t *testing.T) {
	s, w := newField(t, "select 1")
	press(s, "space")
	w.take(t, s.frame())
	var m struct {
		Popups []struct {
			Body []struct {
				Items []struct {
					Key string `json:"key"`
				} `json:"items"`
			} `json:"body"`
		} `json:"popups"`
	}
	if err := json.Unmarshal(w.last["popups"], &m); err != nil {
		t.Fatal(err)
	}
	keys := ""
	for _, it := range m.Popups[0].Body[0].Items {
		keys += it.Key
	}
	if keys != "ypPr" {
		t.Errorf("the keys are %q", keys)
	}
}

// The keys of insert mode, with Ctrl and with Cmd, and the guide of Ctrl are those of the
// editor, but there is nothing to save.
func TestFieldInsertKeys(t *testing.T) {
	s, w := newField(t, "")
	hold := func(mod, code string) {
		send(s, fmt.Sprintf(`{"t":"key","press":{"code":%q,"mods":[%q]}}`, code, mod))
	}
	press(s, "a", "b", "c")
	hold("ctrl", "a")
	press(s, "x")
	hold("ctrl", "e")
	hold("ctrl", "b")
	press(s, "y")
	hold("super", "s")
	if text, _, _ := s.core.Field().Text(); text != "xabyc" {
		t.Errorf("Ctrl+A, E and B: the text is %q", text)
	}
	hold("super", "backspace")
	if text, _, _ := s.core.Field().Text(); text != "c" {
		t.Errorf("Cmd+Backspace: the text is %q", text)
	}
	send(s, `{"t":"ctrlHeld","on":true}`)
	w.take(t, s.frame())
	var m struct {
		Popups []struct {
			Name string `json:"name"`
			Body []struct {
				Items []struct {
					Key string `json:"key"`
				} `json:"items"`
			} `json:"body"`
		} `json:"popups"`
	}
	if err := json.Unmarshal(w.last["popups"], &m); err != nil {
		t.Fatal(err)
	}
	keys := ""
	for _, p := range m.Popups {
		if p.Name == "menu" {
			for _, it := range p.Body[0].Items {
				keys += it.Key
			}
		}
	}
	if keys != "BFPNAEWUXCVZY/" {
		t.Errorf("the guide lists %q", keys)
	}
}

// The keys that go to other files, or ask a language server, leave the text as the
// only one, and the field in use.
func TestFieldStaysOnItsText(t *testing.T) {
	s, _ := newField(t, "select 1;\nselect 2;\nselect 3;")
	_, tab, _ := s.core.Field().Text()
	for _, keys := range [][]string{
		{"g", "e", "ctrl+o"}, {"ctrl+i"}, {"g", "g"}, {"g", "a"}, {"g", "d"}, {"g", "r"}, {"g", "n"}, {"g", "p"}, {"K"}, {"f2"},
		{"]", "d"}, {"[", "d"}, {"]", "g"}, {"m", "m"}, {":"}, {"ctrl+w"}, {"ctrl+p"}, {"ctrl+b"}, {"ctrl+q"}, {"ctrl+s"}, {"ctrl+`"}, {"?"},
	} {
		for _, k := range keys {
			if code, held := strings.CutPrefix(k, "ctrl+"); held {
				send(s, fmt.Sprintf(`{"t":"key","press":{"code":%q,"mods":["ctrl"]}}`, code))
				continue
			}
			press(s, k)
		}
		press(s, "esc", "esc")
		if text, now, _ := s.core.Field().Text(); now != tab || text != "select 1;\nselect 2;\nselect 3;" || len(inside(s).Desk.All()) != 1 {
			t.Fatalf("%v: the text is %q of %d tabs", keys, text, len(inside(s).Desk.All()))
		}
	}
}
