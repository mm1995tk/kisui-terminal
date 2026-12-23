package core

import "testing"

func TestTypingWithoutLanguageServerIsSilent(t *testing.T) {
	a := newCoreWithText(t, "")
	a.Focus = FocusEditor
	pressKeys(a, "i", "a", "b", "c")
	if got := a.CurText().Buf.Text(); got != "abc" {
		t.Fatalf("text = %q, want %q", got, "abc")
	}
	if a.Status.Err {
		t.Fatalf("typing reported an error: %q", a.Status.Msg)
	}
}
