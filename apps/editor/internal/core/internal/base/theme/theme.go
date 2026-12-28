// Package theme is the colors of the editor: the built-in themes, which one is
// active, and what is worked out from the active one (the token colors of the
// syntax highlighter, the color of each name of style.Style and the name of
// each syntax color).
package theme

import (
	"maps"
	"sort"
	"strings"
)

// SyntaxColors are the token colors a theme provides.
type SyntaxColors struct {
	Text, Comment, Preproc, Keyword, Namespace, Type, Name, Function string
	Const, String, Escape, Number                                    string
	Control                                                          string // if, return, ... (semantic tokens); "" = Keyword
}

// Theme is a complete color scheme for the UI and syntax highlighting.
type Theme struct {
	Name string

	EditorBg, EditorFg, SideBg, SideFg, TabBarBg, TabInact, TabInactFg     string
	Accent, LineNo, LineNoCur, CurLine, Selection, Match, MatchNow, Border string
	PaletteBg, ListSel, ListSelUnf, Dirty, Error                           string
	IndentGuide                                                            string // editor indent guides; "" = LineNo
	IndentGuideCur                                                         string // the guide of the block of the cursor; "" = LineNo

	Strong      string // text on selections and active tabs
	SubSel      string // secondary text on a selected list row
	SideTitle   string
	Dim         string
	Heading     string
	PanelTitle  string
	PanelCmd    string
	PaletteHi   string
	AccentFg    string // text on the status bar
	StatusErrBg string
	Cursor      string
	CursorFg    string // text under the cursor / inside mode badges

	ModeNormal, ModeInsert, ModeSelect string
	GitAdded, GitDeleted, Renamed      string
	DiagError, DiagWarn, DiagInfo      string

	HoverCodeBg, HoverInline, HoverHead, HoverRule string

	AddBg, DelBg, AddSign, DelSign, HunkFg, HunkBg, NoteBg string
	// diff mode: changed parts of a line, rewrites on the change bar, and the
	// part of the bar that is on screen
	AddWordBg, DelWordBg, ModSign, BarView string
	// the lines an agent points at (shj point): the band before the line
	// numbers and the bubble's border, and the background of the lines
	Point, PointBg string
	// the marks of agents (shj mark): the ◆ before the line numbers and the
	// words of the note row, and the background of the note row
	Mark, MarkBg string

	Syntax SyntaxColors

	// Icons overrides file tree icons by icon kind. Kinds not listed keep the
	// default icon.
	Icons map[string]IconOverride
}

// IconOverride replaces parts of an icon of the file tree. Empty fields keep
// the default.
type IconOverride struct {
	Glyph, Color string
}

// All is the built-in themes.
var All = []*Theme{&DarkPlus, &GithubDark, &LightPlus}

// Default is the theme used when no theme (or an unknown one) is configured.
func Default() *Theme { return &GithubDark }

// aliases maps other names (notably Helix theme names) to built-ins.
var aliases = map[string]string{
	"dark":         "dark-plus",
	"vscode":       "dark-plus",
	"github":       "github-dark",
	"github-light": "light-plus",
	"light":        "light-plus",
	"default":      "github-dark",
}

// Names lists the built-in theme names, sorted.
func Names() []string {
	names := make([]string, 0, len(All))
	for _, t := range All {
		names = append(names, t.Name)
	}
	sort.Strings(names)
	return names
}

// Lookup finds a theme by name. Names are case-insensitive and `_` equals
// `-`. Helix variants such as "github_dark_dimmed" resolve to the built-in
// whose name (or alias) is the longest prefix.
func Lookup(name string) (*Theme, bool) {
	n := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), "_", "-")
	keys := map[string]string{}
	for _, t := range All {
		keys[t.Name] = t.Name
	}
	maps.Copy(keys, aliases)
	best := ""
	for k := range keys {
		if (n == k || strings.HasPrefix(n, k+"-")) && len(k) > len(best) {
			best = k
		}
	}
	for _, t := range All {
		if best != "" && t.Name == keys[best] {
			return t, true
		}
	}
	return nil, false
}

// OrDefault is the theme called name, or the default one.
func OrDefault(name string) *Theme {
	if t, ok := Lookup(name); ok {
		return t
	}
	return Default()
}
