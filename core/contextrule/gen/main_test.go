package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The tables in the repository are what this command writes now: after a
// change of blank.tsv, of the limits or of the version of Unicode of the Go
// toolchain, run scripts/build-contextrule.sh and commit what it writes.
func TestTablesAreBuilt(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	blank, err := readBlank(filepath.Join(root, "core/contextrule/blank.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(blank) == 0 {
		t.Fatal("blank.tsv has no character")
	}
	for r := range blank {
		if !allowed(r, nil) {
			t.Errorf("blank.tsv: U+%04X would not be allowed without the line", r)
		}
	}
	files, err := outputs(build(blank))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "core/contextrule/allowed.json"))
	if err != nil {
		t.Fatal(err)
	}
	if want := files["core/contextrule/allowed.json"]; !bytes.Equal(got, want) {
		t.Error("core/contextrule/allowed.json is not what gen writes: run scripts/build-contextrule.sh")
	}
}
