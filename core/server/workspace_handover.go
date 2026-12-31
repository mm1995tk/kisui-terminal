package server

// 引き継ぎ（handover.go）で、ワークスペースを次の serve に渡す。

import (
	"maps"
	"slices"
)

// pause は何もしない。ワークスペースを変える仕事は、opMu で止まっている。
func (w *wsManager) pause(*undoList) error { return nil }

// collect はワークスペース。
func (w *wsManager) collect(st *handoverState, _ *fdList, _ []string) error {
	w.mu.Lock()
	st.NextWorkspace, st.NextExtra, st.Focus = w.next, w.nextExtra, w.focus
	for _, x := range w.reg {
		hw := handoverWS{
			ID:        x.id,
			Seq:       x.seq,
			Focus:     x.focus,
			FocusTerm: x.focusTerm,
			Folder:    x.folder,
			Label:     x.label,
			Shell:     x.shell,
			Gws:       x.gws,
			Layout:    x.layout,
			Places:    maps.Clone(x.places),
			Extras:    slices.Clone(x.extras),
			AppPaths:  nil,

			ExtraAncestors: nil,
		}
		for _, e := range x.extras {
			if len(e.Ancestors) > 0 {
				if hw.ExtraAncestors == nil {
					hw.ExtraAncestors = map[string][]paneOrigin{}
				}
				hw.ExtraAncestors[e.ID] = e.Ancestors
			}
			if e.EnvPath != "" {
				if hw.AppPaths == nil {
					hw.AppPaths = map[string]string{}
				}
				hw.AppPaths[e.ID] = e.EnvPath
			}
		}
		st.Workspaces = append(st.Workspaces, hw)
	}
	w.mu.Unlock()
	slices.SortFunc(st.Workspaces, func(a, b handoverWS) int { return a.Seq - b.Seq })
	return nil
}

// adopt はワークスペースを作り直す。
func (w *wsManager) adopt(st *handoverState, _ *fdTable) error {
	w.next, w.nextExtra, w.focus = st.NextWorkspace, st.NextExtra, st.Focus
	for _, hw := range st.Workspaces {
		x := &wsState{
			id:        hw.ID,
			seq:       hw.Seq,
			focus:     hw.Focus,
			focusTerm: hw.FocusTerm,
			folder:    hw.Folder,
			label:     hw.Label,
			shell:     hw.Shell,
			gws:       hw.Gws,
			extras:    w.contents.knownExtras(hw.Extras),
			places:    maps.Clone(hw.Places),
			layout:    oldLayout(hw.Layout),
		}
		for i, e := range x.extras {
			x.extras[i].EnvPath = hw.AppPaths[e.ID]
			x.extras[i].Ancestors = hw.ExtraAncestors[e.ID]
		}
		w.reg[x.id] = x
	}
	return nil
}

// resume は、引き継いだワークスペースの一覧を作る。
func (w *wsManager) resume() { w.recompute() }

// release は何もしない。ワークスペースは fd を持たない。
func (w *wsManager) release() {}

// relaunch は、App のペイン id の始め方を戻す（始め方は、待っているプログラムと一緒に渡される。handoverAppRun）。
func (w *wsManager) relaunch(wsID, id string, launch appLaunch) {
	w.mu.Lock()
	defer w.mu.Unlock()
	x := w.reg[wsID]
	if x == nil {
		return
	}
	for i := range x.extras {
		if x.extras[i].ID == id {
			x.extras[i].Launch = &launch
		}
	}
}
