// Package lspui is what the editor shows of the language servers: the hover
// popup (its Markdown parsed into sections, laid out to a width, scrolled and
// selected, and the pointer that opens it), the completion list, the signature
// help, the lists of places, diagnostics, symbols and code actions to pick
// from, and the roles that semantic tokens give the text. It takes what a
// server answered (internal/core/internal/protocol/lspdata) and the file shown, drops the
// answers that are stale, and gives back what is left to do as Outcomes; package
// language asks the servers (internal/core/internal/flow/language) and langserver
// carries the outcomes out (internal/core/internal/ops/langserver). The types the
// UIs draw are named in internal/core/api_lspui.go.
package lspui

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
