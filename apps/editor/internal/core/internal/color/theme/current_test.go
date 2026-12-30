package theme

import (
	"testing"

	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
)

// Activate changes everything that is worked out from the theme at once: Gen,
// the token colors, the colors of the names and the names of the colors.
func TestActivate(t *testing.T) {
	prev := Current()
	t.Cleanup(func() { Activate(prev) })
	for _, th := range []*Theme{&DarkPlus, &LightPlus, &LightPlus} { // the last again: Gen still changes
		was := Gen()
		Activate(th)
		if Current() != th || Gen() == was {
			t.Fatalf("%s: current %s, gen %d after %d", th.Name, Current().Name, Gen(), was)
		}
		if got := Chroma().Name; got != th.Name {
			t.Errorf("%s: the token colors are those of %q", th.Name, got)
		}
		if got := Chroma().Get(chroma.LiteralString).Colour.String(); got != th.Syntax.String {
			t.Errorf("%s: token color of a string = %q, want %q", th.Name, got, th.Syntax.String)
		}
		if got := Color(style.StyleDiagError); got != th.DiagError {
			t.Errorf("%s: color of an error = %q, want %q", th.Name, got, th.DiagError)
		}
		if got := SyntaxStyle(th.Syntax.String); got != style.StyleSyntaxString {
			t.Errorf("%s: name of %q = %q", th.Name, th.Syntax.String, got)
		}
	}
	if got := SyntaxStyle(DarkPlus.Syntax.String); got != "" {
		t.Errorf("a color of the old theme still has the name %q", got)
	}
	if Color("") != "" || SyntaxStyle("") != "" {
		t.Error("no name has a color, or no color a name")
	}
}
