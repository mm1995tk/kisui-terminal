package termpanel

import (
	"fmt"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/coretest"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
	"github.com/mm1995tk/shijimi-editor/ui/tui/vt"
)

func TestTerminalDefaultColorsFollowTheme(t *testing.T) {
	defer theme.Apply(core.DefaultTheme())
	for _, th := range []*core.Theme{coretest.DarkPlus(), coretest.LightPlus()} {
		theme.Apply(th)
		bg := theme.HexRGB(th.EditorBg)
		want := fmt.Sprintf("48;2;%d;%d;%d", bg[0], bg[1], bg[2])
		if got := sgrColor(vt.Color(0), false, false); got != want {
			t.Errorf("%s: default bg = %s, want %s", th.Name, got, want)
		}
		if bg == [3]int{} {
			t.Errorf("%s: default bg is black", th.Name)
		}
	}
}
