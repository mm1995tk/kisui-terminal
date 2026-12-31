package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The keys of a place (the file tree, CHANGES, a review card, an agent's proposed change,
// the search window, the find box, a tour) work only while that place has them. Which keys
// it has and what they do is a table in the feature that the place shows (Keys in its
// keys.go), tested there; here each table is joined to the part of the editor it acts on,
// and to what does its outcomes.

// keyPlace is a place with its own keys, as the rest of the editor uses it.
type keyPlace struct {
	title dict.Sentence // the heading of its `?` list; nil: it has none, and types `?`
	space bool          // Space opens the Space tree in it
	rows  []keys.Item   // every row of its table
	run   func(a *State, key string) (effs []Effect, handled bool)
	items func(a *State) []keys.Item // the rows usable now
}

// placeOf is a place whose keys are table: they act on what on gives, and did does what
// they leave to do.
func placeOf[T, O any](title dict.Sentence, space bool, table keys.Table[T, O], on func(a *State) T, did func(a *State, outs []O) []Effect) keyPlace {
	return keyPlace{
		title: title,
		space: space,
		rows:  table.All(),
		run: func(a *State, key string) ([]Effect, bool) {
			outs, handled := table.Run(on(a), key)
			return did(a, outs), handled
		},
		items: func(a *State) []keys.Item { return table.Items(on(a)) },
	}
}

// placeKeys is every place with its own keys. It is built in init, because what does the
// outcomes reaches code that reads it.
var placeKeys map[regions.Area]keyPlace

func init() {
	placeKeys = map[regions.Area]keyPlace{
		regions.AreaTree: placeOf(dict.Dict.KeyTreeTitle, true, explorer.Keys, func(a *State) explorer.Place {
			return explorer.Place{Tree: a.explorer, Half: (a.regions.Sizes().ScreenH - 3) / 2}
		}, func(a *State, outs []explorer.Outcome) []Effect { return a.Tree().did(outs) }),
		regions.AreaChanges: placeOf(dict.Dict.KeyChangesTitle, true, gitdiff.Keys, func(a *State) *gitdiff.State { return a.desk.Diff() }, func(a *State, outs []gitdiff.Outcome) []Effect {
			return a.comparing().diffDid(outs)
		}),
		regions.AreaCard: placeOf(dict.Dict.KeyCardTitle, false, review.Keys, func(a *State) *review.State { return a.pulls.Review() }, func(a *State, outs []review.Outcome) []Effect {
			return a.comparing().reviewed(outs)
		}),
		regions.AreaProposal: placeOf(dict.Dict.KeyProposalTitle, false, proposal.Keys, func(a *State) *proposal.State { return a.link.Proposals() }, (*State).decided),
		regions.AreaSearch: placeOf(nil, false, search.Keys, func(a *State) *search.Panel { return a.search }, func(a *State, outs []search.Outcome) []Effect {
			return a.SearchWindow().did(outs)
		}),
		regions.AreaFind: placeOf(nil, false, find.Keys, func(a *State) *find.Box { return &a.find }, func(a *State, outs []find.Outcome) []Effect {
			a.FindBox().did(a.desk.Side(), outs)
			return nil
		}),
		regions.AreaTour: placeOf(dict.Dict.KeyTourTitle, false, agent.TourKeys, func(a *State) *agent.State { return a.link.Agent() }, (*State).toured),
	}
}

// decided does what follows from the person's answer to a change that an agent proposes.
func (a *State) decided(outs []proposal.Outcome) []Effect { return a.linkDid(a.link.Decided(outs)) }

// toured does what the outcomes of the tour ask.
func (a *State) toured(outs []agent.Outcome) []Effect {
	return a.linkDid(a.link.TourDid(&a.desk, a.regions.Sizes(), outs))
}

// areaKey runs key in the place ar. The `?` list being open, `?` and `Esc` close it and do
// nothing else, and any other key closes it and goes on. handled is false when the key is
// not one of the place: the caller decides what such a key does (the search window types
// it, a card closes and passes it on, the other places do nothing). A key whose row is not
// usable now is handled and does nothing.
func (a *State) areaKey(ar regions.Area, key string) (effects []Effect, handled bool) {
	if a.regions.Help() == ar {
		a.regions.CloseHelp()
		if key == "?" || key == "esc" {
			return nil, true
		}
	}
	p := placeKeys[ar]
	switch {
	case key == "?" && p.title != nil:
		a.regions.OpenHelp(ar)
		return nil, true
	case key == "space" && p.space:
		a.editKeys.EnterSpace("")
		return nil, true
	}
	return p.run(a, key)
}

// areaItems is the rows of ar usable now, as the list shows them.
func (a *State) areaItems(ar regions.Area) []shape.KeyItem {
	p := placeKeys[ar]
	return p.list(p.items(a))
}

// list is rows, which are of p, as its list shows them, with the keys that lead out of it.
func (p keyPlace) list(rows []keys.Item) []shape.KeyItem {
	if p.space {
		rows = append(rows, keys.Item{Key: "space", Label: dict.Dict.KeySpace})
	}
	if p.title != nil {
		rows = append(rows, keys.Item{Key: "?", Label: dict.Dict.KeyHelp})
	}
	out := make([]shape.KeyItem, len(rows))
	for i, it := range rows {
		out[i] = shape.KeyItem{Key: it.Key, Label: it.Label, Group: false}
	}
	return out
}

// activeArea is the place that gets the next key, as HandleKey routes it, or
// AreaNone when that is not a place with its own keys.
func (a *State) activeArea() regions.Area {
	switch a.taker() {
	case takerSearch:
		return regions.AreaSearch
	case takerProposal:
		return regions.AreaProposal
	case takerFind:
		return regions.AreaFind
	case takerLeaving, takerTrust, takerPalette, takerComposer, takerConfirm, takerContext, takerCmdline, takerResizeMode:
		return regions.AreaNone
	case takerNone:
		// the place with the focus, after the switch
	}
	switch a.keysAt() {
	case placeCard:
		return regions.AreaCard
	case placeTree:
		return regions.AreaTree
	case placeChanges:
		return regions.AreaChanges
	case placeText, placeTerminal:
		// decided after the switch
	}
	if a.tourHasKeys() {
		return regions.AreaTour
	}
	return regions.AreaNone
}

// KeyHelp is the `?` list of the place that has the keys: its heading and the
// rows usable now. ok is false when no list is open, or when the place that
// opened it no longer has the keys.
func (a *State) KeyHelp() (title msg.Msg, items []shape.KeyItem, ok bool) {
	ar := a.activeArea()
	if a.regions.Help() == regions.AreaNone || a.regions.Help() != ar || a.editKeys.InSpaceTree() {
		return msg.S(""), nil, false
	}
	return msg.T(placeKeys[ar].title), a.areaItems(ar), true
}

// searchSigns is the signs of the conditions of the two searches, by the keys of the
// rows that switch them. The line of the conditions shows their keys, so the foot of the
// search window leaves them out.
var searchSigns = map[string]dict.Sentence{
	"alt+c": dict.Dict.SearchSignCase,
	"alt+w": dict.Dict.SearchSignWord,
	"alt+r": dict.Dict.SearchSignRegex,
	"alt+p": dict.Dict.SearchSignPreserve,
}

// SearchKeys is the keys of the search window usable now, in the order of its
// foot, without those of the conditions (toggleKeys).
func (a *State) SearchKeys() []shape.KeyItem {
	var out []shape.KeyItem
	for _, it := range a.areaItems(regions.AreaSearch) {
		if _, toggle := searchSigns[it.Key]; !toggle {
			out = append(out, it)
		}
	}
	return out
}

// toggleKeys is the rows of ar, one of the two searches, that switch its conditions, with
// whether each is on.
func toggleKeys(ar regions.Area, on ...bool) []shape.ToggleKey {
	out := make([]shape.ToggleKey, 0, len(on))
	for _, it := range placeKeys[ar].rows {
		if sign, toggle := searchSigns[it.Key]; toggle {
			out = append(out, shape.ToggleKey{Key: it.Key, Sign: sign, Label: it.Label, On: on[len(out)]})
		}
	}
	return out
}
