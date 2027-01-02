package state_test

import (
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

// The UIs hold a State, so what it is made of has no public name: they read
// its Facts and tell it things with its methods.
func TestStateHidesItsFields(t *testing.T) {
	for f := range reflect.TypeFor[state.State]().Fields() {
		if f.IsExported() {
			t.Errorf("State.%s is public: put what the UIs read of it in Facts, or give them a method (tell.go)", f.Name)
		}
	}
}

// Only a part itself changes what it is made of. The rest of the editor reads it with
// its getters and changes it with the methods that name what happened.
func TestPartsHideTheirFields(t *testing.T) {
	for _, part := range []reflect.Type{
		reflect.TypeFor[agent.State](),
		reflect.TypeFor[agentlink.State](),
		reflect.TypeFor[ask.State[func() []event.Effect]](),
		reflect.TypeFor[cmdline.State](),
		reflect.TypeFor[desk.State](),
		reflect.TypeFor[desk.Tab](),
		reflect.TypeFor[editkeys.State](),
		reflect.TypeFor[explorer.Tree](),
		reflect.TypeFor[find.Box](),
		reflect.TypeFor[gitdiff.State](),
		reflect.TypeFor[gitdiff.View](),
		reflect.TypeFor[language.State](),
		reflect.TypeFor[lspui.State](),
		reflect.TypeFor[lspui.HoverPopup](),
		reflect.TypeFor[lspui.CompletionPopup](),
		reflect.TypeFor[markdown.Preview](),
		reflect.TypeFor[markdown.Sel](),
		reflect.TypeFor[markdown.State](),
		reflect.TypeFor[palette.State](),
		reflect.TypeFor[proposal.State](),
		reflect.TypeFor[pullreq.State](),
		reflect.TypeFor[regions.State](),
		reflect.TypeFor[review.Card](),
		reflect.TypeFor[review.Composer](),
		reflect.TypeFor[review.State](),
		reflect.TypeFor[search.Panel](),
		reflect.TypeFor[snippet.State](),
		reflect.TypeFor[statusline.State](),
		reflect.TypeFor[trust.State](),
		reflect.TypeFor[yanks.History](),
		reflect.TypeFor[yanks.List](),
	} {
		for f := range part.Fields() {
			if f.IsExported() {
				t.Errorf("%v.%s is public: give it a getter, and a method for what changes it", part, f.Name)
			}
		}
	}
}
