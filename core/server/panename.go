package server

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
	"regexp"
	"slices"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// 名前を断る理由と、ペインが見つからない理由（errors.Is で見分けられる）。
var (
	errNameTaken     = errors.New("the name is already used by another pane")
	errNameLikeID    = errors.New("the name looks like the id of a pane (t or x and a number)")
	errNoSuchPane    = errors.New("no pane has this name or id")
	errPaneAmbiguous = errors.New("more than one pane has this name")
)

// paneIDLike はペインの id の形（"t" と番号。ターミナルでない欄は "x" と番号）。名前には使えない。
var paneIDLike = regexp.MustCompile(`^[tx][0-9]+$`)

// checkNameLocked は、ペイン self（新しいペインなら ""）に name（cleanPaneName を通したもの）を付けてよいかを確かめる。
// 空（名前を外す）はよい。nameMu を持って呼ぶ。
func (l *paneTable) checkNameLocked(name, self string) error {
	if name == "" {
		return nil
	}
	if paneIDLike.MatchString(name) {
		return fmt.Errorf("%w: %q", errNameLikeID, name)
	}
	for _, p := range l.all() {
		if p.id != self && p.getName() == name {
			return fmt.Errorf("%w (%s): %q", errNameTaken, p.id, name)
		}
	}
	return nil
}

// setName はペイン p に名前 name（cleanPaneName を通したもの）を付ける。ほかのペインの名前と重なるか、id の形なら断る。
func (l *paneTable) setName(p *pane, name string) error {
	l.nameMu.Lock()
	defer l.nameMu.Unlock()
	if err := l.checkNameLocked(name, p.id); err != nil {
		return err
	}
	p.mu.Lock()
	p.name = name
	p.mu.Unlock()
	return nil
}

// listedPane は、kisui pane のコマンドが指すペイン 1 つ。ターミナルと、自分の場所を持つ、ターミナルでない欄（extraPane。Over の
// あるものは、そのターミナルの中のものなので入れない）。
type listedPane struct {
	id, wsID, name string
	kind, path     string // panecmd.PaneInfo の Kind と Path
	ancestors      []paneOrigin
	prog           *apphost.Program
}

// listedPanes は、この serve のペインの全部。
func (s *Server) listedPanes() []listedPane {
	var out []listedPane
	for _, p := range s.panes.all() {
		out = append(out, listedPane{id: p.id, wsID: p.wsID, name: p.getName(), kind: panecmd.KindTerminal, path: "", ancestors: p.ancestors, prog: p.prog})
	}
	s.ws.mu.Lock()
	defer s.ws.mu.Unlock()
	for wsID, st := range s.ws.reg {
		for _, e := range st.extras {
			if e.Over != "" {
				continue
			}
			kind := e.Kind
			if kind == kindApp {
				kind = e.App
			}
			out = append(out, listedPane{id: e.ID, wsID: wsID, name: "", kind: kind, path: e.Path, ancestors: e.Ancestors, prog: s.programOf(e)})
		}
	}
	return out
}

// findPane は、名前か id が target のペインを返す。名前は付けるときに重ならないようにしているが、引き継ぎで受け取った名前は
// 重なることがあるので、2 つ以上に当たれば（名前と別のペインの id に当たるときも）断る。
// kisui pane のほかのペインを指す操作（送る・閉じる・読むなど）が使う。
func (s *Server) findPane(target string) (listedPane, error) {
	var found []listedPane
	for _, p := range s.listedPanes() {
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
// （panereach.go。自分と、自分が作ったペインの先。設定で広げていれば全部）を、ワークスペースを作った順に、
// その中は、ターミナル、ターミナルでない欄の順に、それぞれ作った順（id の順）にして返す。self は頼んだターミナル。Window のワークスペース（Workspace・WorkspaceName）は、
// Window が最後に知らせたもの（gws.go。Window が閉じていても出す。知らされていなければ空）。
func (s *Server) paneList(caller paneOrigin, self string) []panecmd.PaneInfo {
	type tab struct {
		seq  int
		name string
		gws  gwsRef
	}
	tabs := map[string]tab{}
	s.ws.mu.Lock()
	for id, st := range s.ws.reg {
		name := st.label
		// 名前をつけていないタブは、フォルダの名前（フォーカスしているペインの cwd から求めたもの。Window の帯と同じ）
		if x := s.ws.list[id]; name == "" && x != nil && x.Name != nil {
			name = *x.Name
		}
		tabs[id] = tab{seq: st.seq, name: name, gws: st.gws}
	}
	s.ws.mu.Unlock()
	out := []panecmd.PaneInfo{}
	for _, x := range s.listedPanes() {
		if !s.canReach(caller, x) {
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
		// このマシンのペインのうち、このペインを作った側（系譜。panereach.go）
		for _, o := range x.ancestors {
			if o.Server == "" {
				p.OpenedFrom = append(p.OpenedFrom, o.Pane)
			}
		}
		tab := tabs[p.Tab]
		p.TabName, p.Workspace, p.WorkspaceName = tab.name, tab.gws.ID, tab.gws.Name
		out = append(out, p)
	}
	seq := func(p panecmd.PaneInfo) int {
		if x, ok := tabs[p.Tab]; ok {
			return x.seq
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
		return cmp.Or(termIDNum(a.ID)-termIDNum(b.ID), extraIDNum(a.ID)-extraIDNum(b.ID))
	})
	return out
}
