package browser

import "testing"

func TestOpenMissingCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := Open("https://example.com"); err == nil {
		t.Fatal("expected error when opener is missing")
	}
}

func TestSSHDetection(t *testing.T) {
	for _, k := range []string{"SSH_CONNECTION", "SSH_TTY"} {
		t.Setenv("SSH_CONNECTION", "")
		t.Setenv("SSH_TTY", "")
		if Remote() {
			t.Fatal("not remote")
		}
		t.Setenv(k, "x")
		if !Remote() {
			t.Fatalf("%s must mean remote", k)
		}
	}
}
