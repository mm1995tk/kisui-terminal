package gitdiff

// EmptyTree is the object id of git's empty tree, used as the base of a
// repository without commits.
const EmptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// The left side of diff mode (State.Base).
const (
	BaseHead = "HEAD"
	BasePR   = "PR"
)

// The right side of diff mode (State.RightSide).
const (
	RightWork = "WORK" // the working tree: the files, editable
	RightHead = "HEAD" // the commit HEAD, read-only
)

// Sides is a pair of sides diff mode compares: Left (Base*) <- Right (Right*).
type Sides struct{ Left, Right string }

// SideCycle is the pairs Space g x goes round, in order. Both sides HEAD is no
// pair; the pairs with the pull request's base need a pull request.
var SideCycle = []Sides{
	{Left: BasePR, Right: RightWork},   // what the pull request becomes once everything here is pushed
	{Left: BasePR, Right: RightHead},   // the pull request as a reviewer sees it (when pushed)
	{Left: BaseHead, Right: RightWork}, // the changes not committed yet
}

// NormRight is r as a right side: RightHead, or RightWork for anything else.
func NormRight(r string) string {
	if r == RightHead {
		return RightHead
	}
	return RightWork
}
