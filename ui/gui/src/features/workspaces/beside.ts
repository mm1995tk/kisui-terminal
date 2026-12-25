// 今出している Tab に、種類の違う Pane を並べる・外す操作（#753）。並びの記録は mixed.ts、今出している Tab の Pane は tabPanes.ts。
//
// - 足すもの（What）は、新しいターミナル・ブラウザのページ・DB と、同じワークスペースの別の Tab の中身。
// - ターミナルの Pane をターミナルに分けるときは、今までどおり、そのターミナルのタブを分ける（tabPanes の split）。ページや DB の隣に
//   ターミナルを足すときは、同じマシンに新しいターミナルのタブを作って並べる。
// - Detached Window に出しているタブは、並べない（中身を描いているのが別の Window のため）。
//
// 画面にも Tauri にも触らない。
import { batch, createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { PaneLayout, SplitDir } from "#base/panes/tree.ts";
import type { BrowserTabs } from "#apps/browser/features/tabsStore.ts";
import type { DbTabs } from "#apps/db/features/controller.ts";
import type { Beside, What } from "#apps/terminal/features/paneMap.ts";
import type { Workspaces } from "./controller.ts";
import {
  displayTabOf,
  joinTab,
  leafRef,
  leaveTab,
  paneOfKey,
} from "./mixed.ts";
import {
  browserKey,
  gwsOfTerm,
  refKey,
  type GwsState,
  type TabRef,
} from "./model.ts";
import type { TabPanes } from "./tabPanes.ts";
import type { Tabs } from "./tabs/controller.ts";

/** createBeside が返す持ち物。 */
export type BesideTab = ReturnType<typeof createBeside>;

/** 並べる・外す操作を作る。Solid の所有者の中で呼ぶ。 */
export function createBeside(deps: {
  workspaces: Pick<Workspaces, "gws" | "setGws" | "currentGws" | "rows">;
  browserTabs: Pick<BrowserTabs, "tabs">;
  tabs: Pick<Tabs, "newBrowserTab" | "newTerminalTabBeside">;
  db: Pick<DbTabs, "openPicker">;
  tabPanes: Pick<
    TabPanes,
    "shown" | "treeOf" | "split" | "setZoom" | "activate"
  >;
  /** 内蔵ブラウザを使えるか */
  browser: boolean;
  /** タブを Detached Window に出しているか */
  detached: (ref: TabRef) => boolean;
  cannot: (title: string, text: string) => void;
  /** キーを向けている Pane にキーを向ける */
  focusTerminal: () => void;
}) {
  const { workspaces, tabPanes, cannot } = deps;

  /** 別の Tab の中身を選ぶ Dialog を出している（並べる場所） */
  const [picking, setPicking] = createSignal<{
    gid: string;
    leaf: string;
    dir: SplitDir;
  } | null>(null);

  /** 今出している Tab の Pane leaf の中身。 */
  const refAt = (leaf: string) =>
    untrack(tabPanes.shown)?.refs.find((r) => refKey(r) === leafRef(leaf));

  /** 今出している Tab に並べられるか。Detached Window に出していれば、できないことを伝える。 */
  function allowed(): boolean {
    if (!untrack(tabPanes.shown)?.refs.some(deps.detached)) return true;
    cannot(T("cannot.beside.title"), T("cannot.beside.detached"));
    return false;
  }

  /**
   * ワークスペース gid の、中身 ref の Pane leaf の dir の側に、中身の木 sub を並べる書き換え。書き換えるときに leaf がもう無ければ、
   * 並べない（足した中身は、自分だけの Tab のまま）。
   */
  function placing(gid: string, ref: TabRef, leaf: string, dir: SplitDir) {
    return (s: GwsState, sub: PaneLayout): GwsState => {
      // 組でない Tab なら、今の Pane の並びから組を作る
      const plain = untrack(() => tabPanes.treeOf(ref));
      return joinTab(s, gid, { leaf, plain, dir }, sub);
    };
  }

  /** ページ ref のマシンと、そのページを開いたターミナルのタブ（あれば。新しいシェルを、同じフォルダで始めるため） */
  function originOf(ref: TabRef) {
    if (ref.kind === "term") return { target: ref.target, from: ref.ws };
    if (ref.kind === "db") return { target: ref.target };
    const t = untrack(deps.browserTabs.tabs).tabs.find((x) => x.id === ref.id);
    if (!t) return undefined;
    const has = gwsOfTerm(untrack(workspaces.gws), t.target, t.workspace);
    return { target: t.target, ...(has ? { from: t.workspace } : {}) };
  }

  /**
   * 今出している Tab の Pane leaf の dir の側に、what を足してキーを向ける。足せたら、足した Pane のキー。DB と別の Tab の中身は、
   * 選ぶ Dialog を出すだけで undefined を返す（選んだら足す）。
   */
  async function add(
    what: What,
    dir: SplitDir,
    leaf: string,
  ): Promise<string | undefined> {
    const g = untrack(workspaces.currentGws);
    const ref = refAt(leaf);
    if (!g || !ref) return undefined;
    if (what === "terminal" && paneOfKey(leaf))
      return tabPanes.split(dir, leaf);
    if (!allowed()) return undefined;
    // 1 つだけを出していれば、先に全部を戻す（足した Pane が見えないままになるため）
    tabPanes.setZoom(false);
    const place = placing(g.id, ref, leaf, dir);
    switch (what) {
      case "terminal": {
        const o = originOf(ref);
        const key =
          o &&
          (await deps.tabs.newTerminalTabBeside(
            g.id,
            o.target,
            (s, k) => place(s, { pane: k }),
            o.from,
          ));
        return key === undefined ? undefined : shownLeaf(key);
      }
      case "browser":
      case "incognito": {
        if (!deps.browser) return undefined;
        return batch(() => {
          const key = browserKey(
            deps.tabs.newBrowserTab(g, what === "incognito"),
          );
          workspaces.setGws((s) => place(s, { pane: key }));
          return key;
        });
      }
      case "db":
        deps.db.openPicker(g.id, (s, key) => place(s, { pane: key }));
        return undefined;
      case "tab":
        if (choices().length === 0)
          cannot(T("cannot.beside.title"), T("cannot.beside.noTab"));
        else setPicking({ gid: g.id, leaf, dir });
        return undefined;
    }
  }

  /** 中身 key にキーを向け、その Pane のキーを返す（今出している Tab にあるとき）。 */
  function shownLeaf(key: string): string | undefined {
    const ref = untrack(tabPanes.shown)?.refs.find((r) => refKey(r) === key);
    if (!ref || !tabPanes.activate(key)) return undefined;
    deps.focusTerminal();
    return untrack(tabPanes.shown)?.active;
  }

  /** 今出している Tab に並べられる、同じワークスペースの別の Tab の中身（Sidebar の並びの順）。 */
  function choices() {
    const g = workspaces.currentGws();
    const here = new Set(tabPanes.shown()?.refs.map(refKey));
    const out = new Set(g?.tabs.filter(deps.detached).map(refKey));
    return (workspaces.rows().find((r) => r.gws === g?.id)?.tabs.items ?? [])
      .flatMap((t) => t.members ?? [t])
      .filter((t) => t.kind !== "empty" && !here.has(t.key) && !out.has(t.key));
  }

  /** 選ぶ Dialog で中身 key を決めた：頼まれた場所に並べて、キーを向ける。 */
  function choose(key: string) {
    const at = untrack(picking);
    setPicking(null);
    const g = untrack(workspaces.currentGws);
    const ref = g?.tabs.find((r) => refKey(r) === key);
    // 選んでいる間に、ワークスペースか Tab が替わっていたら、何もしない
    const beside = at && refAt(at.leaf);
    if (!at || g?.id !== at.gid || !ref || !beside) return;
    if (!allowed() || deps.detached(ref)) return;
    tabPanes.setZoom(false);
    const place = placing(g.id, beside, at.leaf, at.dir);
    const sub = untrack(() => tabPanes.treeOf(ref));
    workspaces.setGws((s) => place(s, sub));
    shownLeaf(key);
  }

  /** Pane leaf を、自分だけの Tab に出せるか（種類の違う Pane と並んでいるか）。 */
  const canLeave = (leaf: string): boolean => {
    const t = tabPanes.shown();
    return !!t?.mixed && t.refs.some((r) => refKey(r) === leafRef(leaf));
  };

  /**
   * Pane leaf の中身を、自分だけの Tab に出す（Sidebar では、元の Tab のすぐ下）。ターミナルのタブは、分けた Pane ごと出る。
   * 今の Tab を出したままにするので、キーを向けていた中身を出したら、残りの中身にキーを向ける。
   */
  function leave(leaf: string): boolean {
    const g = untrack(workspaces.currentGws);
    const key = leafRef(leaf);
    const d = g && displayTabOf(g, key);
    if (!g || !d?.mixed) return false;
    // Detached Window は中身を全部持ったままなので、並びだけを分けると、片方がどの Window にも出なくなる
    if (d.refs.some(deps.detached)) {
      cannot(T("cannot.leave.title"), T("cannot.leave.detached"));
      return false;
    }
    const stay = d.refs.find((r) => refKey(r) !== key);
    batch(() => {
      const active = untrack(tabPanes.shown)?.active;
      if (stay && active !== undefined && leafRef(active) === key)
        tabPanes.activate(refKey(stay));
      workspaces.setGws((s) => leaveTab(s, g.id, key));
    });
    deps.focusTerminal();
    return true;
  }

  /** ペインの Dialog が使う口 */
  const port: Beside = {
    kinds: deps.browser
      ? ["terminal", "browser", "incognito", "db", "tab"]
      : ["terminal", "db", "tab"],
    add,
    canLeave,
    leave,
  };

  return {
    port,
    picking,
    choices,
    choose,
    cancelPick: () => setPicking(null),
  };
}
