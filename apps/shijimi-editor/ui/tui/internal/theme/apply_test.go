package theme

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
)

func TestApplyThemeChangesColors(t *testing.T) {
	defer Apply(core.DefaultTheme)
	Apply(&core.DarkPlus)
	dark := CEditorBg
	Apply(&core.LightPlus)
	if CEditorBg == dark || CEditorBg != core.LightPlus.EditorBg {
		t.Fatalf("CEditorBg = %s", CEditorBg)
	}
	if core.DiagColor(1) != core.LightPlus.DiagError {
		t.Fatal("diagnostic colors not themed")
	}
	if core.ChromaStyle.Name != "light-plus" {
		t.Fatal("syntax style not themed")
	}
}
