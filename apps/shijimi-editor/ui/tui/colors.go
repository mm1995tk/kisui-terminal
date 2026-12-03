package tui

// Palette colors. They are variables so applyTheme can swap them at runtime;
// see theme.go.
var (
	cEditorBg, cEditorFg, cSideBg, cSideFg, cTabBarBg, cTabInact, cTabInactFg string
	cAccent, cLineNo, cLineNoCur, cCurLine, cSelection, cMatch, cBorder       string
	cPaletteBg, cListSel, cListSelUnf, cDirty, cError                         string
	cIndentGuide                                                              string
)

// Diff colors; set by applyTheme.
var (
	cAddBg, cDelBg, cAddSign, cDelSign, cHunkFg, cHunkBg, cNoteBg string
	cAddWordBg, cDelWordBg, cModSign, cBarView                    string
)

// The hover box's colors.
var cHoverBg, cHoverFg, cHoverBorder, cHoverRule string

// The pointing of an agent (shj point): the band and the bubble's border, and
// the background of the lines.
var cPoint, cPointBg string

// The marks of agents (shj mark): the ◆ and the words of the note row, and
// the background of the note row.
var cMark, cMarkBg string
