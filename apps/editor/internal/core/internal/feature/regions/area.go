package regions

// Area is a place that has its own keys.
type Area uint8

const (
	AreaNone     Area = iota
	AreaTree          // the file tree
	AreaChanges       // CHANGES in diff mode
	AreaCard          // a review card
	AreaProposal      // a change an agent proposes
	AreaSearch        // the search window (no `?` list: it shows its keys at its foot)
	AreaFind          // the find box (the same)
	AreaTour          // a tour (shj tour), while the editor has the keys in Normal mode
)

// Areas is every place with its own keys.
func Areas() []Area {
	return []Area{AreaTree, AreaChanges, AreaCard, AreaProposal, AreaSearch, AreaFind, AreaTour}
}
