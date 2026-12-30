package lspui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
)

// Token positions are UTF-16; the roles are per rune.
func TestSemanticRolesSurrogatePair(t *testing.T) {
	// UTF-16: a=0, 😀=1-2, b=3, c=4
	got := SemanticRoles([]string{"a😀bc"}, []lspdata.SemanticToken{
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
	got := SemanticRoles([]string{"あいう := 1"}, []lspdata.SemanticToken{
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

func TestSemanticRole(t *testing.T) {
	cases := []struct {
		tok  lspdata.SemanticToken
		text string
		want string
	}{
		{tok: lspdata.SemanticToken{
			Type:      "struct",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "S", want: "Type"},
		{tok: lspdata.SemanticToken{
			Type:      "keyword",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "return", want: "Control"},
		{tok: lspdata.SemanticToken{
			Type:      "keyword",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "func", want: "Keyword"},
		{tok: lspdata.SemanticToken{
			Type:      "variable",
			Modifiers: []string{"readonly"},
			Line:      0,
			StartChar: 0,
			Length:    0,
		}, text: "x", want: "Const"},
		{tok: lspdata.SemanticToken{
			Type:      "variable",
			Modifiers: []string{"readonly", "defaultLibrary"},
			Line:      0,
			StartChar: 0,
			Length:    0,
		}, text: "nil", want: ""},
		{tok: lspdata.SemanticToken{
			Type:      "string",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "x", want: ""},
		{tok: lspdata.SemanticToken{
			Type:      "method",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "M", want: "Function"},
	}
	for _, c := range cases {
		if got := semanticRole(c.tok, c.text); got != c.want {
			t.Errorf("%v %q = %q, want %q", c.tok, c.text, got, c.want)
		}
	}
}
