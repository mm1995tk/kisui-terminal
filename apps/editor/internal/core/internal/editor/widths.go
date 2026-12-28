package editor

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"

// NarrowAmbiguous has the characters of ambiguous width (→, …, ●, ※) measured as
// one cell in every locale; a UI that draws them so calls it before anything is
// measured.
func NarrowAmbiguous() { buffer.NarrowAmbiguous() }
