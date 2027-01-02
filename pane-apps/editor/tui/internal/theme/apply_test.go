package theme_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

func TestApplyThemeChangesColors(t *testing.T) {
	defer theme.Apply(core.DefaultTheme())
	theme.Apply(core.DefaultTheme())
	dark := theme.CEditorBg
	light := *core.DefaultTheme()
	light.EditorBg, light.DiagError = "#ffffff", "#e51400"
	theme.Apply(&light)
	if theme.CEditorBg == dark || theme.CEditorBg != light.EditorBg {
		t.Fatalf("CEditorBg = %s", theme.CEditorBg)
	}
	if core.StyleColor(core.DiagStyle(core.SeverityError)) != light.DiagError {
		t.Fatal("diagnostic colors not themed")
	}
	if core.CurTheme() != &light { // the token colors follow the theme that is active in core
		t.Fatal("the theme is not active in core")
	}
}
