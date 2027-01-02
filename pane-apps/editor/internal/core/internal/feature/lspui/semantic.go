package lspui

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
)

// controlKeywords are the keywords VS Code colors as control flow (purple in
// Dark+) rather than as declarations (blue).
var controlKeywords = map[string]bool{
	"if": true, "else": true, "elif": true, "for": true, "while": true, "do": true,
	"switch": true, "case": true, "default": true, "match": true, "return": true,
	"break": true, "continue": true, "goto": true, "select": true, "defer": true,
	"go": true, "fallthrough": true, "range": true, "try": true, "catch": true,
	"finally": true, "throw": true, "yield": true, "await": true, "import": true,
	"from": true, "export": true, "except": true, "raise": true, "with": true,
}

// semanticRole maps a token to a role, or "" to keep the chroma color. Only
// kinds whose color chroma cannot tell are mapped; strings, numbers and
// comments stay as chroma colors them (it knows escapes).
func semanticRole(t lspdata.SemanticToken, text string) string {
	has := func(m string) bool {
		return slices.Contains(t.Modifiers, m)
	}
	switch t.Type {
	case "namespace", "type", "class", "enum", "interface", "struct", "typeParameter":
		return "Type"
	case "parameter", "property":
		return "Name"
	case "variable":
		if has("defaultLibrary") {
			return "" // nil, true, iota: chroma colors them as keywords
		}
		if has("readonly") {
			return "Const"
		}
		return "Name"
	case "enumMember":
		return "Const"
	case "function", "method", "macro":
		return "Function"
	case "keyword":
		if controlKeywords[text] {
			return "Control"
		}
		return "Keyword"
	case "modifier":
		return "Keyword"
	}
	return ""
}

// SemanticRoles turns tokens into per-rune roles of lines. The tokens'
// positions are in UTF-16 code units; they are converted to rune columns here.
// Tokens without a type, outside the text, or spanning lines are skipped.
func SemanticRoles(lines []string, toks []lspdata.SemanticToken) [][]string {
	out := make([][]string, len(lines))
	runes := make([][]rune, len(lines))
	for _, t := range toks {
		if t.Type == "" || t.Length <= 0 || t.Line < 0 || t.Line >= len(lines) {
			continue
		}
		if runes[t.Line] == nil {
			runes[t.Line] = []rune(lines[t.Line])
			out[t.Line] = make([]string, len(runes[t.Line]))
		}
		l := runes[t.Line]
		start := lspdata.FromUTF16(l, t.StartChar)
		end := lspdata.FromUTF16(l, t.StartChar+t.Length)
		if start >= end || end > len(l) {
			continue
		}
		role := semanticRole(t, strings.TrimSpace(string(l[start:end])))
		if role == "" {
			continue
		}
		for i := start; i < end; i++ {
			out[t.Line][i] = role
		}
	}
	return out
}
