// Package lspui is what the editor shows of the language servers: the hover
// popup (its Markdown parsed into sections, laid out to a width, scrolled and
// selected, and the pointer that opens it), the completion list, the signature
// help, the lists of places, diagnostics, symbols and code actions to pick
// from, and the roles that semantic tokens give the text. It takes what a
// server answered (core/internal/base/lspdata) and the file shown, drops the
// answers that are stale, and gives back what is left to do as Outcomes; core
// asks the servers and carries the outcomes out (core/lspui.go). The types the
// UIs draw are named in core/api_lspui.go.
package lspui

import "github.com/mm1995tk/shijimi-editor/core/internal/base/style"

// Style is what the hover popup takes from the theme of the editor. A nil
// function leaves what it colors uncolored.
type Style struct {
	// Code colors lines of a code block in the language lang: one style per
	// rune ("" for none), or nil when it cannot.
	Code func(lang string, lines []string) [][]style.Style
	// Diag is the color of a diagnostic of severity sev (as in LSP).
	Diag func(sev int) style.Style
}

// clamp returns v limited to [lo, hi].
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// sevRank is the LSP severity sev, 0 (none given) counted as an error.
func sevRank(s int) int {
	if s == 0 {
		return 1
	}
	return s
}
