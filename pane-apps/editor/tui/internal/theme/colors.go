// Package theme holds the colors and the styles the terminal UI draws with.
// They follow the active theme: Apply rewrites them when the theme changes.
package theme

// Palette colors. They are variables so Apply can swap them at runtime.
var (
	CEditorBg, CEditorFg, CSideBg, CSideFg, CTabBarBg, CTabInact, CTabInactFg      string
	CAccent, CLineNo, CLineNoCur, CCurLine, CSelection, CMatch, CMatchNow, CBorder string
	CPaletteBg, CListSel, CListSelUnf, CDirty                                      string
	CIndentGuide, CIndentGuideCur                                                  string
)

// Diff colors; set by Apply.
var (
	CAddBg, CDelBg, CAddSign, CDelSign, CHunkFg, CHunkBg, CNoteBg string
	CAddWordBg, CDelWordBg, CModSign, CBarView                    string
)

// The hover box's colors.
var CHoverBg, CHoverFg, CHoverBorder string

// The pointing of an agent (shj point): the band and the bubble's border, and
// the background of the lines.
var CPoint, CPointBg string

// The marks of agents (shj mark): the ◆ and the words of the note row, and
// the background of the note row.
var CMark, CMarkBg string
