// Pane を前に出してキーを向ける。別の Tab・別のワークスペースの Pane でも、その Tab へ移る。`kisui pane focus` と、OS の通知の
// クリック・リーダーの `i g` が使う。画面にも Tauri にも触らない。
import { untrack, type Accessor } from "solid-js";

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { TermGroups } from "../serve_panes/term_groups.ts";
import type { GwsState } from "./model.ts";
import type { Row } from "./rows.ts";
import type { Tabs } from "./tabs/controller.ts";
import { tabEntries } from "./tabs/reachable_tabs.ts";

/** Machine target の Terminal tab ws の Pane id を前に出し、キーを向ける。その Tab か Pane がもう無ければ、何もせず false。 */
export type ShowPane = (target: string, ws: WorkspaceId, id: string) => boolean;

export function createShowPane(deps: {
  /** Machine ごとの Terminal tab の Pane の並び（sessions/controller.ts の termGroups） */
  termGroups: ReadonlyMap<string, TermGroups>;
  gws: Accessor<GwsState>;
  /** Sidebar の行（workspaces/controller.ts の rows） */
  rows: Accessor<readonly Row[]>;
  tabs: Pick<Tabs, "activateTab">;
  terminals: {
    zoomWs(target: string, id: WorkspaceId, on: boolean | "toggle"): boolean;
  };
}): ShowPane {
  return (target, ws, id) => {
    const g = deps.termGroups.get(target)?.get(ws);
    const entry = tabEntries(untrack(deps.gws), untrack(deps.rows)).find(
      (e) => e.ref.kind === "term" && e.target === target && e.id === ws,
    );
    if (!g || !entry) return false;
    // 隠している間は、隠れている Pane は動けないので、戻す（Tab の Dialog で Pane を選ぶときと同じ）
    if (g.activeId !== id) deps.terminals.zoomWs(target, ws, false);
    if (!g.activatePane(id)) return false;
    deps.tabs.activateTab(entry.gws.id, entry.ref);
    return true;
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { REVIEW, rowsWith, state } =
    await import("../../../tests/support/window_commands.ts");

  /** review の build のタブに、ペイン p1（今のもの）と p2 がある。したことを calls に覚える。 */
  function setup(rows = rowsWith()) {
    const calls: unknown[][] = [];
    const group = {
      activeId: "p1",
      activatePane: (id: string) => {
        calls.push(["activatePane", id]);
        return id !== "gone";
      },
    };
    const show = createShowPane({
      termGroups: new Map([["build", { get: () => group }]]) as never,
      gws: () => state,
      rows: () => rows,
      tabs: { activateTab: (gid, ref) => calls.push(["show", gid, ref]) },
      terminals: {
        zoomWs: (...args) => {
          calls.push(["zoom", ...args]);
          return false;
        },
      },
    });
    return { show, calls };
  }

  it("別のワークスペースのペインも、そのタブを出して、キーを向ける。隠れているペインなら、先に全部のペインを戻す", () => {
    const shown = ["show", REVIEW, state.list[1].tabs[0]];
    const other = setup();
    expect(other.show("build", "wbuild", "p2")).toBe(true);
    expect(other.calls).toStrictEqual([
      ["zoom", "build", "wbuild", false],
      ["activatePane", "p2"],
      shown,
    ]);
    const now = setup();
    now.show("build", "wbuild", "p1");
    expect(now.calls).toStrictEqual([["activatePane", "p1"], shown]);
  });

  it("マシン・タブ・ペインがもう無い、タブがサイドバーに出ていないなら、タブを移さずに false", () => {
    const { show, calls } = setup();
    expect(show("off", "wbuild", "p1")).toBe(false);
    expect(show("build", "wclosed", "p1")).toBe(false);
    expect(show("build", "wbuild", "gone")).toBe(false);
    expect(calls.some((c) => c[0] === "show")).toBe(false);
    expect(setup([]).show("build", "wbuild", "p1")).toBe(false);
  });
}
