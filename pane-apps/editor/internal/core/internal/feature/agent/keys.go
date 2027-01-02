package agent

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// TourKeys is the keys of the tour, while one is shown.
var TourKeys = keys.Table[*State, Outcome]{
	{Key: "n", Also: nil, Label: dict.Dict.KeyTourNext, OK: func(s *State) bool { return !s.tour.Last() }, Run: stepTour(1)},
	{Key: "n", Also: nil, Label: dict.Dict.KeyTourEnd, OK: func(s *State) bool { return s.tour.Last() }, Run: endTour},
	{Key: "p", Also: nil, Label: dict.Dict.KeyTourPrev, OK: func(s *State) bool { return s.tour.At > 0 }, Run: stepTour(-1)},
	{Key: "q", Also: nil, Label: dict.Dict.KeyTourEnd, OK: nil, Run: endTour},
}

func stepTour(by int) func(*State) []Outcome {
	return func(s *State) []Outcome { return s.StepTour(by) }
}

func endTour(s *State) []Outcome { s.EndTour(); return nil }
