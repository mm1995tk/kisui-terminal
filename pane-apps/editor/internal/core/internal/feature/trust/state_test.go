package trust_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

var opts = settings.Options{DirSuffix: "", Sections: nil, NoProject: false}

// opened is the state of a new folder that is not trusted; with project, it has
// project settings.
func opened(t *testing.T, project bool) (s *trust.State, root string) {
	t.Helper()
	untrusted(t)
	root = t.TempDir()
	if project {
		addProject(t, root)
	}
	st := trust.Open(opts, root)
	t.Cleanup(func() { extcmd.Restrict(root, extcmd.Off) })
	return &st, root
}

func addProject(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, ".shijimi-editor")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func press(s *trust.State, root string, keys ...string) []trust.Outcome {
	var out []trust.Outcome
	for _, k := range keys {
		out = append(out, s.Key(opts, root, k)...)
	}
	return out
}

func same(t *testing.T, got []trust.Outcome, want ...trust.Outcome) {
	t.Helper()
	// %+v writes the text of the messages, whose values cannot be compared
	if got, want := fmt.Sprintf("%T %+v", got, got), fmt.Sprintf("%T %+v", want, want); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// is checks restricted mode and how the folder's git runs, which go together.
func is(t *testing.T, s *trust.State, root string, restricted bool, mode extcmd.Mode) {
	t.Helper()
	if s.Restricted() != restricted || extcmd.ModeAt(root) != mode {
		t.Errorf("restricted = %v, git mode = %v; want %v, %v", s.Restricted(), extcmd.ModeAt(root), restricted, mode)
	}
	if s.StatusMark().IsZero() == restricted {
		t.Errorf("restricted = %v, mark = %v", restricted, s.StatusMark())
	}
}

func TestOpen(t *testing.T) {
	s, root := opened(t, false)
	is(t, s, root, false, extcmd.Guard)
	s.AskIfRestricted()
	if s.Ask() != nil {
		t.Error("asked with nothing to restrict")
	}

	s, root = opened(t, true)
	is(t, s, root, true, extcmd.Full)
	s.AskIfRestricted()
	if s.Ask() == nil || s.Ask().Reason != trust.OnOpen {
		t.Errorf("question = %+v", s.Ask())
	}

	if err := trust.Add(opts, root); err != nil {
		t.Fatal(err)
	}
	again := trust.Open(opts, root)
	is(t, &again, root, false, extcmd.Off)
}

func TestKeysMoveTheChoice(t *testing.T) {
	s, root := opened(t, true)
	s.AskIfRestricted()
	for _, c := range []struct {
		key  string
		want int
	}{
		{key: "j", want: trust.ChoiceThis},
		{key: "tab", want: trust.ChoiceParent},
		{key: "down", want: trust.ChoiceNot},
		{key: "ctrl+j", want: trust.ChoiceThis},
		{key: "k", want: trust.ChoiceNot},
		{key: "x", want: trust.ChoiceNot},
		{key: "up", want: trust.ChoiceParent},
	} {
		if same(t, press(s, root, c.key)); s.Ask().Sel != c.want {
			t.Errorf("%s: row %d, want %d", c.key, s.Ask().Sel, c.want)
		}
	}
}

func TestTrustTheFolderOrItsParent(t *testing.T) {
	for _, c := range []struct {
		keys   []string
		parent bool
	}{
		{keys: []string{"j", "enter"}, parent: false},
		{keys: []string{"k", "enter"}, parent: true},
	} {
		s, root := opened(t, true)
		s.AskIfRestricted()
		dir := root
		if c.parent {
			dir = filepath.Dir(root)
		}
		same(t, press(s, root, c.keys...), trust.Trusted{Dir: dir, Err: nil}, trust.FetchPR{})
		is(t, s, root, false, extcmd.Off)
		if s.Ask() != nil || !trust.IsTrusted(opts, dir) || trust.IsTrusted(opts, filepath.Dir(root)) != c.parent {
			t.Errorf("%v: question = %+v, trusted = %v, its parent = %v", c.keys, s.Ask(), trust.IsTrusted(opts, dir), trust.IsTrusted(opts, filepath.Dir(root)))
		}
	}
}

// An answer that cannot be kept still holds while the editor runs.
func TestTrustThatCannotBeKept(t *testing.T) {
	s, root := opened(t, true)
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", file) // no folder can be made in it
	s.AskIfRestricted()
	outs := press(s, root, "j", "enter")
	if len(outs) != 2 {
		t.Fatalf("got %#v", outs)
	}
	var key *msg.Error
	if o, ok := outs[0].(trust.Trusted); !ok || !errors.As(o.Err, &key) || !dicttest.Is(key.Msg, dict.Dict.TrustErrorSave) {
		t.Errorf("got %#v", outs[0])
	}
	is(t, s, root, false, extcmd.Off)
}

// Don't trust: the question of a folder that opened restricted leaves it so,
// and the one of :trust puts the folder in restricted mode.
func TestDontTrust(t *testing.T) {
	for _, no := range [][]string{{"esc"}, {"ctrl+c"}, {"enter"}} {
		s, root := opened(t, true)
		s.AskIfRestricted()
		same(t, press(s, root, no...))
		is(t, s, root, true, extcmd.Full)

		s, root = opened(t, false)
		same(t, s.Command(opts, root))
		if s.Ask() == nil || s.Ask().Reason != trust.OnCommand {
			t.Fatalf("question = %+v", s.Ask())
		}
		same(t, press(s, root, no...), trust.Restricted{})
		is(t, s, root, true, extcmd.Full)
		if s.Ask() != nil || trust.IsTrusted(opts, root) {
			t.Errorf("%v: question = %+v, trusted = %v", no, s.Ask(), trust.IsTrusted(opts, root))
		}
	}
}

func TestCommandInATrustedFolder(t *testing.T) {
	s, root := opened(t, false)
	if err := trust.Add(opts, root); err != nil {
		t.Fatal(err)
	}
	same(t, s.Command(opts, root), trust.Notice{Msg: msg.T1(dict.Dict.TrustAlready, root)})
	if s.Ask() != nil {
		t.Error("asked")
	}
}

// The question before a pull request is fetched: not trusted, the folder stays
// as it is, and it is not asked again until the folder is trusted.
func TestAskForPR(t *testing.T) {
	s, root := opened(t, false)
	s.AskForPR()
	same(t, press(s, root, "enter"), trust.OpenPR{}) // right away: Don't trust is picked at first
	is(t, s, root, false, extcmd.Guard)

	s, root = opened(t, false)
	if !s.AsksForPR(root) {
		t.Fatal("would fetch without asking")
	}
	s.AskForPR()
	if s.Ask().Reason != trust.OnPR {
		t.Errorf("question = %+v", s.Ask())
	}
	same(t, press(s, root, "esc"), trust.OpenPR{})
	is(t, s, root, false, extcmd.Guard)
	if s.AsksForPR(root) || !trust.GitRestricted(root) {
		t.Errorf("asks again = %v, git restricted = %v", s.AsksForPR(root), trust.GitRestricted(root))
	}

	s.Command(opts, root)
	s.AskForPR() // one question at a time: the pull request waits for this one
	if s.Ask().Reason != trust.OnCommand {
		t.Errorf("question = %+v", s.Ask())
	}
	same(t, press(s, root, "j", "enter"), trust.Trusted{Dir: root, Err: nil}, trust.OpenPR{})
	if s.AsksForPR(root) || trust.GitRestricted(root) {
		t.Error("still restricted after Trust")
	}
}

// Don't trust to :trust, with a pull request waiting: restricted mode first,
// then the pull request.
func TestDontTrustWithAPRWaiting(t *testing.T) {
	s, root := opened(t, false)
	s.Command(opts, root)
	s.AskForPR()
	same(t, press(s, root, "esc"), trust.Restricted{}, trust.OpenPR{})
	is(t, s, root, true, extcmd.Full)
}

func TestRestrictIfNeeded(t *testing.T) {
	for _, single := range []bool{false, true} {
		s, root := opened(t, false)
		s.RestrictIfNeeded(root, single)
		is(t, s, root, false, extcmd.Guard)
		addProject(t, root)
		s.RestrictIfNeeded(root, single)
		is(t, s, root, true, extcmd.Full)
		if (s.Ask() == nil) != single {
			t.Errorf("single = %v: question = %+v", single, s.Ask())
		}

		// not in a folder that is trusted
		s, root = opened(t, false)
		extcmd.Restrict(root, extcmd.Off)
		addProject(t, root)
		s.RestrictIfNeeded(root, single)
		is(t, s, root, false, extcmd.Off)
	}
}

// The question names the folder and its parent, and the answers are in order.
func TestQuestion(t *testing.T) {
	s, root := opened(t, true)
	s.AskIfRestricted()
	q := s.Question(root)
	if len(q.Choices) != trust.NumChoices || q.Sel != trust.ChoiceNot {
		t.Fatalf("choices = %d, sel = %d", len(q.Choices), q.Sel)
	}
	if got := q.Lines[0]; got.Text.String() != root || !got.Note {
		t.Fatalf("path = %+v", got)
	}
	if got := q.Choices[trust.ChoiceParent].String(); !strings.Contains(got, filepath.Dir(root)) {
		t.Fatalf("parent = %q", got)
	}
}
