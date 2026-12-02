package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/acp"
)

// The agent reads and writes files only inside the open folder, symbolic
// links followed.
func TestAgentFilesStayInRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	outside := filepath.Join(base, "outside")
	for _, d := range []string{filepath.Join(root, "sub"), outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for p, body := range map[string]string{
		filepath.Join(root, "in.txt"):    "in\n",
		filepath.Join(outside, "secret"): "secret\n",
	} {
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	// a link to a file outside that does not exist yet
	if err := os.Symlink(filepath.Join(outside, "made"), filepath.Join(root, "dangling")); err != nil {
		t.Fatal(err)
	}
	a := newApp(root, "")

	for _, p := range []string{"in.txt", filepath.Join(root, "in.txt"), "sub/../in.txt"} {
		if got, err := a.agentRead(acp.ReadRequest{Path: p}); err != nil || got != "in\n" {
			t.Errorf("read %q: %q, %v", p, got, err)
		}
	}
	if err := a.agentWrite(acp.WriteRequest{Path: "sub/new/n.txt", Content: "n"}); err != nil {
		t.Errorf("write inside: %v", err)
	}

	for _, p := range []string{
		filepath.Join(outside, "secret"),
		"../outside/secret",
		"link/secret",
	} {
		if got, err := a.agentRead(acp.ReadRequest{Path: p}); err == nil {
			t.Errorf("read %q: allowed, got %q", p, got)
		}
		if err := a.agentWrite(acp.WriteRequest{Path: p, Content: "x"}); err == nil {
			t.Errorf("write %q: allowed", p)
		}
	}
	for _, p := range []string{"link/new.txt", "../outside/new.txt", "link/deeper/new.txt", "dangling", "dangling/x"} {
		if err := a.agentWrite(acp.WriteRequest{Path: p, Content: "x"}); err == nil {
			t.Errorf("write %q: allowed", p)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(outside, "secret")); string(b) != "secret\n" {
		t.Errorf("the file outside changed: %q", b)
	}
	for _, p := range []string{"new.txt", "deeper", "made"} {
		if _, err := os.Stat(filepath.Join(outside, p)); err == nil {
			t.Errorf("%s was made outside", p)
		}
	}
}
