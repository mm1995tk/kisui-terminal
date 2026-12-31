package ops

// PointerAct is what the pointer did. A turn of the wheel is a press too, of no
// button. One that is neither a press nor a release is a move.
type PointerAct struct {
	Press, Release bool
	Left           bool // with the left button
	Wheel          int  // the rows the wheel turns, down when positive
}
