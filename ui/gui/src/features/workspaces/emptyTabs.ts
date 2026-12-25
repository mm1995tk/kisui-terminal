// 空のタブ（まだ Pane の無いタブ）を作り、中に作る Pane の種類とマシンを選ぶ操作。
//
// - 「新しいタブ」（サイドバーの「+」・リーダーの n・Workspace switcher の n）は、どれも空のタブを作るだけで、何も選ばせない。
//   種類とマシンは、空のタブの画面（ui/main-window/content/EmptyTab.tsx）で選ぶ。
// - 種類を決めると、その種類の Pane を作り、空のタブを、同じ場所でその種類のタブに替える（model.ts の fillEmpty）。作れなかった・
//   選ぶ Dialog をやめたときは、空のタブのまま残る。
// - マシンは Pane ごとに決まる。空のタブで選んだマシンは、これから作る Pane のもので、タブのものではない。
//
// 画面にも Tauri にも触らない。
import { batch, untrack } from "solid-js";

import type { What } from "#apps/terminal/features/paneMap.ts";
import type { DbTabs } from "#apps/db/features/controller.ts";
import type { Sessions } from "../sessions/controller.ts";
import { T } from "../../i18n/index.ts";
import type { Workspaces } from "./controller.ts";
import {
  addEmptyTab,
  browserKey,
  emptyKey,
  emptyTabOf,
  fillEmpty,
  gwsOfTab,
  newEmptyTabId,
  repTerm,
  setEmptyTarget,
  type EmptyRef,
} from "./model.ts";
import type { Tabs } from "./tabs/controller.ts";

/** 空のタブに作れる Pane の種類。ペインの Dialog で隣に足せるもの（What）のうち、新しく作るもの。 */
export type NewPaneKind = Exclude<What, "tab">;

/** Pane を作るマシンの候補 1 つ。up が false なら、選んだあとで接続が切れた（今は作れない）。 */
export interface MachineChoice {
  target: string;
  label: string;
  color: string;
  up: boolean;
}

/** createEmptyTabs が返す持ち物。 */
export type EmptyTabs = ReturnType<typeof createEmptyTabs>;

/** 空のタブの操作を作る。Solid の所有者の中で呼ぶ。 */
export function createEmptyTabs(deps: {
  sessions: Pick<Sessions, "colors" | "labelOf" | "states">;
  workspaces: Pick<
    Workspaces,
    "gws" | "setGws" | "focus" | "creatable" | "currentTarget" | "cannot"
  >;
  tabs: Pick<
    Tabs,
    "activateTab" | "newTerminalTabOn" | "newBrowserTab" | "closePage"
  >;
  db: Pick<DbTabs, "openPicker">;
  /** 内蔵ブラウザを使えるか */
  browser: boolean;
}) {
  const { gws, setGws } = deps.workspaces;

  /** 作れる種類（上から）。内蔵ブラウザを使わないときは、ブラウザとシークレットのブラウザが無い */
  const kinds: readonly NewPaneKind[] = deps.browser
    ? ["terminal", "browser", "incognito", "db"]
    : ["terminal", "db"];

  /**
   * ワークスペース gid の一番後ろに、空のタブを足す（出すタブは変えない）。target は、Pane を作るマシンとして選んでおくもの。
   * 足したタブの key を返す。ワークスペースが無ければ undefined。
   */
  function add(gid: string, target?: string): string | undefined {
    if (!untrack(gws).list.some((g) => g.id === gid)) return undefined;
    const ref: EmptyRef = {
      kind: "empty",
      id: newEmptyTabId(),
      ...(target === undefined ? {} : { target }),
    };
    setGws((s) => addEmptyTab(s, gid, ref));
    return emptyKey(ref.id);
  }

  /** ワークスペース gid に空のタブを足して出し、キーを向ける（add と同じ引数）。 */
  function open(gid: string, target?: string): void {
    const key = add(gid, target);
    const ref = untrack(gws)
      .list.find((g) => g.id === gid)
      ?.tabs.find((r) => r.kind === "empty" && emptyKey(r.id) === key);
    if (ref) deps.tabs.activateTab(gid, ref);
  }

  const choiceOf = (target: string): MachineChoice => ({
    target,
    label: deps.sessions.labelOf(target),
    color: deps.sessions.colors()[target] ?? "",
    up: deps.sessions.states()[target]?.kind === "connected",
  });

  /** Pane を作れるマシン（つながっているもの）。 */
  const machines = (): MachineChoice[] =>
    deps.workspaces.creatable().map((m) => choiceOf(m.target));

  /**
   * 空のタブ id の Pane を作るマシン。選んだマシンがあれば、切れていてもそれ（黙ってほかのマシンに替えない）。選んでいなければ、
   * そのワークスペースで最後に使ったターミナルのマシン、無ければ今いるマシン、それも無ければ最初のつながっているマシン。
   * つながっているマシンが 1 つも無ければ undefined。
   */
  function machineOf(id: string): MachineChoice | undefined {
    const chosen = emptyTabOf(gws(), id)?.target;
    if (chosen !== undefined) return choiceOf(chosen);
    const all = machines();
    const g = gwsOfTab(gws(), emptyKey(id));
    const up = (t: string) => all.some((m) => m.target === t);
    const want = [
      g && repTerm(g, deps.workspaces.focus(), up)?.target,
      deps.workspaces.currentTarget(),
    ].find((t) => t != null && up(t));
    return all.find((m) => m.target === want) ?? all[0];
  }

  /** 空のタブ id の Pane を作るマシンを選ぶ。 */
  const setMachine = (id: string, target: string): void =>
    void setGws((s) => setEmptyTarget(s, id, target));

  /** ターミナルを作っている途中の空のタブ。続けて押しても、2 つ作らない */
  const making = new Set<string>();

  /**
   * 空のタブ id に、種類 kind の Pane を作る。作れたら、空のタブは、その種類のタブに替わる。DB は、接続を選ぶ Dialog を出し、選んだら替わる
   * （どのマシンの DB かは、接続で決まる）。
   */
  async function fill(id: string, kind: NewPaneKind): Promise<void> {
    const g = gwsOfTab(untrack(gws), emptyKey(id));
    const ref = emptyTabOf(untrack(gws), id);
    if (!g || !ref || making.has(id)) return;
    if (kind === "db") {
      deps.db.openPicker(g.id, (s, key) => fillEmpty(s, id, key));
      return;
    }
    const m = untrack(() => machineOf(id));
    if (kind === "terminal") {
      if (!m) {
        deps.workspaces.cannot(
          T("cannot.workspace.title"),
          T("cannot.workspace.text"),
        );
        return;
      }
      making.add(id);
      try {
        await deps.tabs.newTerminalTabOn(g.id, m.target, ref.name, (s, key) =>
          fillEmpty(s, id, key),
        );
      } finally {
        making.delete(id);
      }
      return;
    }
    if (!deps.browser) return;
    batch(() => {
      // 開いたところ（リモートの localhost をどのマシンの中継で開くか）は、選んだマシン。選んでいなければ、ふだんの決め方
      const tab = deps.tabs.newBrowserTab(
        g,
        kind === "incognito",
        ref.target === undefined ? undefined : { target: ref.target, ws: "" },
      );
      setGws((s) => fillEmpty(s, id, browserKey(tab)));
    });
  }

  /** 空のタブ id を閉じる（失うものが無いので、聞かない）。 */
  function close(id: string): void {
    const ref = emptyTabOf(untrack(gws), id);
    if (ref) void deps.tabs.closePage(ref);
  }

  return { kinds, add, open, machines, machineOf, setMachine, fill, close };
}
