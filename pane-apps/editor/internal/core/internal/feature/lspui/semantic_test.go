package lspui_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
)

// Token positions are UTF-16; the roles are per rune.
func TestSemanticRolesSurrogatePair(t *testing.T) {
	// UTF-16: a=0, 😀=1-2, b=3, c=4
	got := lspui.SemanticRoles([]string{"a😀bc"}, []lspdata.SemanticToken{
		{
			Line:      0,
			StartChar: 3,
			Length:    2,
			Type:      "function",
			Modifiers: nil,
		},
	})
	want := []string{"", "", "Function", "Function"}
	for i, w := range want {
		if got[0][i] != w {
			t.Fatalf("roles %q, want %q", got[0], want)
		}
	}
}

func TestSemanticRolesJapanese(t *testing.T) {
	got := lspui.SemanticRoles([]string{"あいう := 1"}, []lspdata.SemanticToken{
		{
			Line:      0,
			StartChar: 0,
			Length:    3,
			Type:      "variable",
			Modifiers: nil,
		},
	})
	if got[0][0] != "Name" || got[0][2] != "Name" || got[0][3] != "" {
		t.Fatalf("%q", got[0])
	}
}

func TestSemanticRoleOfAToken(t *testing.T) {
	for _, c := range []struct {
		kind      string
		modifiers []string
		text      string
		want      string
	}{
		{kind: "struct", modifiers: nil, text: "S", want: "Type"},
		{kind: "keyword", modifiers: nil, text: "return", want: "Control"},
		{kind: "keyword", modifiers: nil, text: "func", want: "Keyword"},
		{kind: "variable", modifiers: []string{"readonly"}, text: "x", want: "Const"},
		{kind: "variable", modifiers: []string{"readonly", "defaultLibrary"}, text: "nil", want: ""},
		{kind: "string", modifiers: nil, text: "x", want: ""},
		{kind: "method", modifiers: nil, text: "M", want: "Function"},
	} {
		got := lspui.SemanticRoles([]string{c.text}, []lspdata.SemanticToken{
			{Line: 0, StartChar: 0, Length: len(c.text), Type: c.kind, Modifiers: c.modifiers},
		})
		if want := slices.Repeat([]string{c.want}, len(c.text)); !slices.Equal(got[0], want) {
			t.Errorf("%s %v %q = %q, want %q", c.kind, c.modifiers, c.text, got[0], want)
		}
	}
}
