package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The keys of a place (the file tree, CHANGES, a review card, an agent's proposed change,
// a tour) work only while that place has them. Which keys it has and what they do is a table
// in the feature that the place shows (Keys in its keys.go), tested there; here each table
// is joined to the part of the editor it acts on, and to what does its outcomes. The search
// window and the find box, which are typed into, have such a table too, and no `?` list:
// they take their keys and show them themselves (SearchWindow, FindBox).

// keyPlace is a place with its own keys, as the rest of the editor uses it.
type keyPlace struct {
	title dict.Sentence // the heading of its `?` list
	space bool          // Space opens the Space tree in it
	rows  []keys.Item   // every row of its table
	run   func(a *State, key string) (effs []event.Effect, handled bool)
	items func(a *State) []keys.Item // the rows usable now
}

// placeOf is a place whose keys are table: they act on what on gives, and did does what
// they leave to do.
func placeOf[T, O any](title dict.Sentence, space bool, table keys.Table[T, O], on func(a *State) T, did func(a *State, outs []O) []event.Effect) keyPlace {
	return keyPlace{
		title: title,
		space: space,
		rows:  table.All(),
		run: func(a *State, key string) ([]event.Effect, bool) {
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
		}, func(a *State, outs []explorer.Outcome) []event.Effect { return a.Tree().Did(outs) }),
		regions.AreaChanges: placeOf(dict.Dict.KeyChangesTitle, true, gitdiff.Keys, func(a *State) *gitdiff.State { return a.desk.Diff() }, func(a *State, outs []gitdiff.Outcome) []event.Effect {
			return a.comparing().DiffDid(outs)
		}),
		regions.AreaCard: placeOf(dict.Dict.KeyCardTitle, false, review.Keys, func(a *State) *review.State { return a.pulls.Review() }, func(a *State, outs []review.Outcome) []event.Effect {
			return a.comparing().Reviewed(outs)
		}),
		regions.AreaProposal: placeOf(dict.Dict.KeyProposalTitle, false, proposal.Keys, func(a *State) *proposal.State { return a.link.Proposals() }, func(a *State, outs []proposal.Outcome) []event.Effect {
			return a.Agents().decided(outs)
		}),
		regions.AreaTour: placeOf(dict.Dict.KeyTourTitle, false, agent.TourKeys, func(a *State) *agent.State { return a.link.Agent() }, func(a *State, outs []agent.Outcome) []event.Effect {
			return a.Agents().toured(outs)
		}),
	}
}

// areaKey runs key in the place ar. The `?` list being open, `?` and `Esc` close it and do
// nothing else, and any other key closes it and goes on. handled is false when the key is
// not one of the place: the caller decides what such a key does (a card closes and passes it
// on, the other places do nothing). A key whose row is not usable now is handled and does
// nothing.
func (a *State) areaKey(ar regions.Area, key string) (effects []event.Effect, handled bool) {
	if a.regions.Help() == ar {
		a.regions.CloseHelp()
		if key == "?" || key == "esc" {
			return nil, true
		}
	}
	p := placeKeys[ar]
	switch {
	case key == "?":
		a.regions.OpenHelp(ar)
		return nil, true
	case key == "space" && p.space:
		a.editKeys.EnterSpace("")
		return nil, true
	}
	return p.run(a, key)
}

// list is rows, which are of p, as its `?` list shows them, with the keys that lead out of
// it.
func (p keyPlace) list(rows []keys.Item) []shape.KeyItem {
	if p.space {
		rows = append(rows, keys.Item{Key: "space", Label: dict.Dict.KeySpace})
	}
	return keyItems(append(rows, keys.Item{Key: "?", Label: dict.Dict.KeyHelp}))
}

// keyItems is rows as a list of keys shows them.
func keyItems(rows []keys.Item) []shape.KeyItem {
	out := make([]shape.KeyItem, len(rows))
	for i, it := range rows {
		out[i] = shape.KeyItem{Key: it.Key, Label: it.Label, Group: false}
	}
	return out
}

// activeArea is the place that gets the next key, as HandleKey routes it, or
// AreaNone when that is not a place with a `?` list.
func (a *State) activeArea() regions.Area {
	switch a.taker() {
	case takerProposal:
		return regions.AreaProposal
	case takerLeaving, takerTrust, takerSearch, takerPalette, takerComposer, takerConfirm, takerContext, takerCmdline, takerFind, takerResizeMode:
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
	p := placeKeys[ar]
	return msg.T(p.title), p.list(p.items(a)), true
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

// toggleKeys is those of rows, the keys of one of the two searches, that switch its
// conditions, with whether each is on.
func toggleKeys(rows []keys.Item, on ...bool) []shape.ToggleKey {
	out := make([]shape.ToggleKey, 0, len(on))
	for _, it := range rows {
		if sign, toggle := searchSigns[it.Key]; toggle {
			out = append(out, shape.ToggleKey{Key: it.Key, Sign: sign, Label: it.Label, On: on[len(out)]})
		}
	}
	return out
}
