package theme_test

import (
	"regexp"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
)

func TestLookup(t *testing.T) {
	cases := map[string]string{
		"dark-plus":                  "dark-plus",
		"Dark_Plus":                  "dark-plus",
		"github_dark":                "github-dark",
		"github_dark_dimmed":         "github-dark",
		"github_light_high_contrast": "light-plus",
		"light":                      "light-plus",
		"light-plus":                 "light-plus",
	}
	for in, want := range cases {
		th, ok := theme.Lookup(in)
		if !ok || th.Name != want {
			t.Errorf("Lookup(%q) = %v, %v; want %s", in, th, ok, want)
		}
	}
	if _, ok := theme.Lookup("nope"); ok {
		t.Error("unknown theme should not resolve")
	}
}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func TestPaletteResolvesNames(t *testing.T) {
	for _, th := range theme.All {
		p := th.Palette()
		for _, s := range p.Styles() {
			if !hexColor.MatchString(p[s]) {
				t.Errorf("%s: %s = %q, want #rrggbb", th.Name, s, p[s])
			}
		}
	}
	d := theme.DarkPlus.Palette()
	for s, want := range map[style.Style]string{
		style.StyleSyntaxKeyword: "#569cd6",
		style.StyleDiagError:     "#f14c4c",
		style.StyleSelection:     "#264f78",
		style.StyleModeInsert:    "#73c991",
	} {
		if d[s] != want {
			t.Errorf("dark-plus %s = %q, want %q", s, d[s], want)
		}
	}
	// fallbacks: Control -> Keyword, IndentGuide -> LineNo
	g := theme.GithubDark.Palette()
	if g[style.StyleSyntaxControl] != theme.GithubDark.Syntax.Keyword {
		t.Errorf("control fallback = %q", g[style.StyleSyntaxControl])
	}
	if g[style.StyleIndent] != "#30363d" {
		t.Errorf("indent = %q", g[style.StyleIndent])
	}
}

func TestPaletteFallbacks(t *testing.T) {
	sparse := theme.Theme{
		LineNo: "#abcdef",
		Syntax: theme.SyntaxColors{
			Keyword:   "#123456",
			Text:      "",
			Comment:   "",
			Preproc:   "",
			Namespace: "",
			Type:      "",
			Name:      "",
			Function:  "",
			Const:     "",
			String:    "",
			Escape:    "",
			Number:    "",
			Control:   "",
		},
		DiagInfo:       "#654321",
		Name:           "",
		EditorBg:       "",
		EditorFg:       "",
		SideBg:         "",
		SideFg:         "",
		TabBarBg:       "",
		TabInact:       "",
		TabInactFg:     "",
		Accent:         "",
		LineNoCur:      "",
		CurLine:        "",
		Selection:      "",
		Match:          "",
		MatchNow:       "",
		Border:         "",
		PaletteBg:      "",
		ListSel:        "",
		ListSelUnf:     "",
		Dirty:          "",
		Error:          "",
		IndentGuide:    "",
		IndentGuideCur: "",
		Strong:         "",
		SubSel:         "",
		SideTitle:      "",
		Dim:            "",
		Heading:        "",
		PanelTitle:     "",
		PanelCmd:       "",
		PaletteHi:      "",
		AccentFg:       "",
		StatusErrBg:    "",
		Cursor:         "",
		CursorFg:       "",
		ModeNormal:     "",
		ModeInsert:     "",
		ModeSelect:     "",
		GitAdded:       "",
		GitDeleted:     "",
		Renamed:        "",
		DiagError:      "",
		DiagWarn:       "",
		HoverCodeBg:    "",
		HoverInline:    "",
		HoverHead:      "",
		HoverRule:      "",
		AddBg:          "",
		DelBg:          "",
		AddSign:        "",
		DelSign:        "",
		HunkFg:         "",
		HunkBg:         "",
		NoteBg:         "",
		AddWordBg:      "",
		DelWordBg:      "",
		ModSign:        "",
		BarView:        "",
		Point:          "",
		PointBg:        "",
		Mark:           "",
		MarkBg:         "",
		Icons:          nil,
	}
	p := sparse.Palette()
	if p[style.StyleIndent] != "#abcdef" {
		t.Errorf("indent fallback = %q, want LineNo", p[style.StyleIndent])
	}
	if p[style.StyleSyntaxControl] != "#123456" {
		t.Errorf("control fallback = %q, want Keyword", p[style.StyleSyntaxControl])
	}
	if p[style.StyleDiagHint] != "#654321" {
		t.Errorf("hint = %q, want DiagInfo", p[style.StyleDiagHint])
	}
}
