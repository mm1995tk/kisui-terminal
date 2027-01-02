package theme_test

import (
	"testing"

	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
)

// Activate changes everything that is worked out from the theme at once: Gen,
// the token colors, the colors of the names and the names of the colors.
func TestActivate(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })
	for _, th := range []*theme.Theme{&theme.DarkPlus, &theme.LightPlus, &theme.LightPlus} { // the last again: Gen still changes
		was := theme.Gen()
		theme.Activate(th)
		if theme.Current() != th || theme.Gen() == was {
			t.Fatalf("%s: current %s, gen %d after %d", th.Name, theme.Current().Name, theme.Gen(), was)
		}
		if got := theme.Chroma().Name; got != th.Name {
			t.Errorf("%s: the token colors are those of %q", th.Name, got)
		}
		if got := theme.Chroma().Get(chroma.LiteralString).Colour.String(); got != th.Syntax.String {
			t.Errorf("%s: token color of a string = %q, want %q", th.Name, got, th.Syntax.String)
		}
		if got := theme.Color(style.StyleDiagError); got != th.DiagError {
			t.Errorf("%s: color of an error = %q, want %q", th.Name, got, th.DiagError)
		}
		if got := theme.SyntaxStyle(th.Syntax.String); got != style.StyleSyntaxString {
			t.Errorf("%s: name of %q = %q", th.Name, th.Syntax.String, got)
		}
	}
	if got := theme.SyntaxStyle(theme.DarkPlus.Syntax.String); got != "" {
		t.Errorf("a color of the old theme still has the name %q", got)
	}
	if theme.Color("") != "" || theme.SyntaxStyle("") != "" {
		t.Error("no name has a color, or no color a name")
	}
}
