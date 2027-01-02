package embedding_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/embedding"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
)

// host is an App that keeps what its field told it.
type host struct {
	asked    int // the last completion that was asked for
	text     string
	explicit bool
	escaped  int
}

func (h *host) FieldComplete(n int, text string, _ int, explicit bool) {
	h.asked, h.text, h.explicit = n, text, explicit
}
func (h *host) FieldEscaped() { h.escaped++ }

// started is a field that begins with text; taken says that something lies over it.
func started(t *testing.T, text string, taken bool) (embedding.Field, *host, opstest.Folder) {
	t.Helper()
	f, h, asked := opstest.Open(t, nil), new(host), field.New("query.sql")
	x := embedding.NewField(&asked, h, f.Desk, f.Files, f.Keys, f.Lang, ops.NewCompletions(f.Desk, f.Keys, new(snippet.State)), taken)
	x.Start(text)
	return x, h, f
}

// key is the key code, which types text.
func key(code rune, text string) keys.Key {
	return keys.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: text, Mod: 0, Repeat: false}
}

func textOf(x embedding.Field) string { text, _, _ := x.Text(); return text }

func TestStartsWithNothingToUndo(t *testing.T) {
	x, _, f := started(t, "a\r\nb", false)
	f.Desk.CurText().Buf.Undo()
	if textOf(x) != "a\nb" || f.Keys.Mode() != editkeys.Normal {
		t.Errorf("%q in mode %v", textOf(x), f.Keys.Mode())
	}
	if x.Start(""); f.Keys.Mode() != editkeys.Insert {
		t.Error("an empty field is not ready to type")
	}
}

func TestSetIsOneStepOfUndo(t *testing.T) {
	x, _, f := started(t, "one\ntwo", false)
	x.Set("three")
	if textOf(x) != "three" {
		t.Fatalf("the text is %q", textOf(x))
	}
	if f.Desk.CurText().Buf.Undo(); textOf(x) != "one\ntwo" {
		t.Errorf("undone to %q", textOf(x))
	}
}

// Typing asks the App, and only the answer to the last question is shown.
func TestTypingAsksTheApp(t *testing.T) {
	x, h, f := started(t, "", false)
	_, _, ver := x.Text()
	f.Desk.CurText().Buf.Insert("s")
	x.Typed(key('s', "s"), ver)
	if h.text != "s" || h.explicit {
		t.Fatalf("asked %+v", h)
	}
	items := []embedding.FieldItem{{Label: "select", Detail: "", Insert: "SELECT"}}
	if x.Offer(h.asked-1, 0, items); f.Lang.Popups().CompletionOpen() {
		t.Error("an answer to an older question is shown")
	}
	if x.Offer(h.asked, 0, items); !f.Lang.Popups().CompletionOpen() {
		t.Error("the answer is not shown")
	}
}

func TestNoListUnderWhatTakesTheKeys(t *testing.T) {
	x, h, f := started(t, "", true)
	x.Ask(true)
	if x.Offer(h.asked, 0, []embedding.FieldItem{{Label: "select", Detail: "", Insert: ""}}); f.Lang.Popups().CompletionOpen() {
		t.Error("the list opens under something that has the keys")
	}
}

// Esc goes to the App only when it has nothing to leave in the field.
func TestEscapeWithNothingToLeave(t *testing.T) {
	esc := key(keys.KeyEscape, "")
	x, h, f := started(t, "", false)
	if x.Key(esc); h.escaped != 0 {
		t.Error("told in insert mode")
	}
	f.Keys.BackToNormal()
	if x.Key(esc); h.escaped != 1 {
		t.Errorf("told %d times in normal mode", h.escaped)
	}
}
