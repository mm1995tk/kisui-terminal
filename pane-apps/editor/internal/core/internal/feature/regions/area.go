package regions

// Area is a place that has its own keys, with a `?` list of them.
type Area uint8

const (
	AreaNone     Area = iota
	AreaTree          // the file tree
	AreaChanges       // CHANGES in diff mode
	AreaCard          // a review card
	AreaProposal      // a change an agent proposes
	AreaTour          // a tour (shj tour), while the editor has the keys in Normal mode
)

// Areas is every one of them.
func Areas() []Area {
	return []Area{AreaTree, AreaChanges, AreaCard, AreaProposal, AreaTour}
}
