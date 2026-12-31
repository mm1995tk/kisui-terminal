package trust

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

var opts = settings.Options{DirSuffix: "", Sections: nil, NoProject: false}

// opened is the state of a new folder that is not trusted; with project, it has
// project settings.
func opened(t *testing.T, project bool) (s *State, root string) {
	t.Helper()
	untrusted(t)
	root = t.TempDir()
	if project {
		addProject(t, root)
	}
	st := Open(opts, root)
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

func press(s *State, root string, keys ...string) []Outcome {
	var out []Outcome
	for _, k := range keys {
		out = append(out, s.Key(opts, root, k)...)
	}
	return out
}

func same(t *testing.T, got []Outcome, want ...Outcome) {
	t.Helper()
	// %+v writes the text of the messages, whose values cannot be compared
	if got, want := fmt.Sprintf("%T %+v", got, got), fmt.Sprintf("%T %+v", want, want); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// is checks restricted mode and how the folder's git runs, which go together.
func is(t *testing.T, s *State, root string, restricted bool, mode extcmd.Mode) {
	t.Helper()
	if s.restricted != restricted || extcmd.ModeAt(root) != mode {
		t.Errorf("restricted = %v, git mode = %v; want %v, %v", s.restricted, extcmd.ModeAt(root), restricted, mode)
	}
	if s.StatusMark().IsZero() == restricted {
		t.Errorf("restricted = %v, mark = %v", restricted, s.StatusMark())
	}
}

func TestOpen(t *testing.T) {
	s, root := opened(t, false)
	is(t, s, root, false, extcmd.Guard)
	s.AskIfRestricted()
	if s.question != nil {
		t.Error("asked with nothing to restrict")
	}

	s, root = opened(t, true)
	is(t, s, root, true, extcmd.Full)
	s.AskIfRestricted()
	if s.question == nil || s.question.Reason != OnOpen {
		t.Errorf("question = %+v", s.question)
	}

	if err := Add(opts, root); err != nil {
		t.Fatal(err)
	}
	again := Open(opts, root)
	is(t, &again, root, false, extcmd.Off)
}

func TestKeysMoveTheChoice(t *testing.T) {
	s, root := opened(t, true)
	s.AskIfRestricted()
	for _, c := range []struct {
		key  string
		want int
	}{
		{key: "j", want: ChoiceThis},
		{key: "tab", want: ChoiceParent},
		{key: "down", want: ChoiceNot},
		{key: "ctrl+j", want: ChoiceThis},
		{key: "k", want: ChoiceNot},
		{key: "x", want: ChoiceNot},
		{key: "up", want: ChoiceParent},
	} {
		if same(t, press(s, root, c.key)); s.question.Sel != c.want {
			t.Errorf("%s: row %d, want %d", c.key, s.question.Sel, c.want)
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
		same(t, press(s, root, c.keys...), Trusted{Dir: dir, Err: nil}, FetchPR{})
		is(t, s, root, false, extcmd.Off)
		if s.question != nil || !IsTrusted(opts, dir) || IsTrusted(opts, filepath.Dir(root)) != c.parent {
			t.Errorf("%v: question = %+v, trusted = %v", c.keys, s.question, trustedFolders(opts))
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
	if o, ok := outs[0].(Trusted); !ok || !errors.As(o.Err, &key) || !dicttest.Is(key.Msg, dict.Dict.TrustErrorSave) {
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
		if s.question == nil || s.question.Reason != OnCommand {
			t.Fatalf("question = %+v", s.question)
		}
		same(t, press(s, root, no...), Restricted{})
		is(t, s, root, true, extcmd.Full)
		if s.question != nil || IsTrusted(opts, root) {
			t.Errorf("%v: question = %+v, trusted = %v", no, s.question, IsTrusted(opts, root))
		}
	}
}

func TestCommandInATrustedFolder(t *testing.T) {
	s, root := opened(t, false)
	if err := Add(opts, root); err != nil {
		t.Fatal(err)
	}
	same(t, s.Command(opts, root), Notice{Msg: msg.T1(dict.Dict.TrustAlready, root)})
	if s.question != nil {
		t.Error("asked")
	}
}

// The question before a pull request is fetched: not trusted, the folder stays
// as it is, and it is not asked again until the folder is trusted.
func TestAskForPR(t *testing.T) {
	s, root := opened(t, false)
	s.AskForPR()
	same(t, press(s, root, "enter"), OpenPR{}) // right away: Don't trust is picked at first
	is(t, s, root, false, extcmd.Guard)

	s, root = opened(t, false)
	if !s.AsksForPR(root) {
		t.Fatal("would fetch without asking")
	}
	s.AskForPR()
	if s.question.Reason != OnPR {
		t.Errorf("question = %+v", s.question)
	}
	same(t, press(s, root, "esc"), OpenPR{})
	is(t, s, root, false, extcmd.Guard)
	if s.AsksForPR(root) || !GitRestricted(root) {
		t.Errorf("asks again = %v, git restricted = %v", s.AsksForPR(root), GitRestricted(root))
	}

	s.Command(opts, root)
	s.AskForPR() // one question at a time: the pull request waits for this one
	if s.question.Reason != OnCommand {
		t.Errorf("question = %+v", s.question)
	}
	same(t, press(s, root, "j", "enter"), Trusted{Dir: root, Err: nil}, OpenPR{})
	if s.AsksForPR(root) || GitRestricted(root) {
		t.Error("still restricted after Trust")
	}
}

// Don't trust to :trust, with a pull request waiting: restricted mode first,
// then the pull request.
func TestDontTrustWithAPRWaiting(t *testing.T) {
	s, root := opened(t, false)
	s.Command(opts, root)
	s.AskForPR()
	same(t, press(s, root, "esc"), Restricted{}, OpenPR{})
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
		if (s.question == nil) != single {
			t.Errorf("single = %v: question = %+v", single, s.question)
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
	if len(q.Choices) != NumChoices || q.Sel != ChoiceNot {
		t.Fatalf("choices = %d, sel = %d", len(q.Choices), q.Sel)
	}
	if got := q.Lines[0]; got.Text.String() != root || !got.Note {
		t.Fatalf("path = %+v", got)
	}
	if got := q.Choices[ChoiceParent].String(); !strings.Contains(got, filepath.Dir(root)) {
		t.Fatalf("parent = %q", got)
	}
}
