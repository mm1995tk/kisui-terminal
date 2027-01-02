// 今出している Tab の Pane の操作（#753）：ワークスペースの記録・出しているページ・ターミナルのタブの Pane の並びをつないで、
// 移る・入れ替える・大きさを変える・浮かせる・閉じるを確かめる。
import { createRoot, createSignal } from "solid-js";
import { afterEach, describe, expect, it } from "vitest";

import type { TermGroup } from "../src/features/serve_panes/group.ts";
import { paneKey } from "../src/features/workspaces/mixed.ts";
import {
  setActiveTerm,
  type GwsState,
} from "../src/features/workspaces/model.ts";
import {
  contentShower,
  createShownPages,
} from "../src/features/workspaces/shown_pages.ts";
import { createTabPanes } from "../src/features/workspaces/tab_panes.ts";
import type { PaneLayout } from "../src/panes/tree.ts";
import { down, key, right, tab, workspaces } from "./support/workspaces.ts";

const B = key("page:b1");
const D = key("db:d1");
const T1 = paneKey("dev", "w1", "t1");
const T2 = paneKey("dev", "w1", "t2");
const X1 = paneKey("pc", "w9", "t1");
/** 左に t1、右に上からページ・（t2 と、pc の t1） */
const MIXED = right(T1, down(B, right(T2, X1)));

let disposers: (() => void)[] = [];
afterEach(() => {
  for (const dispose of disposers) dispose();
  disposers = [];
});

/** ターミナルのタブの Pane の並びの代わり。頼まれたことを、name を付けて calls に覚える。 */
function fakeGroup(
  name: string,
  ids: string[],
  layout: PaneLayout,
  calls: string[],
  changed: () => void,
) {
  const call = (...c: (string | number)[]) =>
    void calls.push([name, ...c].join(" "));
  const g = {
    list: ids.map((id) => ({ id, size: { cols: 80, rows: 24 } })),
    extras: [],
    coverOf: () => undefined,
    titles: {},
    layout,
    activeId: ids[0],
    /** 閉じる頼みを、App が自分の中で確かめる Pane */
    asks: undefined as string | undefined,
    activatePane(id: string) {
      call("activate", id);
      g.activeId = id;
      changed();
      return true;
    },
    swap: (dir: string, id: string) => (call("swap", id, dir), true),
    swapWith: (id: string, to: string) => (call("swap", id, "with", to), true),
    setBorder: (id: string, ratio: number) => (call("border", id, ratio), true),
    resizeToward: (id: string, dir: string, n: number) => (
      call("resize", id, dir, n),
      true
    ),
    closePane(id: string) {
      call("close", id);
      return id === g.asks ? "asked" : true;
    },
  };
  return g;
}

/** dev のタブ w1（Pane は t1 と t2）・ページ b1・DB d1・pc のタブ w9（t1）。tree を渡せば、それで 1 つの Tab に並べる。 */
function setup(tree?: PaneLayout) {
  const calls: string[] = [];
  const [version, bump] = createSignal(0, { equals: false });
  /** ターミナルのタブの並びを書き換えたことを知らせる */
  const changed = () => void bump(0);
  const groups = {
    w1: fakeGroup("w1", ["t1", "t2"], right("t1", "t2"), calls, changed),
    w9: fakeGroup("w9", ["t1"], { pane: "t1" }, calls, changed),
  };
  const [gws, setGws] = createSignal<GwsState>(
    workspaces(
      { g1: ["dev:w1", "page:b1", "db:d1", "pc:w9"] },
      tree ? { g1: { mixed: [{ id: "m1", tree }] } } : {},
    ),
  );
  const shownPages = createShownPages({ hasBrowser: () => true });
  const [detached, detach] = createSignal(false);
  const [connected, connect] = createSignal(true);
  const panes = createRoot((dispose) => {
    disposers.push(dispose);
    return createTabPanes({
      workspaces: {
        gws,
        setGws: (next) => void setGws(next as (s: GwsState) => GwsState),
        currentGws: () => gws().list[0],
        enter: (_, t) => {
          if (t) setGws((s) => setActiveTerm(s, t.target, t.ws));
        },
        showChosen: contentShower((f) => void setGws(f), shownPages),
      },
      pageTabs: { list: () => [{ id: "b1", title: "A" }] },
      shownPages,
      groupOf: (_, ws) => {
        version();
        return connected()
          ? (groups[ws as keyof typeof groups] as unknown as TermGroup)
          : undefined;
      },
      termZoom: {
        zoomed: () => false,
        can: () => true,
        set: (...args) => void calls.push(["zoom", ...args].join(" ")),
      },
      splitTerminal: async (at, dir) => {
        calls.push(["split", at.target, at.ws, at.pane, dir].join(" "));
        return "t3";
      },
      closePage: (ref) => void calls.push(`closePage ${ref.id}`),
      detached: (ref) => detached() && ref.kind === "term" && ref.ws === "w1",
      labelOf: (target) => target,
      appTitleOf: (k) => (k === D ? "main" : ""),
      focusTerminal: () => void calls.push("focus"),
    });
  });
  return {
    panes,
    calls,
    groups,
    changed,
    gws,
    detach,
    connect,
    active: () => panes.shown()?.active,
    float: () => panes.shown()?.float,
    /** 組の木の記録 */
    saved: () => gws().list[0].mixed?.[0].tree,
  };
}

describe("ターミナルのタブ 1 つだけの Tab", () => {
  it("その Pane の木を出し、操作はそのタブに頼む", () => {
    const { panes, calls } = setup();
    expect(panes.shown()).toMatchObject({ tree: right(T1, T2), active: T1 });
    expect(panes.shown()?.mixed).toBeUndefined();
    expect(panes.swap("right")).toBe(true);
    expect(panes.setBorder(T2, 0.3)).toBe(true);
    expect(panes.resizeToward(T1, "left", 2)).toBe(true);
    panes.setZoom();
    expect(calls).toStrictEqual([
      "w1 swap t1 right",
      "w1 border t2 0.3",
      "w1 resize t1 left 2",
      "zoom dev w1 true",
    ]);
  });

  it("別の Tab の Pane には移れない", () => {
    const { panes, active } = setup();
    expect(panes.activate(D)).toBe(false);
    expect(active()).toBe(T1);
  });

  it("中身 1 つだけの木は、ページなら葉 1 つ", () => {
    expect(setup().panes.treeOf(tab("db:d1"))).toStrictEqual({ pane: D });
  });

  it("閉じてよいかを App が Pane の中で確かめるなら、その Pane にキーを向ける", () => {
    const { panes, calls, groups, active } = setup();
    groups.w1.asks = "t2";
    expect(panes.close(T2)).toBe("asked");
    expect(active()).toBe(T2);
    expect(calls).toStrictEqual(["w1 close t2", "w1 activate t2", "focus"]);
    expect(panes.close(T1)).toBe(true);
    expect(active()).toBe(T2);
  });
});

describe("種類の違う Pane を並べた Tab", () => {
  it("隣へ移ると、ページにも、別のマシンのターミナルにもキーが向く", () => {
    const { panes, calls, active, gws } = setup(MIXED);
    expect(panes.shown()?.tree).toStrictEqual(MIXED);
    for (const [dir, to] of [
      ["right", B],
      ["down", T2],
      ["right", X1],
    ] as const) {
      expect(panes.move(dir)).toBe(true);
      expect(active()).toBe(to);
    }
    expect(gws().list[0].term).toStrictEqual({ target: "pc", ws: "w9" });
    expect(panes.move("right")).toBe(false);
    expect(calls.filter((c) => c === "focus").length).toBe(3);
  });

  it("入れ替えは、種類によらず木を変える。閉じるのは、Pane の種類ごとの閉じ方", () => {
    const { panes, calls, saved } = setup(MIXED);
    expect(panes.swap("right")).toBe(true);
    expect(saved()).toStrictEqual(right(B, down(T1, right(T2, X1))));
    panes.close(B);
    panes.close(X1);
    expect(calls).toStrictEqual(["closePage b1", "w9 close t1"]);
  });

  it("Pane border を動かすと、すぐ木に重ねて出し、少し後に記録に書く", async () => {
    const { panes, saved } = setup(MIXED);
    expect(panes.setBorder(B, 0.6)).toBe(true);
    expect(panes.resizeToward(T1, "right", 1)).toBe(true);
    expect(panes.bars().find((b) => b.key === B)?.ratio).toBe(0.62);
    expect(saved()).toBe(MIXED);
    await expect.poll(saved).toStrictEqual({ ...MIXED, ratio: 0.62 });
  });

  it("1 つの Pane だけを出している間は、隣へ移らない。隠れている Pane を選ぶと、全部を戻す", () => {
    const { panes } = setup(MIXED);
    panes.setZoom();
    expect(panes.shown()?.zoomed).toBe(true);
    expect(panes.bars()).toStrictEqual([]);
    expect(panes.move("right")).toBe(false);
    // `kisui pane zoom` は、組のどのターミナルのタブからも、組の今の状態を見る
    expect(panes.mixedZoom("pc", "w9")?.on).toBe(true);
    expect(panes.focusPane(B)).toBe(true);
    expect(panes.shown()?.zoomed).toBe(false);
    expect(panes.mixedZoom("dev", "w1")?.on).toBe(false);
  });

  it("地図には、ページの題と、DB の接続の名前・マシンも出る。1 つの Pane だけを出している間は、ほかを隠れていると示す", () => {
    const { panes } = setup(right(T1, right(B, D)));
    expect(
      panes.cells().map((c) => [c.id, c.kind, c.title, c.machine, c.active]),
    ).toStrictEqual([
      [T1, "terminal", undefined, "dev", true],
      [B, "browser", "A", undefined, false],
      [D, "db", "main", "dev", false],
    ]);
    const hidden = () => panes.cells().map((c) => c.hidden);
    expect(hidden()).toStrictEqual([false, false, false]);
    panes.setZoom();
    expect(hidden()).toStrictEqual([false, true, true]);
  });

  it("ターミナルの Pane を分けると、足した Pane のキーを返す。ページは分けられない", async () => {
    const { panes, calls } = setup(MIXED);
    expect(await panes.split("down", X1)).toBe(paneKey("pc", "w9", "t3"));
    expect(await panes.split("down", B)).toBeUndefined();
    expect(calls).toStrictEqual(["w9 activate t1", "split pc w9 t1 down"]);
  });
});

describe("浮かせた Pane", () => {
  it("並びから外れ、ほかの Pane が場所を埋める。記録は変えないので、戻すと元の場所に戻る", () => {
    const { panes, saved, active, float } = setup(MIXED);
    expect(panes.floatPane(B)).toBe(true);
    expect(panes.shown()).toMatchObject({
      tree: right(T1, right(T2, X1)),
      whole: MIXED,
    });
    expect([float()?.leaf, active()]).toStrictEqual([B, B]);
    expect(saved()).toStrictEqual(MIXED);
    panes.floatPane(B);
    expect(panes.shown()?.tree).toStrictEqual(MIXED);
    expect(float()).toBeUndefined();
  });

  it("浮くのは、いつも 1 つだけ。地図では、浮かせた場所に出る", () => {
    const { panes, float } = setup(MIXED);
    panes.floatPane(B);
    panes.floatPane(T1);
    expect(panes.cells().map((c) => [c.id, c.floating])).toStrictEqual([
      [B, undefined],
      [T2, undefined],
      [X1, undefined],
      [T1, true],
    ]);
    expect(panes.cells().at(-1)?.rect).toStrictEqual(float()?.rect);
  });

  it("Pane が 1 つしか無ければ、浮かせられない", () => {
    const { panes } = setup({ pane: T1 });
    expect(panes.floatPane(T1)).toBe(false);
    expect(panes.toggleFloat()).toBe(false);
  });

  it("隠すと、その前にキーを向けていた Pane に戻り、出すと、浮かせた Pane に向く", () => {
    const { panes, active, float } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    panes.activate(B);
    for (const [hidden, to] of [
      [true, X1],
      [false, B],
    ] as const) {
      expect(panes.toggleFloat()).toBe(true);
      expect([float()?.hidden, active()]).toStrictEqual([hidden, to]);
    }
  });

  it("浮かせてすぐ隠すと、元の場所の隣の Pane に戻る", () => {
    const { panes, active } = setup();
    panes.floatPane(T1);
    panes.toggleFloat();
    expect(active()).toBe(T2);
  });

  it("右と下の端の先にあるものとして移れる。隠している間は、向きのキーでは移らず、じかに選べば出る", () => {
    const { panes, active, float } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    expect(panes.move("right")).toBe(true);
    expect(active()).toBe(B);
    expect(panes.move("left")).toBe(true);
    expect(active()).not.toBe(B);

    panes.activate(X1);
    panes.toggleFloat();
    expect(panes.neighborOf(X1, "right")).toBe(B);
    expect(panes.move("right")).toBe(false);
    expect(panes.focusPane(B)).toBe(true);
    expect(float()?.hidden).toBe(false);
  });

  it("ターミナルだけの Tab でも、境目と入れ替えは、出ている並びのとおりに頼む。浮かせた Pane は入れ替えない", () => {
    const { panes, calls, groups, changed } = setup();
    groups.w1.list.push({ id: "t3", size: { cols: 80, rows: 24 } });
    groups.w1.layout = right("t1", right("t2", "t3"));
    changed();
    panes.floatPane(T2);
    calls.length = 0;
    expect(panes.setBorder(paneKey("dev", "w1", "t3"), 0.3)).toBe(true);
    expect(panes.swap("right", T1)).toBe(true);
    expect(panes.swap("left", T2)).toBe(false);
    expect(calls).toStrictEqual(["w1 border t2 0.3", "w1 swap t1 with t3"]);
  });

  it("リサイズは、浮いた Pane の大きさを変える。並びからはみ出さない。隠している間は変えない", () => {
    const { panes, float } = setup(MIXED);
    panes.floatPane(B);
    const was = float()!.rect;
    expect(panes.resizeToward(B, "left", 1)).toBe(true);
    const now = float()!.rect;
    expect(now.w).toBeLessThan(was.w);
    expect(now.x).toBe(was.x);
    panes.setFloatRect({ ...now, x: 5 });
    const edge = float()!.rect;
    expect(edge.x).toBe(1 - now.w);

    panes.toggleFloat();
    expect(panes.resizeToward(B, "left", 1)).toBe(false);
    expect(float()!.rect).toStrictEqual(edge);
  });

  it("1 つの Pane だけを出している間は、浮かせない。表示・非表示のキーで、全部を戻して出す", () => {
    const { panes, float } = setup(MIXED);
    panes.floatPane(B);
    panes.setZoom(true);
    expect(float()).toBeUndefined();
    expect(panes.toggleFloat()).toBe(true);
    expect(panes.shown()?.zoomed).toBe(false);
    expect(float()?.leaf).toBe(B);
  });

  it("浮かせた Pane が閉じたら、忘れる。マシンにつながっていない間は、まだ分からないので忘れない", () => {
    const { panes, groups, changed, connect, float } = setup();
    panes.floatPane(T2);
    connect(false);
    expect(panes.shown()?.tree).toBeUndefined();
    connect(true);
    expect(float()?.leaf).toBe(T2);

    groups.w1.list.pop();
    groups.w1.layout = { pane: "t1" };
    changed();
    expect(panes.toggleFloat()).toBe(false);
    expect(float()).toBeUndefined();
  });

  it.each([
    ["ターミナルだけの Tab", undefined],
    ["種類の違う Pane を並べた Tab", MIXED],
  ])(
    "Detached Window に出している間は、並びの元の場所にあるものとして扱い、Main Window に戻すと、また浮く（%s）",
    (_, tree) => {
      const { panes, calls, saved, detach, float } = setup(tree);
      panes.floatPane(T1);
      const was = float()!.rect;
      detach(true);
      const t = panes.tabWith("dev", "w1")!;
      expect(t.float).toBeUndefined();
      expect(t.tree).toStrictEqual(t.whole);
      expect(panes.resizeToward(T1, "right", 1, t)).toBe(true);
      expect(panes.swap("right", T1, t)).toBe(true);
      if (tree) expect(saved()).not.toStrictEqual(MIXED);
      else expect(calls).toContain("w1 swap t1 right");
      expect(panes.floatPane(T1)).toBe(false);
      expect(panes.toggleFloat()).toBe(false);
      detach(false);
      expect(float()?.rect).toStrictEqual(was);
    },
  );
});
