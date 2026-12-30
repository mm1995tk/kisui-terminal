package markdown

// Parts is what PartsForTest gives.
type Parts struct {
	Mermaid, Images map[string]*Job
	Gen             *int
	Selected        *bool // something is selected and drawn
}

// PartsForTest is the parts of s that only the operations of State change, for the tests
// of other packages.
func PartsForTest(s *State) Parts {
	return Parts{Mermaid: s.mermaid, Images: s.images, Gen: &s.gen, Selected: &s.sel.on}
}
