package theme

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

func TestApplyThemeChangesColors(t *testing.T) {
	defer Apply(core.DefaultTheme())
	Apply(core.DefaultTheme())
	dark := CEditorBg
	light := *core.DefaultTheme()
	light.EditorBg, light.DiagError = "#ffffff", "#e51400"
	Apply(&light)
	if CEditorBg == dark || CEditorBg != light.EditorBg {
		t.Fatalf("CEditorBg = %s", CEditorBg)
	}
	if core.StyleColor(core.DiagStyle(core.SeverityError)) != light.DiagError {
		t.Fatal("diagnostic colors not themed")
	}
	if core.CurTheme() != &light { // the token colors follow the theme that is active in core
		t.Fatal("the theme is not active in core")
	}
}
