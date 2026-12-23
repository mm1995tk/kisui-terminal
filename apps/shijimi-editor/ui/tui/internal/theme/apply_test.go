package theme

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/coretest"
)

func TestApplyThemeChangesColors(t *testing.T) {
	defer Apply(core.DefaultTheme())
	Apply(coretest.DarkPlus())
	dark := CEditorBg
	Apply(coretest.LightPlus())
	if CEditorBg == dark || CEditorBg != coretest.LightPlus().EditorBg {
		t.Fatalf("CEditorBg = %s", CEditorBg)
	}
	if core.DiagColor(1) != coretest.LightPlus().DiagError {
		t.Fatal("diagnostic colors not themed")
	}
	if coretest.ChromaStyle().Name != "light-plus" {
		t.Fatal("syntax style not themed")
	}
}
