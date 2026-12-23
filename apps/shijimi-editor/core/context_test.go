package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
)

func TestFormatContext(t *testing.T) {
	diags := []lspdata.Diagnostic{
		{
			Range:           lspdata.Range{Start: lspdata.Position{Line: 1, Character: 0}, End: lspdata.Position{Line: 1, Character: 3}},
			Severity:        1,
			Message:         "bad\nmore",
			Source:          "gopls",
			Code:            nil,
			Data:            nil,
			CodeDescription: nil,
		},
		{
			Range:           lspdata.Range{Start: lspdata.Position{Line: 9, Character: 0}, End: lspdata.Position{Line: 9, Character: 0}},
			Severity:        2,
			Message:         "far",
			Source:          "",
			Code:            nil,
			Data:            nil,
			CodeDescription: nil,
		},
	}
	got := newCoreWithText(t, "x\n").formatContext("a.go", 1, 2, "x := 1\ny", diags)
	want := "a.go:2-3\n```\nx := 1\ny\n```\na.go:2: [diag.error()] bad (gopls)\n"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
	if got := newCoreWithText(t, "x\n").formatContext("a.go", 4, 4, "", nil); got != "a.go:5\n" {
		t.Errorf("cursor only: %q", got)
	}
	long := strings.Repeat("l\n", 300)
	if got := newCoreWithText(t, "x\n").formatContext("a.go", 0, 299, long, nil); !strings.Contains(got, "ctx.elided(101)") {
		t.Errorf("not truncated: %q", got[len(got)-60:])
	}
}

func TestSendContextLineSelection(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	a := newCoreAt(dir, f)
	b := a.CurText().Buf
	b.SelectRange(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 2, Col: 0})
	a.SendContext()
	if want := "a.txt:1-2\n```\none\ntwo\n```\n"; a.Ctx == nil || a.Ctx.Text != want {
		t.Errorf("got %+v want %q", a.Ctx, want)
	}
}

func TestSendReviewCommentsRelativeToRoot(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.GitTop = a.Root
	a.Root = filepath.Join(a.GitTop, "sub")
	if got := a.ReviewToRoot("sub/pkg/x.go"); got != "pkg/x.go" {
		t.Errorf("got %q", got)
	}
}
