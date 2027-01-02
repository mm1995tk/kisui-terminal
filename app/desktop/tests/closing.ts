// ワークスペースとタブを閉じる流れ：失うものを聞く → 答えた分だけを kisui serve に閉じさせる → 隣へ移る。
// 聞いてから閉じ終わるまでに中身が変わっても、見せていないものは捨てない（close_consent.ts）。
import { assert, describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { closeAsks } from "../src/features/workspaces/close_ask.ts";
import { addPage, leaveTab } from "../src/features/workspaces/membership.ts";
import { dbKey, termKey } from "../src/features/workspaces/model.ts";
import {
  type F,
  gate,
  joinPanes,
  leafOf,
  onLocal,
  settle,
  start,
  workspaceOf,
} from "./support/features.ts";
import type { Busy, ServeOptions } from "./support/fake_serve.ts";

const key = (ws: string) => termKey(LOCAL, ws);

/** ワークスペース gid に、DB のタブ id を足す */
const addDb = (f: F, gid: string, id: string) =>
  f.workspaces.setGws((s) =>
    addPage(s, gid, { kind: "db", id, target: LOCAL, connection: "main" }),
  );

/** ローカルに、ターミナルのタブ 1 つのワークスペースが ids の数だけある（ga・gb は、初めの 2 つ）。 */
async function open(busy: Busy = {}, more: Partial<ServeOptions> = {}) {
  const ids = more.ids ?? ["a", "b"];
  const closeWait = new Map<string, Promise<void>>();
  const x = await start({
    serves: onLocal(ids, { busy, closeWait, ...more }),
  });
  const { f } = x;
  const serve = x.serve(LOCAL);
  const [ga, gb] = ids.map((id) => workspaceOf(f, id).id) as [string, string];
  return {
    f,
    ga,
    gb,
    busy,
    /** kisui serve に残っているもの */
    left: () => serve.workspaces.map((w) => w.id),
    /** kisui serve に閉じるよう頼んだ回数 */
    closes: () => serve.methods.filter((m) => m === "workspace.close").length,
    /** ターミナルのタブ id を、ワークスペース to の一番後ろへ移す（`kisui tab move --workspace` と同じ） */
    move: (id: string, to: string) =>
      expect(f.tabs.moveTabToWorkspace(key(id), to)).toBeTruthy(),
    /** id を閉じる返事を待たせる。返した関数で返事をする */
    hold(id: string) {
      const g = gate();
      closeWait.set(id, g.passed);
      return async () => {
        g.open();
        await settle();
      };
    },
    /** ワークスペースを閉じてよいかの問い */
    asking: () => f.workspaces.confirmClose(),
    answer: async (yes: boolean) => {
      f.workspaces.answerClose(yes);
      await settle();
    },
  };
}
type Opened = Awaited<ReturnType<typeof open>>;

describe("ワークスペースを閉じる", () => {
  it("フォーカスしているワークスペースを閉じると、隣のワークスペースへ移り、shj にも伝える", async () => {
    const { f, serve } = await start({ serves: onLocal(["a", "b"]) });
    await f.workspaces.closeWorkspace(f.workspaces.currentId()!);
    await settle();
    expect(serve(LOCAL).workspaces.map((w) => w.id)).toStrictEqual(["b"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "b" });
    expect(serve(LOCAL).focus).toBe("b");
    expect(f.workspaces.gws().list.length).toBe(1);
    expect(f.focusError()).toBeNull();
  });

  it("閉じる前に、失うものと一緒に 1 回だけ聞く。タブの無いワークスペースは聞かない", async () => {
    const { f, ga, gb, left, asking, answer } = await open({ a: "running" });
    await f.workspaces.askCloseWorkspace(ga, "sidebar");
    expect(asking()).toMatchObject({
      place: "sidebar",
      gws: ga,
      losses: ["running"],
    });
    expect(asking()?.key).toBeUndefined();
    await answer(false);
    expect(asking()).toBeNull();
    expect(left()).toStrictEqual(["a", "b"]);
    // 閉じると答えたら、確かめたことは終わらせて閉じる（もう一度は聞かない）
    await f.workspaces.askCloseWorkspace(ga, "sidebar");
    await answer(true);
    expect(asking()).toBeNull();
    expect(left()).toStrictEqual(["b"]);
    // 動いていなくても、タブがあれば聞く
    await f.workspaces.askCloseWorkspace(gb);
    expect(asking()).toMatchObject({ place: "dialog", losses: [] });
    f.workspaces.cancelClose();
    const made = f.workspaces.createEmptyWorkspace("empty");
    assert("id" in made);
    await f.workspaces.askCloseWorkspace(made.id);
    await settle();
    expect(asking()).toBeNull();
    expect(f.workspaces.gws().list.map((g) => g.id)).not.toContain(made.id);
  });

  it("失うものを聞けない古い serve では、閉じると答えたあとに断られたら、同じ所で聞き直す", async () => {
    const { f, ga, left, asking, answer } = await open(
      { a: "unsaved" },
      { ids: ["a"], noCloseCheck: true },
    );
    await f.workspaces.askCloseWorkspace(ga, "switcher");
    expect(asking()?.losses).toStrictEqual([]);
    await answer(true);
    expect(asking()).toMatchObject({ place: "switcher", losses: ["unsaved"] });
    expect(left()).toStrictEqual(["a"]);
    await answer(true);
    expect(left()).toStrictEqual([]);
  });

  it("途中で断られて聞き直したあとは、閉じ終えたタブをもう一度閉じようとしない。消えた知らせが遅れても同じ", async () => {
    const { f, ga, left, closes, move, asking, answer } = await open(
      { b: "unsaved" },
      { silentClose: true },
    );
    move("b", ga);
    await f.workspaces.closeWorkspace(ga, "running", "sidebar");
    expect(left()).toStrictEqual(["b"]);
    expect(closes()).toBe(2);
    expect(asking()?.losses[0]).toBe("unsaved");
    await answer(true);
    expect(f.focusError()).toBeNull();
    expect(left()).toStrictEqual([]);
    expect(closes()).toBe(3);
  });
});

describe("ワークスペースを閉じてよいかを聞いたあとに、中のタブが変わったとき", () => {
  /** 変わり方と、そのあと。ga を閉じると答える。b は、together なら聞いたときに ga にいる */
  interface Change {
    name: string;
    together: boolean;
    /** b は、聞いたときには、保存していないものを持っていない（省くと、a と同じく持っている） */
    bClean?: true;
    act: (x: Opened) => unknown;
    /** kisui serve に残るもの */
    left: readonly string[];
    /** b が残る所 */
    b?: "ga" | "gb";
    /** 閉じるよう頼む回数 */
    closes: number;
  }
  const inGa = { left: ["b"], b: "ga", closes: 1 } as const;
  const untouched = { left: ["a", "b"], b: "ga", closes: 0 } as const;

  /** 変わったあとの様子を確かめる。ga に残っていれば聞き直していて、やめれば残り、初めから聞いて答えれば閉じる */
  async function check(x: Opened, want: Change) {
    const { f, ga, gb, left, closes, asking, answer } = x;
    expect(left()).toStrictEqual([...want.left]);
    expect(closes()).toBe(want.closes);
    if (want.b) expect(workspaceOf(f, "b").id).toBe(want.b === "ga" ? ga : gb);
    if (want.b !== "ga") {
      expect(asking()).toBeNull();
      expect(f.workspaces.gws().list.map((g) => g.id)).not.toContain(ga);
      return;
    }
    expect(asking()).toMatchObject({
      gws: ga,
      place: "sidebar",
      losses: ["unsaved"],
    });
    await answer(false);
    expect(left()).toStrictEqual([...want.left]);
    await f.workspaces.askCloseWorkspace(ga);
    await answer(true);
    expect(left()).toStrictEqual([]);
    // 閉じ終えたタブには、もう頼まない
    expect(closes()).toBe(want.closes + want.left.length);
    expect(f.workspaces.gws().list.map((g) => g.id)).not.toContain(ga);
  }

  it.each<Change>([
    {
      name: "聞いていない中身が、保存していないものを持った",
      together: true,
      bClean: true,
      act: (x) => void (x.busy.b = "unsaved"),
      ...inGa,
      closes: 2,
    },
    {
      name: "b が出て戻った",
      together: true,
      act: async (x) => {
        x.move("b", x.gb);
        await settle();
        x.move("b", x.ga);
      },
      ...untouched,
    },
    {
      name: "並べ替えただけ",
      together: true,
      act: ({ f, ga }) =>
        f.workspaces.setGws((s) => ({
          ...s,
          list: s.list.map((g) =>
            g.id === ga ? { ...g, tabs: [...g.tabs].reverse() } : g,
          ),
        })),
      left: [],
      closes: 2,
    },
    {
      name: "b が移ってきた",
      together: false,
      act: ({ move, ga }) => move("b", ga),
      ...untouched,
    },
    {
      name: "b が出ていった",
      together: true,
      act: ({ move, gb }) => move("b", gb),
      left: ["b"],
      b: "gb",
      closes: 1,
    },
  ])("答える前に：$name", async (want) => {
    const x = await open({
      a: "unsaved",
      ...(want.bClean ? {} : { b: "unsaved" }),
    });
    if (want.together) x.move("b", x.ga);
    await x.f.workspaces.askCloseWorkspace(x.ga, "sidebar");
    await want.act(x);
    await x.answer(true);
    await check(x, want);
  });

  it.each<Change>([
    {
      name: "聞いていない中身が、保存していないものを持った",
      together: true,
      bClean: true,
      act: (x) => void (x.busy.b = "unsaved"),
      ...inGa,
      closes: 2,
    },
    {
      name: "b が出て戻った",
      together: true,
      act: async (x) => {
        x.move("b", x.gb);
        await settle();
        x.move("b", x.ga);
      },
      ...inGa,
    },
    {
      name: "b が移ってきた",
      together: false,
      act: ({ move, ga }) => move("b", ga),
      ...inGa,
    },
    {
      name: "b が出ていった",
      together: true,
      act: ({ move, gb }) => move("b", gb),
      left: ["b"],
      b: "gb",
      closes: 1,
    },
  ])("a を閉じる返事を待つ間に：$name", async (want) => {
    const x = await open({
      a: "unsaved",
      ...(want.bClean ? {} : { b: "unsaved" }),
    });
    if (want.together) x.move("b", x.ga);
    await x.f.workspaces.askCloseWorkspace(x.ga, "sidebar");
    const done = x.hold("a");
    await x.answer(true);
    expect(x.closes()).toBe(1);
    await want.act(x);
    await settle();
    await done();
    await check(x, want);
  });

  it("聞いたあとに出ていって、閉じる返事を待つ間に戻ってきたタブは、閉じずに残して聞き直す。閉じ終えたタブには、もう頼まない", async () => {
    // before：答える前に出ていく。during：a の返事を待つ間に出ていき、c の返事を待つ間に戻る
    for (const way of ["before", "during"] as const) {
      const x = await open(
        { a: "unsaved", b: "unsaved" },
        { ids: way === "before" ? ["a", "b"] : ["a", "b", "c"] },
      );
      const { f, ga, gb, move, hold, answer } = x;
      move("b", ga);
      if (way === "during") move("c", ga);
      await f.workspaces.askCloseWorkspace(ga, "sidebar");
      if (way === "before") move("b", gb);
      const a = hold("a");
      const c = hold("c");
      await answer(true);
      if (way === "during") {
        move("b", gb);
        await a();
      }
      move("b", ga);
      await a();
      await c();
      await check(x, {
        name: way,
        together: true,
        act: () => {},
        ...inGa,
        closes: way === "before" ? 1 : 2,
      });
    }
  });

  it("閉じる返事を待つ間に、DB のタブに書きかけの SQL ができたら、捨てずに聞き直す", async () => {
    const { f, ga, left, hold, asking, answer } = await open({ a: "unsaved" });
    addDb(f, ga, "d1");
    await settle();
    await f.workspaces.askCloseWorkspace(ga);
    const done = hold("a");
    await answer(true);
    f.apps.db.setDraft("d1", "select 1;");
    await settle();
    await done();
    expect(left()).toStrictEqual(["b"]);
    const loss = f.appStates.lossOf(dbKey("d1"));
    expect(loss).toBeTruthy();
    expect(asking()?.losses[0]).toBe(loss);
    await answer(true);
    expect(f.workspaces.gws().list.map((g) => g.id)).not.toContain(ga);
  });
});

describe("タブを閉じる", () => {
  /** ワークスペース gid の、サイドバーのタブの行 */
  const rowsOf = (f: F, gid: string) =>
    f.workspaces.rows().find((r) => r.gws === gid)!.tabs.items;
  const answerTab = async (f: F, yes: boolean) => {
    f.tabs.answerCloseTab(yes);
    await settle();
  };

  it("行の ✕：動いているプログラムがあるときだけ、その行で聞く。聞いている間にタブが無くなったら、やめる", async () => {
    const { f, ga, gb, left } = await open({ a: "running" });
    f.tabs.closeTabRow(gb, key("b"), "switcher");
    await settle();
    expect(f.tabs.confirmCloseTab()).toBeNull();
    expect(left()).toStrictEqual(["a"]);
    const [row] = rowsOf(f, ga);
    f.tabs.closeTabRow(ga, row!.key, "switcher");
    await settle();
    expect(f.tabs.confirmCloseTab()).toMatchObject({
      place: "switcher",
      gws: ga,
      key: row!.key,
      losses: ["running"],
      name: row!.title,
    });
    await f.workspaces.closeWorkspaceNow(ga, "running");
    await settle();
    expect(f.tabs.confirmCloseTab()).toBeNull();
  });

  it("保存していないものを捨ててよいかを聞いている間が分かる（ワークスペースでもタブでも。動いているプログラムのことだけなら違う）", async () => {
    const { f, ga, gb, asking } = await open({ a: "unsaved", b: "running" });
    const { discarding } = closeAsks(f.workspaces, f.tabs);
    expect(discarding()).toBe(false);
    await f.workspaces.askCloseWorkspace(ga, "sidebar");
    expect(discarding()).toBe(true);
    f.workspaces.answerClose(false);
    expect(discarding()).toBe(false);
    f.tabs.closeTabRow(ga, key("a"));
    await settle();
    expect(discarding()).toBe(true);
    f.tabs.answerCloseTab(false);
    expect(discarding()).toBe(false);
    await f.workspaces.askCloseWorkspace(gb);
    expect(asking()?.losses[0]).toBe("running");
    expect(discarding()).toBe(false);
  });

  it("DB のタブは、まだ実行していない SQL があるときだけ聞いて閉じる。コメントだけなら聞かない", async () => {
    const { f, ga, asking } = await open({}, { capabilities: ["db"] });
    const { db } = f.apps;
    const dbTabs = () =>
      f.workspaces
        .gws()
        .list[0].tabs.flatMap((r) => (r.kind === "db" ? [r.id] : []));
    const loss = (id: string) => f.appStates.lossOf(dbKey(id));
    addDb(f, ga, "d1");
    addDb(f, ga, "d2");
    db.setDraft("d1", "select 1;\n-- memo");
    db.setDraft("d2", "-- memo");
    await settle();
    // 画面に出していないタブの App も、名前と失うものを知らせている
    expect(f.appStates.titleOf(dbKey("d1"))).toBe("main");
    expect(loss("d2")).toBeUndefined();
    f.tabs.closeTabRow(ga, dbKey("d2"), "sidebar");
    expect(dbTabs()).toStrictEqual(["d1"]);
    f.tabs.closeTabRow(ga, dbKey("d1"), "sidebar");
    expect(loss("d1")).toBeTruthy();
    expect(f.tabs.confirmCloseTab()?.losses[0]).toBe(loss("d1"));
    f.tabs.answerCloseTab(false);
    expect(dbTabs()).toStrictEqual(["d1"]);
    // ワークスペースを閉じる問いにも添える
    await f.workspaces.askCloseWorkspace(ga);
    expect(asking()?.losses[0]).toBe(loss("d1"));
    f.workspaces.cancelClose();
    // 失敗した文は、まだ実行していないものと同じ
    db.setDraft("d1", "select 1;\nnope");
    await db.runSelection("d1", "select 1;\nnope", 0, 14);
    expect(loss("d1")).toBeTruthy();
    // 実行した文は履歴に残るので、聞かない
    db.setDraft("d1", "select 1;\n-- memo");
    f.tabs.closeTabRow(ga, dbKey("d1"));
    expect(f.tabs.confirmCloseTab()).toBeNull();
    expect(dbTabs()).toStrictEqual([]);
  });

  it.each(["running", "unsaved"] as const)(
    "ターミナル（%s）と、書きかけの SQL がある DB を一緒に閉じるとき、両方の失うものを 1 回で見せる",
    async (why) => {
      const { f, ga, left, asking } = await open({ a: why });
      addDb(f, ga, "d1");
      f.apps.db.setDraft("d1", "select 1;");
      await settle();
      const losses = [why, f.appStates.lossOf(dbKey("d1"))];
      await f.workspaces.askCloseWorkspace(ga);
      expect(asking()?.losses).toStrictEqual(losses);
      f.workspaces.cancelClose();
      // 1 つの Tab に並べて、Tab を閉じるときも同じ
      await joinPanes(f, ga, leafOf("a"), dbKey("d1"));
      expect(rowsOf(f, ga).length).toBe(1);
      await f.tabs.closeTabRow(ga, key("a"));
      expect(f.tabs.confirmCloseTab()?.losses).toStrictEqual(losses);
      await answerTab(f, true);
      expect(f.tabs.confirmCloseTab()).toBeNull();
      expect(left()).toStrictEqual(["b"]);
    },
  );

  it("並べた中身のどれもが保存していないものを持つ Tab は、1 回だけ聞いて閉じる", async () => {
    const { f, ga, left, move } = await open({ a: "unsaved", b: "unsaved" });
    move("b", ga);
    await joinPanes(f, ga, leafOf("a"), leafOf("b"));
    await f.tabs.closeTabRow(ga, key("a"));
    expect(f.tabs.confirmCloseTab()?.losses).toStrictEqual(["unsaved"]);
    await answerTab(f, true);
    expect(f.tabs.confirmCloseTab()).toBeNull();
    expect(left()).toStrictEqual([]);
  });

  it("並べた Tab を閉じる返事を待つ間に、Tab から出した中身は、保存していないものを持っていても閉じない", async () => {
    const { f, ga, gb, busy, left, move, hold } = await open({ a: "unsaved" });
    move("b", ga);
    await joinPanes(f, ga, leafOf("a"), leafOf("b"));
    await f.tabs.closeTabRow(ga, key("a"));
    expect(f.tabs.confirmCloseTab()?.losses[0]).toBe("unsaved");
    const done = hold("a");
    await answerTab(f, true);
    f.workspaces.setGws((s) => leaveTab(s, ga, key("b")));
    await settle();
    expect(rowsOf(f, ga).length).toBe(2);
    move("b", gb);
    busy.b = "unsaved";
    await done();
    expect(left()).toStrictEqual(["b"]);
  });
});
