package route

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
)

// questions is the y/n question that is open, and the one before quitting.
type questions struct{ leaving, asking bool }

func (q *questions) Leaving() bool { return q.leaving }
func (q *questions) Asking() bool  { return q.asking }

// routed is an editor of a.txt with nothing open and the keys in the text.
func routed(t *testing.T) (Route, *questions) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := desk.New(desk.Place{Root: root, Top: "", Single: false}, nil)
	if _, ok := d.Open(path); !ok {
		t.Fatal("setup: the file is not shown")
	}
	q, r, box, line, pal := new(questions), regions.Start(regions.FocusEditor), find.New(), cmdline.New(), palette.New()
	return Route{
		Ask: q, Trust: new(trust.State), Search: search.NewPanel(settings.Search{Include: nil, Exclude: nil}), Palette: &pal,
		Review: new(review.State), Proposals: new(proposal.State), Agent: new(agent.State), Line: &line, Find: &box, Regions: &r,
		Desk: &d, Keys: new(editkeys.State),
	}, q
}

// tours has a tour of the text of r shown.
func tours(r Route) {
	r.Agent.Begin(agent.NewTour([]agent.Pointer{agent.PointerTo(r.Desk.CurText().Path(), 0, 0)}))
}

// Of the things that take every key, the first of these that is open has it, whatever was
// opened last.
func TestTakerIsTheFirstOfThoseOpen(t *testing.T) {
	r, q := routed(t)
	if got := r.Taker(); got != TakerNone {
		t.Fatalf("nothing is open: %d", got)
	}
	for _, c := range []struct {
		opens func()
		want  Taker
	}{
		// from the last to the first
		{opens: r.Regions.StartResize, want: TakerResizeMode},
		{opens: func() { r.Find.Show(r.Desk.CurText().Buf, "", false, nil) }, want: TakerFind},
		{opens: func() { r.Line.Open(cmdline.GoTo, "") }, want: TakerCmdline},
		{opens: func() { r.Agent.OfferContext("context") }, want: TakerContext},
		{opens: func() { q.asking = true }, want: TakerConfirm},
		{opens: func() {
			r.Review.Compose(msg.S("comment"), "", nil, func(string) []review.Outcome { return nil })
		}, want: TakerComposer},
		{opens: func() { r.Palette.Ask(msg.S("?"), "") }, want: TakerPalette},
		{opens: func() { r.Search.Show(search.FQuery) }, want: TakerSearch},
		{opens: func() { r.Trust.AskForPR() }, want: TakerTrust},
		{opens: func() { q.leaving = true }, want: TakerLeaving},
	} {
		if c.opens(); r.Taker() != c.want {
			t.Errorf("got %d, want %d", r.Taker(), c.want)
		}
	}
}

// The find box is over the text: it takes nothing while the keys are elsewhere.
func TestFindBoxTakesTheKeysOfTheText(t *testing.T) {
	r, _ := routed(t)
	r.Find.Show(r.Desk.CurText().Buf, "", false, nil)
	r.Regions.SetFocus(regions.FocusTerminal)
	if got := r.Taker(); got != TakerNone {
		t.Errorf("in the terminal: %d", got)
	}
}

func TestPlaceWithTheKeys(t *testing.T) {
	r, _ := routed(t)
	for focus, want := range map[regions.Focus]struct {
		at, withCard Place
		area         regions.Area
	}{
		regions.FocusEditor:   {at: PlaceText, withCard: PlaceCard, area: regions.AreaNone},
		regions.FocusExplorer: {at: PlaceTree, withCard: PlaceCard, area: regions.AreaTree},
		regions.FocusChanges:  {at: PlaceChanges, withCard: PlaceCard, area: regions.AreaChanges},
		regions.FocusTerminal: {at: PlaceTerminal, withCard: PlaceTerminal, area: regions.AreaNone},
	} {
		r.Regions.SetFocus(focus)
		r.Review = new(review.State)
		if r.At() != want.at || r.Area() != want.area {
			t.Errorf("focus %v: at %d, area %v; want %+v", focus, r.At(), r.Area(), want)
		}
		r.Review.OpenCard(nil, "a.txt")
		if r.At() != want.withCard {
			t.Errorf("focus %v with a card: at %d, want %d", focus, r.At(), want.withCard)
		}
	}
}

// The tour has its keys only while the editor waits for a new key in Normal mode.
func TestTourHasTheKeys(t *testing.T) {
	r, _ := routed(t)
	if r.Area() != regions.AreaNone {
		t.Errorf("no tour: %v", r.Area())
	}
	tours(r)
	if r.Area() != regions.AreaTour {
		t.Errorf("a tour: %v", r.Area())
	}
	r.Keys.EnterSpace("")
	if r.TourHasKeys() {
		t.Error("the tour takes the key after Space")
	}
	r.Keys.LeaveSpace()
	if r.Keys.StartInsert(); r.TourHasKeys() {
		t.Error("the tour takes what is typed")
	}
}

func TestAimChangesWithThePlace(t *testing.T) {
	r, q := routed(t)
	was := r.Aim()
	r.Desk.CurText().Buf.Insert("typed")
	if r.Aim() != was {
		t.Error("typing is another place")
	}
	q.asking = true
	if r.Aim() == was {
		t.Error("a question is the same place")
	}
	q.asking = false
	r.Regions.SetFocus(regions.FocusExplorer)
	if r.Aim() == was {
		t.Error("the file tree is the same place")
	}
	r.Regions.SetFocus(regions.FocusEditor)
	if r.Aim() != was {
		t.Error("back in the text is another place")
	}
}

// through is what gets a key that everything passes on, with nothing closed by it.
func through(r Route) []Receiver {
	var out []Receiver
	for to := r.Next(Nobody); to != Nobody; to = r.Next(to) {
		out = append(out, to)
	}
	return out
}

func TestOrderOfTheReceivers(t *testing.T) {
	r, _ := routed(t)
	check := func(what string, want ...Receiver) {
		t.Helper()
		if got := through(r); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	check("a text", Field, Bubble, Hover, Completion, Snippet, Commands, Text)
	tours(r)
	check("a tour", Field, Bubble, Hover, Completion, Snippet, Commands, Tour, Text)
	r.Review.OpenCard(nil, "a.txt")
	r.Regions.SetFocus(regions.FocusExplorer)
	check("the card over the tree", Field, Card, Bubble, Commands)
	r.Review.CloseCard()
	check("the tree", Field, Bubble, Commands, Tree)
	r.Regions.SetFocus(regions.FocusChanges)
	check("the changes", Field, Bubble, Commands, Changes)
	r.Regions.SetFocus(regions.FocusTerminal)
	check("the terminal", Field, Terminal, Bubble, Commands)
	r.Regions.SetFocus(regions.FocusEditor)
	r.Desk.Close(r.Desk.CurTab())
	check("the first screen", Field, Bubble, Hover, Completion, Snippet, Commands, FirstScreen)
	r.Palette.Ask(msg.S("?"), "")
	if got := through(r); len(got) < 2 || got[1] != Taken {
		t.Errorf("the palette is not before the rest: %v", got)
	}
}

// The card closes as it passes a key on, and the key goes to the place under it.
func TestKeyThatTheCardPassesOn(t *testing.T) {
	r, _ := routed(t)
	r.Regions.SetFocus(regions.FocusExplorer)
	r.Review.OpenCard(nil, "a.txt")
	if r.Next(Field) != Card {
		t.Fatalf("the first is %v", r.Next(Field))
	}
	r.Review.CloseCard()
	if r.Next(Card) != Bubble || r.Next(Commands) != Tree {
		t.Errorf("after the card: %v, then %v", r.Next(Card), r.Next(Commands))
	}
}
