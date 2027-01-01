// Package embedding is the editor as an input field of another App (docs/editor/design/gui-screen.md,
// 「欄」): it edits one text that is no file. The App (FieldHost) keeps the text, runs
// it, and knows what can be typed at the cursor; the editor has the keys and the
// screen. Offsets are as the host counts (internal/core/internal/feature/field).
package embedding
