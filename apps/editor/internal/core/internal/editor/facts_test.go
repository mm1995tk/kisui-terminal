package editor

import (
	"reflect"
	"testing"
)

// The UIs hold a State, so what it is made of has no public name: they ask with its
// methods.
func TestStateHidesItsFields(t *testing.T) {
	for f := range reflect.TypeFor[State]().Fields() {
		if f.IsExported() {
			t.Errorf("State.%s is public: give the UIs a method instead (facts.go)", f.Name)
		}
	}
}
