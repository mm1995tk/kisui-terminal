// Workspace switcher（create_switcher.ts）の 2 つの列：キーが効いている列と、右の列で選んでいるタブ。
import { createMemo, createSignal, untrack } from "solid-js";

import type { Row, TabItem } from "../../../../features/workspaces/rows.ts";
import { moveRow } from "../../../../features/sessions/machine_list.ts";

/** キーが効いている列（左がワークスペース、右がそのタブ） */
type Col = "ws" | "tab";

/**
 * 列とタブの選択を持つ。selected は、左で選んでいるワークスペース。
 * タブの列に移れるのは、そのワークスペースにタブがあるときだけ（col が "tab" のままでも、タブが無ければ左にいるものとして扱う）。
 * 右の列で選んでいるタブは、そのワークスペースに無い key なら、出しているタブ、それも無ければ先頭を選んでいるものとする。
 */
export function createSwitcherColumns(
  selected: () => Row | undefined,
  initial: Col = "ws",
) {
  const [tabSel, setTabSel] = createSignal<string | undefined>();
  const tabs = (): readonly TabItem[] => selected()?.tabs.items ?? [];
  // 初めの列は、開いた時点でタブがあるときだけ右にする。タブが無いのに "tab" で始めると、あとで左側の列で、タブのあるワークスペースを選んだ瞬間に、キーが右の列へ勝手に移る
  const [col, setCol] = createSignal<Col>(
    initial === "tab" && untrack(tabs).length > 0 ? "tab" : "ws",
  );
  /** いまキーが効いている列 */
  const activeCol = (): Col =>
    col() === "tab" && tabs().length > 0 ? "tab" : "ws";
  const tabIndex = createMemo((): number => {
    const items = tabs();
    if (items.length === 0) return -1;
    const at = (k: string | undefined) => items.findIndex((t) => t.key === k);
    return Math.max(
      0,
      at(tabSel()) >= 0 ? at(tabSel()) : at(selected()?.tabs.shown),
    );
  });
  /** 右の列で選んでいるタブ（タブが無ければ undefined） */
  const selectedTab = (): TabItem | undefined => tabs()[tabIndex()];
  return {
    tabs,
    activeCol,
    selectedTab,
    /** ワークスペースの列へ移る */
    toWs: () => setCol("ws"),
    /** タブの列へ移る（タブが無ければ移らない） */
    toTabs: () => {
      if (tabs().length > 0) setCol("tab");
    },
    /** タブの列で、選ぶタブを動かす（next・prev は、端では反対の端へ回る） */
    moveTab: (to: "next" | "prev" | "first" | "last") =>
      setTabSel(tabs()[moveRow(tabIndex(), to, tabs().length)]?.key),
    /** タブを選んで、タブの列へ移る */
    pickTab: (key: string) => {
      setTabSel(key);
      setCol("tab");
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const tab = (key: string): TabItem => ({ key, title: key }) as TabItem;
  const row = (shown: string | undefined, ...keys: string[]): Row =>
    ({ tabs: { items: keys.map(tab), shown } }) as unknown as Row;

  describe("Workspace switcher の初めの列（#454）", () => {
    it("指定が無ければ、左のワークスペースの列", () => {
      const c = createSwitcherColumns(() => row("b", "a", "b"));
      expect(c.activeCol()).toBe("ws");
    });

    it("tab を指すと、右のタブの列にキーを置き、今出しているタブを選んでいる", () => {
      const c = createSwitcherColumns(() => row("b", "a", "b", "c"), "tab");
      expect(c.activeCol()).toBe("tab");
      expect(c.selectedTab()?.key).toBe("b");
    });

    it("tab を指して、タブの無いワークスペースで開いたら、あとでタブのあるワークスペースを選んでも、左側の列のまま", () => {
      let cur = row(undefined);
      const c = createSwitcherColumns(() => cur, "tab");
      expect(c.activeCol()).toBe("ws");
      cur = row("b", "a", "b");
      expect(c.activeCol()).toBe("ws");
    });

    it("tab を指しても、タブが無いワークスペースでは左のまま（操作できなくならない）", () => {
      const c = createSwitcherColumns(() => row(undefined), "tab");
      expect(c.activeCol()).toBe("ws");
      expect(c.selectedTab()).toBeUndefined();
      const none = createSwitcherColumns(() => undefined, "tab");
      expect(none.activeCol()).toBe("ws");
      expect(none.selectedTab()).toBeUndefined();
    });
  });
}
