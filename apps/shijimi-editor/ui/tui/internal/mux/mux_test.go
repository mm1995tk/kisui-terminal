package mux

import (
	"os"
	"testing"
)

func TestCmuxSplitCommand(t *testing.T) {
	got := cmuxCommand("/r s", []string{"SHIJIMI_SOCKET=/s", "A=b'c"}, "/bin/zsh")
	want := `cd '/r s' && exec env 'SHIJIMI_SOCKET=/s' 'A=b'\''c' '/bin/zsh'`
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestCmuxSplitFallsBackToRef(t *testing.T) {
	cmuxBackend2 := Cmux{Call: func(args ...string) ([]byte, error) { return []byte(`{"surface_ref":"surface:7"}`), nil }, EditorPane: "", Workspace: ""}
	b := &cmuxBackend2
	if id, err := b.Split("/r", nil); err != nil || id != "surface:7" {
		t.Fatalf("%q %v", id, err)
	}
}

func TestCmuxBadReply(t *testing.T) {
	cmuxBackend2 := Cmux{Call: func(args ...string) ([]byte, error) { return []byte("OK\n"), nil }, EditorPane: "", Workspace: ""}
	b := &cmuxBackend2
	if _, err := b.Split("/r", nil); err == nil {
		t.Fatal("a reply without a surface id must fail")
	}
	if b.Alive("S2") {
		t.Fatal("an unreadable list has no live pane")
	}
	cmuxBackend3 := Cmux{EditorPane: "", Workspace: "", Call: nil}
	if err := cmuxBackend3.Hide(); err == nil {
		t.Fatal("hide needs the editor's surface")
	}
}

func TestSystemParent(t *testing.T) {
	ppid, comm, ok := systemParent(os.Getpid())
	if !ok || ppid != os.Getppid() || comm == "" {
		t.Fatalf("ppid=%d comm=%q ok=%v", ppid, comm, ok)
	}
}

func TestMuxKindOf(t *testing.T) {
	for comm, want := range map[string]string{"herdr": "herdr", "tmux: server": "tmux", "/usr/bin/zellij": "zellij", "cmux": "cmux", "zsh": ""} {
		if got := muxKindOf(comm); got != want {
			t.Errorf("KindOf(%q) = %q, want %q", comm, got, want)
		}
	}
}

func TestZellijBadReply(t *testing.T) {
	zellijBackend2 := Zellij{Call: func(args ...string) ([]byte, error) { return []byte("ok\n"), nil }, EditorPane: ""}
	b := &zellijBackend2
	if _, err := b.Split("/r", nil); err == nil {
		t.Fatal("a reply without a pane id must fail")
	}
	if b.Alive("terminal_2") {
		t.Fatal("an unreadable list has no live pane")
	}
}

func TestZellijPaneName(t *testing.T) {
	for in, want := range map[string]string{"3": "terminal_3", "terminal_4": "terminal_4"} {
		if got := zellijPaneName(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
