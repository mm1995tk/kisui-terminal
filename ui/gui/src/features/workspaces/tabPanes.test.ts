// 今出している Tab の Pane（tabPanes.ts。#753）を確かめる。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import type { TabsState } from "#apps/browser/ui/frontend/features/tabs.ts";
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

// node では solid-js がサーバー用に解決されるので、ブラウザー用に向け直す（compose.test.ts と同じ）
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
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
        showByRule: show,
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
    assert.deepEqual(t?.tree, right(leaf(T1), leaf(T2)));
    assert.equal(t?.active, T1);
    assert.equal(t?.mixed, undefined);
    assert.equal(panes.swap("right"), true);
    assert.equal(panes.setBorder(T2, 0.3), true);
    panes.setZoom();
    assert.deepEqual(calls, [
      "w1 swap t1 right",
      "w1 border t2 0.3",
      "zoom dev w1 true",
    ]);
    dispose();
  });

  it("DB のタブを出していれば、その Pane が 1 つだけある", () => {
    const { panes, dispose } = setup();
    panes.activate(D); // 別の Tab の Pane には移れない
    assert.equal(panes.shown()?.active, T1);
    assert.deepEqual(
      panes.treeOf({ kind: "db", id: "d1", target: "dev", connection: "main" }),
      leaf(D),
    );
    dispose();
  });
});

describe("種類の違う Pane を並べた Tab", () => {
  it("隣へ移ると、ページにも、別のマシンのターミナルにもキーが向く", () => {
    const { panes, calls, shownPages, gws, dispose } = setup(MIXED);
    assert.deepEqual(panes.shown()?.tree, MIXED);
    assert.equal(panes.move("right"), true);
    assert.equal(panes.shown()?.active, B);
    assert.equal(shownPages.views().g1, "b1");
    assert.equal(panes.move("down"), true);
    assert.equal(panes.shown()?.active, T2);
    assert.equal(shownPages.views().g1, undefined);
    assert.equal(panes.move("right"), true);
    assert.equal(panes.shown()?.active, X1);
    assert.deepEqual(gws().list[0].term, { target: "pc", ws: "w9" });
    assert.equal(panes.move("right"), false);
    assert.equal(calls.filter((c) => c === "focus").length, 3);
    dispose();
  });

  it("入れ替えは、種類によらず木を変える。閉じるのは、Pane の種類ごとの閉じ方", () => {
    const { panes, calls, treeNow, dispose } = setup(MIXED);
    assert.equal(panes.swap("right"), true);
    assert.deepEqual(
      treeNow(),
      right(leaf(B), {
        dir: "down",
        ratio: 0.5,
        a: leaf(T1),
        b: right(leaf(T2), leaf(X1)),
      }),
    );
    panes.close(B);
    panes.close(X1);
    assert.deepEqual(calls, ["closePage b1", "w9 close t1"]);
    dispose();
  });

  it("閉じてよいかを App がペインの中で確かめるなら、そのペインにキーを向ける", () => {
    const { panes, calls, groups, dispose } = setup();
    groups.get(termKey("dev", "w1"))!.asks = "t2";
    assert.equal(panes.shown()?.active, T1);
    assert.equal(panes.close(T2), "asked");
    assert.equal(panes.shown()?.active, T2);
    assert.deepEqual(calls, ["w1 close t2", "w1 activate t2", "focus"]);
    assert.equal(panes.close(T1), true);
    assert.equal(panes.shown()?.active, T2);
    dispose();
  });

  it("Pane border を動かすと、すぐ木に重ねて出し、少し後に記録に書く", async () => {
    const { panes, treeNow, dispose } = setup(MIXED);
    assert.equal(panes.setBorder(B, 0.6), true);
    assert.equal(panes.resizeToward(T1, "right", 1), true);
    assert.equal(panes.bars().find((b) => b.key === B)?.ratio, 0.62);
    assert.equal(treeNow(), MIXED);
    await new Promise((r) => setTimeout(r, 80));
    assert.deepEqual(treeNow(), { ...MIXED, ratio: 0.62 });
    dispose();
  });

  it("1 つの Pane だけを出している間は、隣へ移らない。隠れている Pane を選ぶと、全部を戻す", () => {
    const { panes, dispose } = setup(MIXED);
    panes.setZoom();
    assert.equal(panes.shown()?.zoomed, true);
    assert.deepEqual(panes.bars(), []);
    assert.equal(panes.move("right"), false);
    assert.equal(panes.mixedZoom("pc", "w9")?.on, true);
    assert.equal(panes.focusPane(B), true);
    assert.equal(panes.shown()?.zoomed, false);
    assert.equal(panes.mixedZoom("dev", "w1")?.on, false);
    dispose();
  });

  it("地図には、ページの題と DB の接続の名前も出る", () => {
    const { panes, dispose } = setup(right(leaf(T1), right(leaf(B), leaf(D))));
    assert.deepEqual(
      panes.cells().map((c) => [c.id, c.kind, c.title, c.active]),
      [
        [T1, "terminal", undefined, true],
        [B, "browser", "A", false],
        [D, "db", "main", false],
      ],
    );
    dispose();
  });

  it("ターミナルの Pane を分けると、足した Pane のキーを返す。ページは分けられない", async () => {
    const { panes, calls, dispose } = setup(MIXED);
    assert.equal(await panes.split("down", X1), paneKey("pc", "w9", "t3"));
    assert.equal(await panes.split("down", B), undefined);
    assert.deepEqual(calls, ["w9 activate t1", "split pc w9 t1 down"]);
    dispose();
  });
});

describe("浮かせた Pane", () => {
  it("並びから外れ、ほかの Pane が場所を埋める。戻すと、元の場所に戻る", () => {
    const { panes, treeNow, dispose } = setup(MIXED);
    assert.equal(panes.floatPane(B), true);
    const t = panes.shown();
    assert.deepEqual(t?.tree, right(leaf(T1), right(leaf(T2), leaf(X1))));
    assert.deepEqual(t?.whole, MIXED);
    assert.equal(t?.float?.leaf, B);
    assert.equal(t?.active, B);
    assert.deepEqual(treeNow(), MIXED);
    panes.floatPane(B);
    assert.deepEqual(panes.shown()?.tree, MIXED);
    assert.equal(panes.shown()?.float, undefined);
    dispose();
  });

  it("浮くのは、いつも 1 つだけ", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.floatPane(T1);
    assert.equal(panes.shown()?.float?.leaf, T1);
    assert.deepEqual(
      panes.cells().map((c) => [c.id, !!c.floating]),
      [
        [B, false],
        [T2, false],
        [X1, false],
        [T1, true],
      ],
    );
    dispose();
  });

  it("Pane が 1 つしか無ければ、浮かせられない", () => {
    const { panes, dispose } = setup(leaf(T1));
    assert.equal(panes.floatPane(T1), false);
    assert.equal(panes.toggleFloat(), false);
    dispose();
  });

  it("隠すと、その前にキーを向けていた Pane に戻り、出すと、浮かせた Pane に向く", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    panes.activate(B);
    assert.equal(panes.toggleFloat(), true);
    assert.equal(panes.shown()?.active, X1);
    assert.equal(panes.shown()?.float?.hidden, true);
    assert.equal(panes.toggleFloat(), true);
    assert.equal(panes.shown()?.active, B);
    assert.equal(panes.shown()?.float?.hidden, false);
    dispose();
  });

  it("浮かせてすぐ隠すと、元の場所の隣の Pane に戻る", () => {
    const { panes, dispose } = setup();
    panes.floatPane(T1);
    panes.toggleFloat();
    assert.equal(panes.shown()?.active, T2);
    assert.equal(panes.shown()?.float?.hidden, true);
    dispose();
  });

  it("隠した Pane には、向きのキーでは移らない。じかに選べば出る", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    panes.toggleFloat();
    assert.equal(panes.move("right"), false);
    assert.equal(panes.neighborOf(X1, "right"), B);
    assert.equal(panes.focusPane(B), true);
    assert.equal(panes.shown()?.float?.hidden, false);
    dispose();
  });

  it("右の端の先で浮いた Pane に移り、左で並びに戻る", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.activate(X1);
    assert.equal(panes.move("right"), true);
    assert.equal(panes.shown()?.active, B);
    assert.equal(panes.move("left"), true);
    assert.notEqual(panes.shown()?.active, B);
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
    assert.equal(panes.setBorder(T3, 0.3), true);
    assert.equal(panes.swap("right", T1), true);
    assert.equal(panes.swap("left", T2), false);
    assert.deepEqual(calls, ["w1 border t2 0.3", "w1 swap t1 with t3"]);
    dispose();
  });

  it("リサイズは、浮いた Pane の大きさを変える", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    const was = panes.shown()!.float!.rect;
    assert.equal(panes.resizeToward(B, "left", 1), true);
    const now = panes.shown()!.float!.rect;
    assert.ok(now.w < was.w);
    assert.equal(now.x, was.x);
    panes.setFloatRect({ ...now, x: 5 });
    assert.equal(panes.shown()!.float!.rect.x, 1 - now.w);
    dispose();
  });

  it("1 つの Pane だけを出している間は、浮かせない。表示・非表示のキーで、全部を戻して出す", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(B);
    panes.setZoom(true);
    assert.equal(panes.shown()?.float, undefined);
    assert.equal(panes.toggleFloat(), true);
    assert.equal(panes.shown()?.zoomed, false);
    assert.equal(panes.shown()?.float?.leaf, B);
    dispose();
  });

  it("浮かせた Pane が閉じたら、忘れる", () => {
    const { panes, groups, dispose } = setup();
    panes.floatPane(T2);
    const g = groups.get(termKey("dev", "w1"))!;
    g.list.pop();
    g.layout = leaf("t1");
    changed.run();
    assert.equal(panes.toggleFloat(), false);
    assert.equal(panes.shown()?.float, undefined);
    dispose();
  });

  it("右端に隠している間は、大きさを変えない", () => {
    const { panes, dispose } = setup(MIXED);
    panes.floatPane(T1);
    panes.toggleFloat();
    const was = panes.shown()!.float!.rect;
    const tab = panes.tabWith("dev", "w1");
    assert.equal(panes.resizeToward(T1, "left", 1, tab), false);
    assert.deepEqual(panes.shown()!.float!.rect, was);
    dispose();
  });

  it("Detached Window に出している Tab では、並びの元の場所にあるものとして扱う", () => {
    for (const tree of [undefined, MIXED]) {
      const { panes, calls, treeNow, detach, dispose } = setup(tree);
      panes.floatPane(T1);
      const was = panes.shown()!.float!.rect;
      detach(true);
      const tab = panes.tabWith("dev", "w1")!;
      assert.equal(tab.float, undefined);
      assert.deepEqual(tab.tree, tab.whole);
      assert.equal(panes.resizeToward(T1, "right", 1, tab), true);
      assert.equal(panes.swap("right", T1, tab), true);
      if (tree) assert.notDeepEqual(treeNow(), MIXED);
      else assert.ok(calls.includes("w1 swap t1 right"));
      assert.equal(panes.floatPane(T1), false);
      assert.equal(panes.toggleFloat(), false);
      // Main Window に戻すと、また浮く。見えない間の操作で、大きさは変わっていない
      detach(false);
      assert.deepEqual(panes.shown()!.float?.rect, was);
      dispose();
    }
  });
});
