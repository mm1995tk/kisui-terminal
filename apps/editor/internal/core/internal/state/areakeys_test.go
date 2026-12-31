package state

import (
	"slices"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// Every place has its keys, each with a label and something it does; a key appears twice
// only on rows whose OK picks one of them.
func TestKeysOfPlacesAreWellFormed(t *testing.T) {
	for _, ar := range regions.Areas() {
		if len(placeKeys[ar].rows) == 0 {
			t.Errorf("area %d has no keys", ar)
		}
	}
	wellFormed(t, "tree", explorer.Keys)
	wellFormed(t, "CHANGES", gitdiff.Keys)
	wellFormed(t, "card", review.Keys)
	wellFormed(t, "proposal", proposal.Keys)
	wellFormed(t, "search", search.Keys)
	wellFormed(t, "find", find.Keys)
	wellFormed(t, "tour", agent.TourKeys)
}

func wellFormed[T, O any](t *testing.T, name string, table keys.Table[T, O]) {
	t.Helper()
	if len(table) == 0 {
		t.Errorf("%s has no keys", name)
	}
	seen := map[string]bool{} // whether the row with the key has an OK
	for _, r := range table {
		if r.Label == nil || r.Run == nil {
			t.Errorf("%s %s: a row needs a label and Run", name, r.Key)
		}
		for _, k := range append([]string{r.Key}, r.Also...) {
			if ok, twice := seen[k]; twice && (!ok || r.OK == nil) {
				t.Errorf("%s %s: key used twice without OK on both rows", name, k)
			}
			seen[k] = r.OK != nil
			if k == "?" || k == "space" && (name == "tree" || name == "CHANGES") {
				t.Errorf("%s: %s is not a key of the place", name, k)
			}
		}
	}
}

// helpKeys is the keys of the `?` list open now, or nil when none is.
func helpKeys(a *State) []string {
	_, items, ok := a.KeyHelp()
	if !ok {
		return nil
	}
	var ks []string
	for _, it := range items {
		ks = append(ks, it.Key)
	}
	return ks
}

// checkHelp presses ? in the place ar has given the keys to, and checks that
// the list shows exactly the usable rows of its table, that ? and Esc close it and leave the place
// as it was, and that another key closes it and does its work.
func checkHelp(t *testing.T, a *State, ar regions.Area) {
	t.Helper()
	if got := a.route().Area(); got != ar {
		t.Fatalf("active area = %d, want %d", got, ar)
	}
	if helpKeys(a) != nil {
		t.Fatal("a list is open before ?")
	}
	pressKeys(a, "?")
	shown := helpKeys(a)
	if shown == nil {
		t.Fatalf("area %d: ? did not open the list", ar)
	}
	var want []string
	for _, it := range placeKeys[ar].items(a) {
		want = append(want, it.Key)
	}
	if placeKeys[ar].space {
		want = append(want, "space")
	}
	want = append(want, "?")
	if !slices.Equal(shown, want) {
		t.Errorf("area %d: the list shows %v, the usable rows are %v", ar, shown, want)
	}
	seen := map[string]bool{}
	for _, k := range shown {
		if seen[k] {
			t.Errorf("area %d: the list shows %q twice", ar, k)
		}
		seen[k] = true
	}
	pressKeys(a, "?")
	if helpKeys(a) != nil || a.route().Area() != ar {
		t.Errorf("area %d: ? did not close the list only (area now %d)", ar, a.route().Area())
	}
	pressKeys(a, "?", "esc")
	if helpKeys(a) != nil || a.route().Area() != ar {
		t.Errorf("area %d: Esc did not close the list only (area now %d)", ar, a.route().Area())
	}
}

func TestFileTreeKeyHelp(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.stage().ShowSide(true)
	a.SetFocus(regions.FocusExplorer)
	checkHelp(t, a, regions.AreaTree)
	// another key closes the list and does its work: Esc goes to the editor
	pressKeys(a, "?", "esc", "?", "q")
	if helpKeys(a) != nil || a.regions.Focus() != regions.FocusEditor {
		t.Errorf("q with the list open: list %v, focus %v", helpKeys(a), a.regions.Focus())
	}
	// a key not in the table does nothing
	a.SetFocus(regions.FocusExplorer)
	sel := a.explorer.Sel()
	for _, k := range []string{"z", "Z", "1", "x"} {
		if effs := a.HandleKey(textKey(k)); effs != nil || a.regions.Focus() != regions.FocusExplorer || a.explorer.Sel() != sel {
			t.Errorf("%s: not in the table but did something", k)
		}
	}
}

func TestChangesKeyHelp(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.SetFocus(regions.FocusChanges)
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	checkHelp(t, a, regions.AreaChanges)
	split := a.desk.Diff().Split()
	pressKeys(a, "?", "s")
	if helpKeys(a) != nil || a.desk.Diff().Split() == split {
		t.Errorf("s with the list open: list %v, split %v", helpKeys(a), a.desk.Diff().Split())
	}
}

func TestProposalKeyHelp(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	reply := make(chan ide.Reply, 1)
	a.link.Propose("t", "a.txt", "x\n", "y\n", reply)
	checkHelp(t, a, regions.AreaProposal)
	if a.link.Proposals().Len() != 1 || len(reply) != 0 {
		t.Fatal("Esc closing the list rejected the change")
	}
	if pressKeys(a, "enter"); a.link.Proposals().Len() != 1 || len(reply) != 0 {
		t.Fatal("Enter answered")
	}
	pressKeys(a, "esc")
	if a.link.Proposals().Len() != 0 || len(reply) != 1 {
		t.Error("Esc without the list did not reject the change")
	}
}

// The card lists what x and r do on this thread: delete or edit an unsent
// comment, resolve or reopen a thread on GitHub.
func TestCardKeyHelp(t *testing.T) {
	a, _ := prApp(t)
	thread := prdata.Thread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    prline.Line(prline.Head, 10),
		Comments: []prdata.Comment{{Author: "r", Body: "x", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	*review.PartsForTest(a.pulls.Review()).Threads = []*prdata.Thread{th}
	a.pulls.Review().OpenCard(th, "a.txt")
	checkHelp(t, a, regions.AreaCard)
	if a.pulls.Review().Card() == nil {
		t.Fatal("closing the list closed the card")
	}
	label := func(key string) msg.Msg {
		_, items, _ := a.KeyHelp()
		for _, it := range items {
			if it.Key == key {
				return msg.T(it.Label)
			}
		}
		return msg.S("")
	}
	pressKeys(a, "?")
	if !dicttest.Is(label("x"), dict.Dict.KeyCardResolve) || !dicttest.Is(label("r"), dict.Dict.KeyCardReply) || !label("s").IsZero() {
		t.Errorf("open thread: x=%q r=%q s=%q", label("x"), label("r"), label("s"))
	}
	th.Resolved = true
	if !dicttest.Is(label("x"), dict.Dict.KeyCardReopen) {
		t.Errorf("resolved thread: x=%q", label("x"))
	}
	th.Resolved, th.Pending = false, true
	if !dicttest.Is(label("x"), dict.Dict.KeyCardDelete) || !dicttest.Is(label("r"), dict.Dict.KeyCardEdit) {
		t.Errorf("unsent comment: x=%q r=%q", label("x"), label("r"))
	}
	// a key not in the table closes the list and the card, and goes on to the editor
	pressKeys(a, "l")
	if a.pulls.Review().Card() != nil || helpKeys(a) != nil || a.desk.CurText().Buf.Cur.Col != 1 {
		t.Errorf("l: card=%v list=%v col=%d", a.pulls.Review().Card() != nil, helpKeys(a), a.desk.CurText().Buf.Cur.Col)
	}
}

// The list belongs to the place that opened it: it is gone once the focus
// moves elsewhere, and does not come back.
func TestKeyHelpFollowsTheFocus(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.stage().ShowSide(true)
	a.SetFocus(regions.FocusExplorer)
	pressKeys(a, "?")
	a.SetFocus(regions.FocusEditor)
	a.SetFocus(regions.FocusExplorer)
	if helpKeys(a) != nil {
		t.Error("the list came back after the focus left the tree")
	}
	// Space in the tree goes to the Space tree, whose guide takes the corner
	pressKeys(a, "?", "space")
	if helpKeys(a) != nil || !a.editKeys.InSpaceTree() {
		t.Errorf("Space with the list open: list %v, space tree %v", helpKeys(a), a.editKeys.InSpaceTree())
	}
	a.editKeys.LeaveSpace()
}

// The editor (Normal mode) has no `?` list: ? searches backwards there.
func TestEditorHasNoKeyHelp(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.SetFocus(regions.FocusEditor)
	pressKeys(a, "?")
	if helpKeys(a) != nil || a.regions.Help() != regions.AreaNone {
		t.Error("? in the editor opened a list")
	}
}

// The foot of the search window lists the keys usable now: those that act on
// the selected line only when there is one.
func TestSearchKeysFollowTheHits(t *testing.T) {
	a := newCoreWithText(t, "needle\n")
	a.SearchWindow().Open(search.FQuery)
	ks := func() []string {
		var out []string
		for _, it := range a.SearchView().Foot() {
			out = append(out, it.Key)
		}
		return out
	}
	if got := ks(); slices.Contains(got, "enter") || slices.Contains(got, "ctrl+x") || !slices.Contains(got, "esc") {
		t.Errorf("no hits: %v", got)
	}
	a.search.Res().Hits = []*search.Hit{{
		Path:  "a.txt",
		Spans: [][2]int{{0, 1}},
		Row:   0,
		Line:  "",
		Repls: nil,
		New:   "",
		Skip:  false,
	}}
	if got := ks(); !slices.Contains(got, "enter") || !slices.Contains(got, "ctrl+x") {
		t.Errorf("a hit: %v", got)
	}
	// ? is typed into the field, not a list
	a.SearchWindow().Take(textKey("?"))
	if a.search.In(search.FQuery).Value() != "?" || a.regions.Help() != regions.AreaNone {
		t.Errorf("? in the search window: field %q, list %d", a.search.In(search.FQuery).Value(), a.regions.Help())
	}
}

func TestKeyName(t *testing.T) {
	for in, want := range map[string]string{
		"j": "j", "G": "G", "?": "?", "/": "/",
		"ctrl+d": "Ctrl+D", "alt+enter": "Alt+Enter", "alt+1": "Alt+1", "shift+tab": "Shift+Tab",
		"enter": "Enter", "esc": "Esc", "space": "Space", "pgdown": "PgDn", "up": "↑",
	} {
		if got := shape.KeyName(in); got != want {
			t.Errorf("shape.KeyName(%q) = %q, want %q", in, got, want)
		}
	}
}
