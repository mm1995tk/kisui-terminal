package workspace

// 引き継ぎで、ワークスペースの表を次の serve に渡す形と、受け取った形から作り直すこと。

import (
	"encoding/json"
	"maps"
	"slices"
)

type HandoverWorkspace struct {
	ID  string `json:"id"`
	Seq int    `json:"seq"`
	// Focus・FocusTerm は、フォーカスしているペインと、最後にフォーカスしていたターミナルのペイン（wsState.focus・focusTerm）。
	// 足した項目で、版は上げない（古い serve は送らないので、Window が知らせ直すまで focusSource が選ぶ）
	Focus     string  `json:"focus,omitempty"`
	FocusTerm string  `json:"focusTerm,omitempty"`
	Folder    string  `json:"folder,omitempty"` // フォルダを求める元の、最後に分かっていたパス（wsState.folder）。古い serve は送らない
	Label     string  `json:"label,omitempty"`  // ユーザーがつけた名前（wsState.label）。古い serve は送らない
	Shell     string  `json:"shell,omitempty"`  // Window が最後に渡したシェル（wsState.shell）。古い serve は送らない
	Gws       GwsRef  `json:"gws,omitzero"`     // Window が最後に知らせた Window のワークスペース（wsState.gws）。古い serve は送らない
	Extras    []Extra `json:"extras,omitempty"` // 欄の中から開いた、ターミナルでない欄（wsState.extras）
	// AppPaths は、App のペインの id ごとの PATH（Extra.EnvPath）。足した項目で、版は上げない
	AppPaths map[string]string `json:"appPaths,omitempty"`
	// ExtraAncestors は、Extras のペインの id ごとの系譜（Extra.Ancestors）。足した項目で、版は上げない
	ExtraAncestors map[string][]Origin `json:"extraAncestors,omitempty"`
	// Layout は、欄の並びを serve が持っていた版（#747 より前）の分割の木（place.go の oldLayout）
	Layout json.RawMessage `json:"layout,omitempty"`
	// Places は、足した欄を Window がどこに置くか（wsState.places）。#747 より前の serve は送らない
	Places map[string]Place `json:"places,omitempty"`
}

// HandoverTable は、次の serve に渡す、ワークスペースの表。
type HandoverTable struct {
	// Next と nextExtra は、ワークスペースと、ターミナルでない欄の id に、最後に振った番号
	Next, NextExtra int
	Focus           string
	Workspaces      []HandoverWorkspace // 作った順
}

// Handover は、表を渡す形にする。
func (w *Manager) Handover() HandoverTable {
	w.mu.Lock()
	defer w.mu.Unlock()
	t := HandoverTable{Next: w.next, NextExtra: w.nextExtra, Focus: w.focus, Workspaces: nil}
	for _, x := range w.reg {
		hw := HandoverWorkspace{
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
					hw.ExtraAncestors = map[string][]Origin{}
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
		t.Workspaces = append(t.Workspaces, hw)
	}
	slices.SortFunc(t.Workspaces, func(a, b HandoverWorkspace) int { return a.Seq - b.Seq })
	return t
}

// Adopt はワークスペースを作り直す。
func (w *Manager) Adopt(t HandoverTable) {
	w.next, w.nextExtra, w.focus = t.Next, t.NextExtra, t.Focus
	for _, hw := range t.Workspaces {
		x := &wsState{
			id:        hw.ID,
			seq:       hw.Seq,
			focus:     hw.Focus,
			focusTerm: hw.FocusTerm,
			folder:    hw.Folder,
			label:     hw.Label,
			shell:     hw.Shell,
			gws:       hw.Gws,
			extras:    w.deps.Contents.KnownExtras(hw.Extras),
			places:    maps.Clone(hw.Places),
			layout:    oldLayout(hw.Layout),
		}
		for i, e := range x.extras {
			x.extras[i].EnvPath = hw.AppPaths[e.ID]
			x.extras[i].Ancestors = hw.ExtraAncestors[e.ID]
		}
		w.reg[x.id] = x
	}
}

// Relaunch は、App のペイン id の始め方を戻す（始め方は、待っているプログラムと一緒に渡される。apps.HandedRun）。
func (w *Manager) Relaunch(wsID, id string, launch AppLaunch) {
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
