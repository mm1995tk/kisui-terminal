import { describe, expect, it } from "vitest";

import type { Row, TabItem } from "../../../../features/workspaces/rows.ts";
import { createSwitcherColumns } from "./switcherColumns.ts";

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
