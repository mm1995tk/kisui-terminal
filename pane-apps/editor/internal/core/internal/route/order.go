package route

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"

// Receiver is what a key can go to. One that has no use for the key passes it on to the next.
type Receiver int

// The values of Receiver. The order that they get a key in is that of order.
const (
	Nobody      Receiver = iota
	Field                // the field that the editor is, in the window of an App
	Taken                // what takes every key (Taker)
	Terminal             // the shell
	Card                 // the review card
	Bubble               // the bubble of a pointing
	Hover                // the hover popup
	Completion           // the completion list
	Snippet              // the snippet being filled in
	Commands             // what works in every place, such as quitting
	Tree                 // the file tree
	Changes              // the CHANGES list
	FirstScreen          // the editor area with nothing open
	Image                // an image
	Tour                 // the tour over a text
	Text                 // the text
)

// order is the receivers from the first that gets a key to the last, with when each gets one.
// One that is not always there, such as the bubble, passes the key on by itself.
var order = []struct {
	to   Receiver
	gets func(Route) bool
}{
	{to: Field, gets: always},
	{to: Taken, gets: func(r Route) bool { return r.Taker() != TakerNone }},
	{to: Terminal, gets: at(PlaceTerminal)},
	{to: Card, gets: at(PlaceCard)},
	{to: Bubble, gets: always}, // of a key that does not go to the shell, where the person may be talking to the agent
	{to: Hover, gets: at(PlaceText)},
	{to: Completion, gets: at(PlaceText)},
	{to: Snippet, gets: at(PlaceText)},
	{to: Commands, gets: always},
	{to: Tree, gets: at(PlaceTree)},
	{to: Changes, gets: at(PlaceChanges)},
	{to: FirstScreen, gets: func(r Route) bool { return r.At() == PlaceText && r.Desk.Cur() == nil }},
	{to: Image, gets: func(r Route) bool {
		return r.At() == PlaceText && r.Desk.Cur() != nil && r.Desk.Cur().Kind() == desk.TabImage
	}},
	{to: Tour, gets: Route.TourHasKeys},
	{to: Text, gets: func(r Route) bool { return r.At() == PlaceText && r.Desk.Cur().IsText() }},
}

func always(Route) bool { return true }

// at is a place that has the keys.
func at(p Place) func(Route) bool { return func(r Route) bool { return r.At() == p } }

// Next is what gets the key that passed has passed on, and with Nobody the first that gets a
// key. It is Nobody when none is left. A receiver can close as it passes a key on, as the card
// does, so the place that is asked for is that of now.
func (r Route) Next(passed Receiver) Receiver {
	seen := passed == Nobody
	for _, o := range order {
		if seen && o.gets(r) {
			return o.to
		}
		seen = seen || o.to == passed
	}
	return Nobody
}
