package proposal

// Outcome is what became of a proposal, which is no longer waiting: the agent
// is to be answered, and the person told. The state here does neither. Nil
// means nothing happened.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Accepted says that the user accepted the change of the file at Path to Text.
// The editor does not write it: the agent does.
type Accepted struct {
	ID         ID
	Path, Text string
}

// Rejected says that the user rejected the change of the file at Path, which
// the agent calls Name.
type Rejected struct {
	ID         ID
	Path, Name string
}

// Closed says that the agent closed the proposal itself, typically after the
// decision was made on its side: the user rejected nothing here.
type Closed struct {
	ID         ID
	Path, Name string
}

func (Accepted) isOutcome() {}
func (Rejected) isOutcome() {}
func (Closed) isOutcome()   {}
