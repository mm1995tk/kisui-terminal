package main_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	blankFile   = "app/core/contextrule/blank.tsv"
	allowedFile = "app/core/contextrule/allowed.json"
)

// generate runs the command, built as gen, with the text of blank.tsv, and
// gives the allowed.json it writes.
func generate(t *testing.T, gen string, blank []byte) []byte {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{filepath.Dir(blankFile), "app/desktop/src/features/workspace_context", "app/desktop/native/src"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, blankFile), blank, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(gen)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gen: %v\n%s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(root, allowedFile))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The tables in the repository are what this command writes now: after a
// change of blank.tsv, of the limits or of the version of Unicode of the Go
// toolchain, run scripts/build-contextrule.sh and commit what it writes.
func TestTablesAreBuilt(t *testing.T) {
	gen := filepath.Join(t.TempDir(), "gen")
	if out, err := exec.Command("go", "build", "-o", gen, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	root := filepath.Join("..", "..", "..", "..")
	blank, err := os.ReadFile(filepath.Join(root, blankFile))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, allowedFile))
	if err != nil {
		t.Fatal(err)
	}
	if want := generate(t, gen, blank); !bytes.Equal(got, want) {
		t.Error("app/core/contextrule/allowed.json is not what gen writes: run scripts/build-contextrule.sh")
	}

	// Every line of blank.tsv takes a character away.
	var without struct {
		Allowed []string `json:"allowed"`
	}
	if err := json.Unmarshal(generate(t, gen, nil), &without); err != nil {
		t.Fatal(err)
	}
	n := 0
	for line := range strings.Lines(string(blank)) {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		n++
		code, _, _ := strings.Cut(line, "\t")
		if !holds(t, without.Allowed, code) {
			t.Errorf("blank.tsv: U+%s would not be allowed without the line", code)
		}
	}
	if n == 0 {
		t.Fatal("blank.tsv has no character")
	}
}

// holds reports whether one of the ranges ("LO-HI" in hex) has the code point
// code (in hex).
func holds(t *testing.T, ranges []string, code string) bool {
	t.Helper()
	var r int
	if _, err := fmt.Sscanf(code, "%x", &r); err != nil {
		t.Fatalf("%q: %v", code, err)
	}
	for _, s := range ranges {
		var lo, hi int
		if _, err := fmt.Sscanf(s, "%x-%x", &lo, &hi); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		if lo <= r && r <= hi {
			return true
		}
	}
	return false
}
