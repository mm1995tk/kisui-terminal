package theme

import (
	"fmt"
	"math"
)

// GuideColor is the color of an indent guide drawn on bg. On the editor
// background it is the theme's guide color; on any other background (the
// green of an added line, the red of a deleted one, the cursor line) it is
// the color that stands out from bg as much as the guide does from the editor
// background, so the guide does not sink into a colored line.
func GuideColor(bg string) string { return guideOn(CIndentGuide, bg) }

// BrightGuideColor is GuideColor for the guide of the block of the cursor.
func BrightGuideColor(bg string) string { return guideOn(CIndentGuideCur, bg) }

// guideOn is guide, a color meant for the editor background, moved to bg.
func guideOn(guide, bg string) string {
	if bg == CEditorBg || bg == "" {
		return guide
	}
	e, f, g := HexRGB(CEditorBg), HexRGB(CEditorFg), HexRGB(guide)
	span, off := 0, 0
	for i := range 3 {
		span += f[i] - e[i]
		off += g[i] - e[i]
	}
	if span == 0 {
		return guide
	}
	t := float64(off) / float64(span) // how far the guide is from the background towards the text
	b := HexRGB(bg)
	var c [3]int
	for i := range 3 {
		c[i] = min(255, max(0, b[i]+int(math.Round(t*float64(f[i]-b[i])))))
	}
	return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
}
