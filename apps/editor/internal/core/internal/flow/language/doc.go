// Package language is the language servers in the editor: the connection to them, the
// texts they are kept told of, what is asked of them, and what of their answers is shown
// (internal/core/internal/feature/lspui). It reads the open files (package desk) and sets
// only which servers a tab is open on. It opens no file, runs nothing off the main loop
// and writes no status line: its methods give back what is left to do as Outcomes, which
// state does (Language.did in internal/core/internal/state/language.go).
package language
