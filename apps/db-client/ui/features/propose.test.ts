import { describe, expect, it } from "vitest";

import type {
  DbProposeReport,
  DbProposeRequest,
} from "#desktop/infrastructure/rpc/protocol.ts";
import { addPage } from "#desktop/features/workspaces/membership.ts";
import {
  addEmptyWorkspace,
  dbTabsOf,
  EMPTY_GWS,
  type DbRef,
  type GwsState,
  type TabRef,
} from "#desktop/features/workspaces/model.ts";
import { proposeTab, replaceable } from "./propose.ts";
import { createDbPropose } from "./proposeController.ts";

const dbTab = (
  id: string,
  target: string,
  connection: string,
  variant?: string,
): DbRef => ({
  kind: "db",
  id,
  target,
  connection,
  ...(variant ? { variant } : {}),
});

describe("kisui db propose の書く先のタブ", () => {
  const tabs: TabRef[] = [
    { kind: "browser", id: "b1" },
    dbTab("d1", "a", "shop", "dev"),
    dbTab("d2", "a", "shop", "prod"),
    dbTab("d3", "a", "shop", "prod"),
    dbTab("d4", "b", "shop", "prod"),
    dbTab("d5", "a", "local"),
  ];

  it("マシン・接続・変種が同じ DB のタブ。変種の無い接続は、変種の無いタブ", () => {
    expect(proposeTab(tabs, undefined, "a", "shop", "dev")?.id).toBe("d1");
    expect(proposeTab(tabs, undefined, "b", "shop", "prod")?.id).toBe("d4");
    expect(proposeTab(tabs, undefined, "a", "local")?.id).toBe("d5");
  });

  it("2 つ以上あれば、今出しているタブ。出していなければ並びの最初", () => {
    expect(proposeTab(tabs, "d3", "a", "shop", "prod")?.id).toBe("d3");
    expect(proposeTab(tabs, "d1", "a", "shop", "prod")?.id).toBe("d2");
    expect(proposeTab(tabs, undefined, "a", "shop", "prod")?.id).toBe("d2");
  });

  it("別のマシン・別の変種・変種の有り無しが違うタブは選ばない", () => {
    expect(proposeTab(tabs, undefined, "c", "shop", "prod")).toBeUndefined();
    expect(proposeTab(tabs, undefined, "a", "shop", "stg")).toBeUndefined();
    expect(proposeTab(tabs, undefined, "a", "shop")).toBeUndefined();
    expect(proposeTab(tabs, undefined, "a", "local", "dev")).toBeUndefined();
  });
});

describe("入力欄の SQL を聞かずに替えてよいか", () => {
  it("空・空白だけ・もう同じ SQL なら聞かない。違う SQL があれば聞く", () => {
    expect(replaceable("", "SELECT 1")).toBe(true);
    expect(replaceable(" \n\t", "SELECT 1")).toBe(true);
    expect(replaceable("SELECT 1", "SELECT 1")).toBe(true);
    expect(replaceable("SELECT 2", "SELECT 1")).toBe(false);
  });
});

describe("kisui db propose の頼み", () => {
  const rq = (
    id: string,
    sql: string,
    variant: string | undefined = "prod",
  ): DbProposeRequest => ({
    id,
    connection: "shop",
    sql,
    ...(variant ? { variant } : {}),
  });

  function setup(opts: { current?: string | null } = {}) {
    let gws: GwsState = addEmptyWorkspace(EMPTY_GWS, "", "g1");
    gws = addEmptyWorkspace(gws, "", "g2");
    gws = addPage(gws, "g1", dbTab("d1", "a", "shop", "prod"));
    gws = addPage(gws, "g2", dbTab("d9", "a", "shop", "dev"));
    let current: string | null =
      opts.current === undefined ? "g1" : opts.current;
    const drafts: Record<string, string> = {};
    const toasts: string[] = [];
    let focused = 0;
    let n = 0;
    const p = createDbPropose({
      currentGws: () => gws.list.find((g) => g.id === current),
      setGws: (f) => {
        gws = f(gws);
      },
      shownDbTab: () => undefined,
      refOf: (id) => dbTabsOf(gws).find((r) => r.id === id),
      draftOf: (id) => drafts[id] ?? "",
      setDraft: (id, sql) => {
        drafts[id] = sql;
      },
      labelOf: (t) => `machine ${t}`,
      showToast: (text) => toasts.push(text),
      focusTerminal: () => {
        focused++;
      },
      newId: () => `new${++n}`,
    });
    return {
      p,
      drafts,
      toasts,
      focused: () => focused,
      gws: () => gws,
      setGws: (f: (g: GwsState) => GwsState) => {
        gws = f(gws);
      },
      setCurrent: (id: string | null) => {
        current = id;
      },
    };
  }
  /** 約束が進むのを待つ（聞く Dialog が出るまで）。 */
  const tick = () => new Promise((r) => setTimeout(r, 0));
  const tabsOf = (s: GwsState, gid: string) =>
    s.list
      .find((g) => g.id === gid)
      ?.tabs.map((r) => (r.kind === "db" ? r.id : ""));

  it("今のワークスペースの同じ接続のタブの、空の入力欄には、聞かずに書く", async () => {
    const t = setup();
    expect(await t.p.propose("a", rq("x1", "SELECT 1"))).toStrictEqual({
      status: "written",
    });
    expect(t.drafts).toStrictEqual({ d1: "SELECT 1" });
    expect(t.p.proposeAsk()).toBeNull();
    expect(t.toasts.length).toBe(1);
    expect(t.toasts[0]!).toMatch(/shop \(prod\)/);
    expect(t.toasts[0]!).toMatch(/machine a/);
    // タブは増えず、キーの行き先も変えない
    expect(tabsOf(t.gws(), "g1")).toStrictEqual(["d1"]);
    expect(t.focused()).toBe(0);
  });

  it("同じ接続のタブが今のワークスペースに無ければ、新しく開いて書く（ほかのワークスペースのタブは使わない）", async () => {
    const t = setup();
    expect(await t.p.propose("a", rq("x1", "SELECT 1", "dev"))).toStrictEqual({
      status: "written",
    });
    expect(tabsOf(t.gws(), "g1")).toStrictEqual(["d1", "new1"]);
    expect(dbTabsOf(t.gws()).find((r) => r.id === "new1")).toStrictEqual(
      dbTab("new1", "a", "shop", "dev"),
    );
    expect(t.drafts).toStrictEqual({ new1: "SELECT 1" });
    // 別のマシンの同じ名前の接続も、別のタブ。変種の無い接続のタブには variant を付けない
    await t.p.propose("b", rq("x2", "SELECT 2", ""));
    expect(dbTabsOf(t.gws()).find((r) => r.id === "new2")).toStrictEqual(
      dbTab("new2", "b", "shop"),
    );
  });

  it("入力欄に SQL があれば人に聞き、上書きを許されたら書く", async () => {
    const t = setup();
    t.drafts.d1 = "SELECT old";
    const done = t.p.propose("a", rq("x1", "SELECT new"));
    await tick();
    expect(t.p.proposeAsk()).toStrictEqual({
      tab: "d1",
      connection: "shop (prod)",
      machine: "machine a",
      current: "SELECT old",
      sql: "SELECT new",
    });
    expect(t.drafts.d1).toBe("SELECT old");
    t.p.replyPropose(true);
    expect(await done).toStrictEqual({ status: "written" });
    expect(t.drafts.d1).toBe("SELECT new");
    expect(t.p.proposeAsk()).toBeNull();
    expect(t.focused()).toBe(1);
  });

  it("人が断ったら、書かずに declined を返す", async () => {
    const t = setup();
    t.drafts.d1 = "SELECT old";
    const done = t.p.propose("a", rq("x1", "SELECT new"));
    await tick();
    t.p.replyPropose(false);
    expect(await done).toStrictEqual({ status: "declined" });
    expect(t.drafts.d1).toBe("SELECT old");
    expect(t.toasts).toStrictEqual([]);
    expect(t.p.proposeAsk()).toBeNull();
  });

  it("もう同じ SQL が入っていれば、聞かない", async () => {
    const t = setup();
    t.drafts.d1 = "SELECT 1";
    expect(await t.p.propose("a", rq("x1", "SELECT 1"))).toStrictEqual({
      status: "written",
    });
    expect(t.p.proposeAsk()).toBeNull();
  });

  it("頼みは 1 つずつ扱う：前の頼みが書いた SQL を、次の頼みは上書きとして聞く", async () => {
    const t = setup();
    const first = t.p.propose("a", rq("x1", "SELECT 1"));
    const second = t.p.propose("a", rq("x2", "SELECT 2"));
    expect(await first).toStrictEqual({ status: "written" });
    await tick();
    expect(t.p.proposeAsk()?.current).toBe("SELECT 1");
    expect(t.p.proposeAsk()?.sql).toBe("SELECT 2");
    t.p.replyPropose(true);
    expect(await second).toStrictEqual({ status: "written" });
    expect(t.drafts.d1).toBe("SELECT 2");
  });

  it("聞いている途中で取り下げられたら、Dialog を閉じて書かない。次の頼みは続ける", async () => {
    const t = setup();
    t.drafts.d1 = "SELECT old";
    const first = t.p.propose("a", rq("x1", "SELECT 1"));
    const second = t.p.propose("a", rq("x2", "SELECT 2"));
    const third = t.p.propose("a", rq("x3", "SELECT 3"));
    await tick();
    // 別のマシンの同じ id・もう無い id の取り下げは、何もしない
    t.p.cancelPropose("b", "x1");
    t.p.cancelPropose("a", "nope");
    expect(t.p.proposeAsk()?.sql).toBe("SELECT 1");
    // 順番を待っている頼みの取り下げ
    t.p.cancelPropose("a", "x2");
    t.p.cancelPropose("a", "x1");
    expect("error" in ((await first) as DbProposeReport)).toBeTruthy();
    expect("error" in ((await second) as DbProposeReport)).toBeTruthy();
    await tick();
    expect(t.p.proposeAsk()?.sql).toBe("SELECT 3");
    expect(t.drafts.d1).toBe("SELECT old");
    t.p.replyPropose(true);
    expect(await third).toStrictEqual({ status: "written" });
    expect(t.drafts.d1).toBe("SELECT 3");
    // 済んだ頼みの取り下げは、何もしない
    t.p.cancelPropose("a", "x3");
    expect(t.drafts.d1).toBe("SELECT 3");
  });

  it("マシンとの接続が切れたら、そのマシンの頼みだけを取り下げる（聞く Dialog を残さない）", async () => {
    const t = setup();
    t.drafts.d1 = "SELECT old";
    const first = t.p.propose("a", rq("x1", "SELECT 1"));
    const second = t.p.propose("a", rq("x2", "SELECT 2"));
    const other = t.p.propose("b", rq("x1", "SELECT 3", ""));
    await tick();
    expect(t.p.proposeAsk()?.sql).toBe("SELECT 1");
    t.p.withdrawProposesWhere((target) => target === "a");
    expect("error" in ((await first) as DbProposeReport)).toBeTruthy();
    expect("error" in ((await second) as DbProposeReport)).toBeTruthy();
    expect(await other).toStrictEqual({ status: "written" });
    expect(t.p.proposeAsk()).toBeNull();
    expect(t.drafts.d1).toBe("SELECT old");
  });

  it("聞いている間にタブが閉じられたら、書かずに理由を返す", async () => {
    const t = setup();
    t.drafts.d1 = "SELECT old";
    const done = t.p.propose("a", rq("x1", "SELECT new"));
    await tick();
    t.setGws((s) => ({
      list: s.list.map((g) => ({ ...g, tabs: [] })),
    }));
    t.p.replyPropose(true);
    expect("error" in ((await done) as DbProposeReport)).toBeTruthy();
    expect(t.drafts.d1).toBe("SELECT old");
  });

  it("今のワークスペースが無ければ、理由を返す", async () => {
    const t = setup({ current: null });
    expect(
      "error" in (await t.p.propose("a", rq("x1", "SELECT 1"))),
    ).toBeTruthy();
    expect(t.drafts).toStrictEqual({});
  });
});
