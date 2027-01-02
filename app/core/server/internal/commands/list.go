package commands

// ペインの名前と、名前か id でペインを指すこと（kisui pane。#340）。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// 名前は 1 つの kisui serve（1 つのマシン）の中で重ならず、id（t1・x1 など）の形もしない。だから名前か id で、そのマシンの
// ペインが 1 つに決まる（findPane）。重ならないことは、名前を付けるところ（setName と kisui pane split --name）で、nameMu を
// 持って確かめる。引き継ぎ（handover）で受け取った名前は確かめない（古い版が付けた名前が重なっていることがある。findPane が断る）。

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// 名前を断る理由と、ペインが見つからない理由（errors.Is で見分けられる）。
var (
	errNoSuchPane    = errors.New("no pane has this name or id")
	errPaneAmbiguous = errors.New("more than one pane has this name")
)

// listedPane は、kisui pane のコマンドが指すペイン 1 つ。ターミナルと、自分の場所を持つ、ターミナルでない欄（workspace.Extra。Over の
// あるものは、そのターミナルの中のものなので入れない）。
type listedPane struct {
	id, wsID, name string
	kind, path     string // panecmd.PaneInfo の Kind と Path
	ancestors      []workspace.Origin
	prog           *apphost.Program
}

// listedPanes は、この serve のペインの全部。
func (m *Manager) listedPanes() []listedPane {
	var out []listedPane
	for _, p := range m.deps.Panes.All() {
		out = append(out, listedPane{id: p.ID, wsID: p.WorkspaceID, name: p.Name(), kind: panecmd.KindTerminal, path: "", ancestors: p.Ancestors, prog: p.Prog})
	}
	for _, x := range m.deps.Workspaces.PlacedExtras() {
		kind := x.Kind
		if kind == workspace.KindApp {
			kind = x.App
		}
		out = append(out, listedPane{id: x.ID, wsID: x.WorkspaceID, name: "", kind: kind, path: x.Path, ancestors: x.Ancestors, prog: m.deps.ProgramOf(x.Extra)})
	}
	return out
}

// findPane は、名前か id が target のペインを返す。名前は付けるときに重ならないようにしているが、引き継ぎで受け取った名前は
// 重なることがあるので、2 つ以上に当たれば（名前と別のペインの id に当たるときも）断る。
// kisui pane のほかのペインを指す操作（送る・閉じる・読むなど）が使う。
func (m *Manager) findPane(target string) (listedPane, error) {
	var found []listedPane
	for _, p := range m.listedPanes() {
		if target != "" && (p.name == target || p.id == target) {
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return listedPane{}, fmt.Errorf("%w: %q", errNoSuchPane, target)
	case 1:
		return found[0], nil
	}
	return listedPane{}, fmt.Errorf("%w: %q", errPaneAmbiguous, target)
}

// paneList は kisui pane list。この serve のペイン（どのワークスペースのものでも）のうち、caller のペインから届くもの
// （reach.go。自分と、自分が作ったペインの先。設定で広げていれば全部）を、ワークスペースを作った順に、
// その中は、ターミナル、ターミナルでない欄の順に、それぞれ作った順（id の順）にして返す。self は頼んだターミナル。Window のワークスペース（Workspace・WorkspaceName）は、
// Window が最後に知らせたもの（gws.go。Window が閉じていても出す。知らされていなければ空）。
func (m *Manager) paneList(caller workspace.Origin, self string) []panecmd.PaneInfo {
	tabs := m.deps.Workspaces.Tabs()
	out := []panecmd.PaneInfo{}
	for _, x := range m.listedPanes() {
		if !m.canReach(caller, x) {
			continue
		}
		st := x.prog.State()
		p := panecmd.PaneInfo{
			ID:            x.id,
			Name:          x.name,
			Kind:          x.kind,
			Path:          x.path,
			Tab:           x.wsID,
			Cwd:           st.Folder,
			Title:         st.Title,
			Alive:         st.Alive,
			Self:          x.id == self,
			Workspace:     "",
			WorkspaceName: "",
			TabName:       "",
			OpenedFrom:    nil,
		}
		// このマシンのペインのうち、このペインを作った側（系譜。reach.go）
		for _, o := range x.ancestors {
			if o.Server == "" {
				p.OpenedFrom = append(p.OpenedFrom, o.Pane)
			}
		}
		tab := tabs[p.Tab]
		p.TabName, p.Workspace, p.WorkspaceName = tab.Name, tab.Gws.ID, tab.Gws.Name
		out = append(out, p)
	}
	seq := func(p panecmd.PaneInfo) int {
		if x, ok := tabs[p.Tab]; ok {
			return x.Seq
		}
		return math.MaxInt // ワークスペースの無いターミナルは最後に
	}
	slices.SortFunc(out, func(a, b panecmd.PaneInfo) int {
		if c := cmp.Compare(seq(a), seq(b)); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Tab, b.Tab); c != 0 {
			return c
		}
		if a, b := a.Kind != panecmd.KindTerminal, b.Kind != panecmd.KindTerminal; a != b {
			if a {
				return 1
			}
			return -1
		}
		return cmp.Or(workspace.TermIDNum(a.ID)-workspace.TermIDNum(b.ID), workspace.ExtraIDNum(a.ID)-workspace.ExtraIDNum(b.ID))
	})
	return out
}
