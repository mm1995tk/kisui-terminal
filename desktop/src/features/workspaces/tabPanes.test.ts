// 今出している Tab の Pane（tabPanes.ts。#753）を確かめる。
import { describe, expect, it } from "vitest";

import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import type { TabsState } from "#apps/browser/ui/features/tabs.ts";
import type { TermGroup } from "../serve-panes/group.ts";
import { paneKey } from "./mixed.ts";
import {
  browserKey,
  dbKey,
  gwsOfTab,
  setActiveTerm,
  termKey,
  type GwsState,
  type PageRef,
  type TabRef,
} from "./model.ts";

const { createRoot, createSignal } = await import("solid-js");
const { createTabPanes } = await import("./tabPanes.ts");
const { contentShower, createShownPages } = await import("./shownPages.ts");

const leaf = (pane: string): PaneLayout => ({ pane });
const right = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
  dir: "right",
  ratio,
  a,
  b,
});
const B = browserKey("b1");
const D = dbKey("d1");
const T1 = paneKey("dev", "w1", "t1");
const T2 = paneKey("dev", "w1", "t2");
const X1 = paneKey("pc", "w9", "t1");

const term = (target: string, ws: string): TabRef => ({
  kind: "term",
  target,
  ws,
  title: ws,
});

/** 並びが変わったことを知らせる（TermGroup の onChange の代わり。setup が入れる） */
const changed = { run: () => {} };

/** ターミナルのタブの Pane の並びの代わり。頼まれたことを calls に覚える。 */
function fakeGroup(
  name: string,
  ids: string[],
  layout: PaneLayout,
  calls: string[],
) {
  const g = {
    list: ids.map((id) => ({ id, size: { cols: 80, rows: 24 } })),
    extras: [],
    coverOf: () => undefined,
    titles: {},
    layout,
    activeId: ids[0],
    activatePane(id: string) {
      calls.push(`${name} activate ${id}`);
      g.activeId = id;
      changed.run();
      return true;
    },
    swap(dir: string, id: string) {
      calls.push(`${name} swap ${id} ${dir}`);
      return true;
    },
    swapWith(id: string, other: string) {
      calls.push(`${name} swap ${id} with ${other}`);
      return true;
    },
    setBorder(id: string, ratio: number) {
      calls.push(`${name} border ${id} ${ratio}`);
      return true;
    },
    resizeToward(id: string, dir: string, steps: number) {
      calls.push(`${name} resize ${id} ${dir} ${steps}`);
      return true;
    },
    /** 閉じる頼みを App が受けるペイン（自分の中で確かめる） */
    asks: undefined as string | undefined,
    closePane(id: string) {
      calls.push(`${name} close ${id}`);
      return id === g.asks ? "asked" : true;
    },
  };
  return g;
}

/** dev のタブ w1（t1|t2）・ブラウザ b1・DB d1・pc のタブ w9（t1）。tree があれば、それで 1 つの Tab に並べる。 */
function setup(tree?: PaneLayout) {
  const calls: string[] = [];
  const groups = new Map([
    [
      termKey("dev", "w1"),
      fakeGroup("w1", ["t1", "t2"], right(leaf("t1"), leaf("t2")), calls),
    ],
    [termKey("pc", "w9"), fakeGroup("w9", ["t1"], leaf("t1"), calls)],
  ]);
  const [gws, setGws] = createSignal<GwsState>({
    list: [
      {
        id: "g1",
        name: "",
        num: 1,
        tabs: [
          term("dev", "w1"),
          { kind: "browser", id: "b1" },
          { kind: "db", id: "d1", target: "dev", connection: "main" },
          term("pc", "w9"),
        ],
        ...(tree ? { mixed: [{ id: "m1", tree }] } : {}),
        term: { target: "dev", ws: "w1" },
      },
    ],
  });
  const [tabs] = createSignal<TabsState>({
    tabs: [
      {
        id: "b1",
        target: "dev",
        workspace: "w1",
        url: "https://a/",
        title: "A",
      },
    ],
  });
  const shownPages = createShownPages({
    hasBrowser: (id) => tabs().tabs.some((t) => t.id === id),
  });
  const show = contentShower((f) => void setGws(f), shownPages);
  const [detached, detach] = createSignal(false);
  const [version, bump] = createSignal(0, { equals: false });
  changed.run = () => void bump(0);
  let dispose!: () => void;
  const panes = createRoot((d) => {
    dispose = d;
    return createTabPanes({
      workspaces: {
        gws,
        setGws: (next) => void setGws(next as (s: GwsState) => GwsState),
        currentGws: () => gws().list[0],
        enter: (_, t) => {
          if (t) setGws((s) => setActiveTerm(s, t.target, t.ws));
        },
        showChosen: show,
      },
      pageTabs: { list: () => tabs().tabs },
      shownPages,
      groupOf: (target, ws) => {
        version();
        return groups.get(termKey(target, ws)) as unknown as
          | TermGroup
          | undefined;
      },
      termZoom: {
        zoomed: () => false,
        can: () => true,
        set: (target, ws, on) => void calls.push(`zoom ${target} ${ws} ${on}`),
      },
      splitTerminal: async (at, dir) => {
        calls.push(`split ${at.target} ${at.ws} ${at.pane} ${dir}`);
        return "t3";
      },
      closePage: (ref: PageRef) => void calls.push(`closePage ${ref.id}`),
      detached: (ref) => detached() && ref.kind === "term" && ref.ws === "w1",
      labelOf: (target) => target,
      appTitleOf: (key) => (key === D ? "main" : ""),
      focusTerminal: () => void calls.push("focus"),
    });
  });
  const treeNow = () => gwsOfTab(gws(), termKey("dev", "w1"))?.mixed?.[0].tree;
  return { panes, calls, groups, shownPages, gws, treeNow, detach, dispose };
}

const MIXED = right(leaf(T1), {
  dir: "down",
  ratio: 0.5,
  a: leaf(B),
  b: right(leaf(T2), leaf(X1)),
});

describe("ふつうの Tab", () => {
  it("ターミナルのタブは、その Pane の木を出し、操作はそのタブに頼む", () => {
    const { panes, calls, dispose } = setup();
    const t = panes.shown();
    expect(t?.tree).toStrictEqual(right(leaf(T1), leaf(T2)));
    expect(t?.active).toBe(T1);
    expect(t?.mixed).toBeUndefined();
    expect(panes.swap("right")).toBe(true);
    expect(panes.setBorder(T2, 0.3)).toBe(true);
    panes.setZoom();
    expect(calls).toStrictEqual([
      "w1 swap t1 right",
      "w1 border t2 0.3",
      "zoom dev w1 true",
    ]);
    dispose();
  });

  it("DB のタブを出していれば、その Pane が 1 つだけある", () => {
    const { panes, dispose } = setup();
    panes.activate(D); // 別の Tab の Pane には移れない
    expect(panes.shown()?.active).toBe(T1);
    expect(
      panes.treeOf({ kind: "db", id: "d1", target: "dev", connection: "main" }),
    ).toStrictEqual(leaf(D));
    dispose();
  });
});

describe("種類の違う Pane を並べた Tab", () => {
  it("隣へ移ると、ページにも、別のマシンのターミナルにもキーが向く", () => {
    const { panes, calls, shownPages, gws, dispose } = setup(MIXED);
    expect(panes.shown()?.tree).toStrictEqual(MIXED);
    expect(panes.move("right")).toBe(true);
    expect(panes.shown()?.active).toBe(B);
    expect(shownPages.views().g1).toBe("b1");
    expect(panes.move("down")).toBe(true);
    expect(panes.shown()?.active).toBe(T2);
    expect(shownPages.views().g1).toBeUndefined();
    expect(panes.move("right")).toBe(true);
    expect(panes.shown()?.active).toBe(X1);
    expect(gws().list[0].term).toStrictEqual({ target: "pc", ws: "w9" });
    expect(panes.move("right")).toBe(false);
    expect(calls.filter((c) => c === "focus").length).toBe(3);
    dispose();
  });

  it("入れ替えは、種類によらず木を変える。閉じるのは、Pane の種類ごとの閉じ方", () => {
    const { panes, calls, treeNow, dispose } = setup(MIXED);
    expect(panes.swap("right")).toBe(true);
    expect(treeNow()).toStrictEqual(
      right(leaf(B), {
        dir: "down",
        ratio: 0.5,
        a: leaf(T1),
        b: right(leaf(T2), leaf(X1)),
      }),
    );
    panes.close(B);
    panes.close(X1);
    expect(calls).toStrictEqual(["closePage b1", "w9 close t1"]);
    dispose();
  });

  it("閉じてよいかを App がペインの中で確かめるなら、そのペインにキーを向ける", () => {
    const { panes, calls, groups, dispose } = setup();
    groups.get(termKey("dev", "w1"))!.asks = "t2";
    expect(panes.shown()?.active).toBe(T1);
    expect(panes.close(T2)).toBe("asked");
    expect(panes.shown()?.active).toBe(T2);
    expect(calls).toStrictEqual(["w1 close t2", "w1 activate t2", "focus"]);
    expect(panes.close(T1)).toBe(true);
    expect(panes.shown()?.active).toBe(T2);
    dispose();
  });

  it("Pane border を動かすと、すぐ木に重ねて出し、少し後に記録に書く", async () => {
    const { panes, treeNow, dispose } = setup(MIXED);
    expect(panes.setBorder(B, 0.6)).toBe(true);
    expect(panes.resizeToward(T1, "right", 1)).toBe(true);
    expect(panes.bars().find((b) => b.key === B)?.ratio).toBe(0.62);
    expect(treeNow()).toBe(MIXED);
    await new Promise((r) => setTimeout(r, 80));
    expect(treeNow()).toStrictEqual({ ...MIXED, ratio: 0.62 });
    dispose();
  });

  it("1 つの Pane だけを出している間は、隣へ移らない。隠れている Pane を選ぶと、全部を戻す", () => {
    const { panes, dispose } = setup(MIXED);
    panes.setZoom();
    expect(panes.shown()?.zoomed).toBe(true);
    expect(panes.bars()).toStrictEqual([]);
    expect(panes.move("right")).toBe(false);
    expect(panes.mixedZoom("pc", "w9")?.on).toBe(true);
    expect(panes.focusPane(B)).toBe(true);
    expect(panes.shown()?.zoomed).toBe(false);
    expect(panes.mixedZoom("dev", "w1")?.on).toBe(false);
    dispose();
  });

  it("地図には、ページの題と DB の接続の名前も出る", () => {
    const { panes, dispose } = setup(right(leaf(T1), right(leaf(B), leaf(D))));
    expect(
      panes.cells().map((c) => [c.id, c.kind, c.title, c.active]),
    ).toStrictEqual([
      [T1, "terminal", undefined, true],
      [B, "browser", "A", false],
      [D, "db", "main", false],
    ]);
    dispose();
  });

  it("ターミナルの Pane を分けると、足した Pane のキーを返す。ページは分けられない", async () => {
    const { panes, calls, dispose } = setup(MIXED);
    expect(await panes.split("down", X1)).toBe(paneKey("pc", "w9", "t3"));
    expect(await panes.split("down", B)).toBeUndefined();
    expect(calls).toStrictEqual(["w9 activate t1", "split pc w9 t1 down"]);
    dispose();
  });
});

describe("浮かせた Pane", () => {
  it("並びから外れ、ほかの Pane が場所を埋める。戻すと、元の場所に戻る", () => {
    const { panes, treeNow, dispose } = setup(MIXED);
    expect(panes.floatPane(B)).toBe(true);
    const t = panes.shown();
    expect(t?.tree).toStrictEqual(right(leaf(T1), right(leaf(T2), leaf(X1))));
    expect(t?.whole).toStrictEqual(MIXED);
    expect(t?.float?.leaf).toBe(B);
    expect(t?.active).toBe(B);
    expect(treeNow()).toStrictEqual(MIXED);
    panes.floatPane(B);
    expect(panes.shown()?.tree).toStrictEqual(MIXED);
    expect(panes.shown()?.float).toBeUndefined();
    dispose();
  });

  it("浮くのは、いつも 1 つだけ", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.floatPane(T1);
    expect(panes.shown()?.float?.leaf).toBe(T1);
    expect(panes.cells().map((c) => [c.id, !!c.floating])).toStrictEqual([
      [B, false],
      [T2, false],
      [X1, false],
      [T1, true],
    ]);
    dispose();
  });

  it("Pane が 1 つしか無ければ、浮かせられない", () => {
    const { panes, dispose } = setup(leaf(T1));
    expect(panes.floatPane(T1)).toBe(false);
    expect(panes.toggleFloat()).toBe(false);
    dispose();
  });

  it("隠すと、その前にキーを向けていた Pane に戻り、出すと、浮かせた Pane に向く", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    panes.activate(B);
    expect(panes.toggleFloat()).toBe(true);
    expect(panes.shown()?.active).toBe(X1);
    expect(panes.shown()?.float?.hidden).toBe(true);
    expect(panes.toggleFloat()).toBe(true);
    expect(panes.shown()?.active).toBe(B);
    expect(panes.shown()?.float?.hidden).toBe(false);
    dispose();
  });

  it("浮かせてすぐ隠すと、元の場所の隣の Pane に戻る", () => {
    const { panes, dispose } = setup();
    panes.floatPane(T1);
    panes.toggleFloat();
    expect(panes.shown()?.active).toBe(T2);
    expect(panes.shown()?.float?.hidden).toBe(true);
    dispose();
  });

  it("隠した Pane には、向きのキーでは移らない。じかに選べば出る", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    panes.toggleFloat();
    expect(panes.move("right")).toBe(false);
    expect(panes.neighborOf(X1, "right")).toBe(B);
    expect(panes.focusPane(B)).toBe(true);
    expect(panes.shown()?.float?.hidden).toBe(false);
    dispose();
  });

  it("右の端の先で浮いた Pane に移り、左で並びに戻る", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    expect(panes.move("right")).toBe(true);
    expect(panes.shown()?.active).toBe(B);
    expect(panes.move("left")).toBe(true);
    expect(panes.shown()?.active).not.toBe(B);
    dispose();
  });

  it("ターミナルだけの Tab でも、境目と入れ替えは、出ている並びのとおりに頼む", () => {
    const { panes, calls, groups, dispose } = setup();
    const g = groups.get(termKey("dev", "w1"))!;
    const size = { cols: 80, rows: 24 };
    g.list.push({ id: "t3", size });
    g.layout = right(leaf("t1"), right(leaf("t2"), leaf("t3")));
    changed.run();
    const T3 = paneKey("dev", "w1", "t3");
    panes.floatPane(T2);
    calls.length = 0;
    expect(panes.setBorder(T3, 0.3)).toBe(true);
    expect(panes.swap("right", T1)).toBe(true);
    expect(panes.swap("left", T2)).toBe(false);
    expect(calls).toStrictEqual(["w1 border t2 0.3", "w1 swap t1 with t3"]);
    dispose();
  });

  it("リサイズは、浮いた Pane の大きさを変える", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    const was = panes.shown()!.float!.rect;
    expect(panes.resizeToward(B, "left", 1)).toBe(true);
    const now = panes.shown()!.float!.rect;
    expect(now.w < was.w).toBeTruthy();
    expect(now.x).toBe(was.x);
    panes.setFloatRect({ ...now, x: 5 });
    expect(panes.shown()!.float!.rect.x).toBe(1 - now.w);
    dispose();
  });

  it("1 つの Pane だけを出している間は、浮かせない。表示・非表示のキーで、全部を戻して出す", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.setZoom(true);
    expect(panes.shown()?.float).toBeUndefined();
    expect(panes.toggleFloat()).toBe(true);
    expect(panes.shown()?.zoomed).toBe(false);
    expect(panes.shown()?.float?.leaf).toBe(B);
    dispose();
  });

  it("浮かせた Pane が閉じたら、忘れる", () => {
    const { panes, groups, dispose } = setup();
    panes.floatPane(T2);
    const g = groups.get(termKey("dev", "w1"))!;
    g.list.pop();
    g.layout = leaf("t1");
    changed.run();
    expect(panes.toggleFloat()).toBe(false);
    expect(panes.shown()?.float).toBeUndefined();
    dispose();
  });

  it("右端に隠している間は、大きさを変えない", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(T1);
    panes.toggleFloat();
    const was = panes.shown()!.float!.rect;
    const tab = panes.tabWith("dev", "w1");
    expect(panes.resizeToward(T1, "left", 1, tab)).toBe(false);
    expect(panes.shown()!.float!.rect).toStrictEqual(was);
    dispose();
  });

  it("Detached Window に出している Tab では、並びの元の場所にあるものとして扱う", () => {
    for (const tree of [undefined, MIXED]) {
      const { panes, calls, treeNow, detach, dispose } = setup(tree);
      panes.floatPane(T1);
      const was = panes.shown()!.float!.rect;
      detach(true);
      const tab = panes.tabWith("dev", "w1")!;
      expect(tab.float).toBeUndefined();
      expect(tab.tree).toStrictEqual(tab.whole);
      expect(panes.resizeToward(T1, "right", 1, tab)).toBe(true);
      expect(panes.swap("right", T1, tab)).toBe(true);
      if (tree) expect(treeNow()).not.toStrictEqual(MIXED);
      else expect(calls.includes("w1 swap t1 right")).toBeTruthy();
      expect(panes.floatPane(T1)).toBe(false);
      expect(panes.toggleFloat()).toBe(false);
      // Main Window に戻すと、また浮く。見えない間の操作で、大きさは変わっていない
      detach(false);
      expect(panes.shown()!.float?.rect).toStrictEqual(was);
      dispose();
    }
  });
});
