// 1 つの Tab に種類の違う Pane を並べる記録（mixed.ts。#753）を確かめる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import {
  changedTargets,
  displayTabs,
  joinTab,
  leafRef,
  leaveTab,
  mixedOf,
  paneKey,
  paneOfKey,
  renameMixed,
  sameTabAfter,
  setSharedTree,
  sharedTree,
  stepDisplay,
  tidy,
} from "./mixed.ts";
import {
  after,
  browserKey,
  dbKey,
  dropTerm,
  moveTabBefore,
  moveTabStep,
  moveTabTo,
  parseGws,
  refKey,
  removeBrowser,
  termKey,
  type Gws,
  type GwsState,
  type TabRef,
} from "./model.ts";

const leaf = (pane: string): PaneLayout => ({ pane });
const right = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
  dir: "right",
  ratio,
  a,
  b,
});
const down = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
  dir: "down",
  ratio,
  a,
  b,
});

const T1 = termKey("dev", "w1");
const T2 = termKey("dev", "w2");
const B = browserKey("b1");
const D = dbKey("d1");
const p = (id: string, ws = "w1") => paneKey("dev", ws, id);

const term = (ws: string): TabRef => ({
  kind: "term",
  target: "dev",
  ws,
  title: ws,
});
/** ワークスペース g1（ターミナル w1・ブラウザ b1・DB d1・ターミナル w2）と、空の g2。 */
const state = (over: Partial<Gws> = {}): GwsState => ({
  list: [
    {
      id: "g1",
      name: "",
      num: 1,
      tabs: [
        term("w1"),
        { kind: "browser", id: "b1" },
        { kind: "db", id: "d1", target: "dev", connection: "main" },
        term("w2"),
      ],
      term: { target: "dev", ws: "w1" },
      ...over,
    },
    { id: "g2", name: "", num: 2, tabs: [] },
  ],
});
const keys = (s: GwsState, i = 0) =>
  displayTabs(s.list[i]).map((d) => d.refs.map(refKey));

/** w1（t1|t2）の t2 の下に、ブラウザを並べ、その右に DB を並べたもの。 */
function three(): GwsState {
  const a = joinTab(
    state(),
    "g1",
    { leaf: p("t2"), plain: right(leaf(p("t1")), leaf(p("t2"))), dir: "down" },
    leaf(B),
    "m1",
  );
  return joinTab(a, "g1", { leaf: B, plain: leaf(B), dir: "right" }, leaf(D));
}

describe("葉のキー", () => {
  it("ターミナルの Pane は、そのタブに、ページと DB は自分に戻る", () => {
    assert.deepEqual(paneOfKey(p("t1")), {
      target: "dev",
      ws: "w1",
      pane: "t1",
    });
    assert.equal(leafRef(p("t1")), T1);
    assert.equal(leafRef(B), B);
    assert.equal(leafRef(T1), T1);
    assert.equal(paneOfKey(B), undefined);
  });
});

describe("joinTab", () => {
  it("Pane の隣に、別の Tab の中身を並べる。サイドバーでは 1 つの Tab になる", () => {
    const s = three();
    assert.deepEqual(keys(s), [[T1, B, D], [T2]]);
    assert.deepEqual(
      s.list[0].mixed?.map((m) => [m.id, m.tree]),
      [
        [
          "m1",
          right(leaf(p("t1")), down(leaf(p("t2")), right(leaf(B), leaf(D)))),
        ],
      ],
    );
  });

  it("並びで離れた中身は、相手の Tab のすぐ後ろへ動く", () => {
    const s = joinTab(
      state(),
      "g1",
      { leaf: B, plain: leaf(B), dir: "left" },
      leaf(p("t1", "w2")),
    );
    assert.deepEqual(keys(s), [[T1], [B, T2], [D]]);
    assert.deepEqual(
      s.list[0].mixed?.[0].tree,
      right(leaf(p("t1", "w2")), leaf(B)),
    );
  });

  it("ほかの組にあった中身は、そこから外れる。残りが 1 つなら、その組は無くなる", () => {
    const a = joinTab(
      state(),
      "g1",
      { leaf: B, plain: leaf(B), dir: "right" },
      leaf(D),
    );
    const s = joinTab(
      a,
      "g1",
      { leaf: p("t1"), plain: leaf(p("t1")), dir: "right" },
      leaf(D),
    );
    assert.deepEqual(keys(s), [[T1, D], [B], [T2]]);
    assert.equal(s.list[0].mixed?.length, 1);
  });

  it("同じ Tab にもうある中身・無い葉・無い中身では、変えない", () => {
    const s = three();
    const at = { leaf: p("t1"), plain: leaf(p("t1")), dir: "right" as const };
    assert.equal(joinTab(s, "g1", at, leaf(D)), s);
    assert.equal(joinTab(s, "g1", { ...at, leaf: p("t9") }, leaf(T2)), s);
    assert.equal(joinTab(s, "g1", at, leaf(browserKey("none"))), s);
    assert.equal(joinTab(s, "g9", at, leaf(T2)), s);
  });
});

describe("leaveTab", () => {
  it("組から出した中身は、元の Tab のすぐ後ろの Tab になる", () => {
    const s = leaveTab(three(), "g1", B);
    assert.deepEqual(keys(s), [[T1, D], [B], [T2]]);
    assert.deepEqual(
      s.list[0].mixed?.[0].tree,
      right(leaf(p("t1")), down(leaf(p("t2")), leaf(D))),
    );
    // もう 1 つ出すと、ふつうの Tab に戻る
    const plain = leaveTab(s, "g1", D);
    assert.equal(plain.list[0].mixed, undefined);
    assert.deepEqual(keys(plain), [[T1], [D], [B], [T2]]);
  });
});

describe("tidy", () => {
  it("閉じた中身の Pane を外し、中身が 1 つになった組を外す", () => {
    const a = tidy(removeBrowser(three(), "b1"));
    assert.deepEqual(
      a.list[0].mixed?.[0].tree,
      right(leaf(p("t1")), down(leaf(p("t2")), leaf(D))),
    );
    const b = tidy(dropTerm(a, "dev", "w1"));
    assert.equal(b.list[0].mixed, undefined);
    assert.deepEqual(keys(b), [[D], [T2]]);
  });

  it("変わらなければ、同じ記録を返す", () => {
    const s = three();
    assert.equal(tidy(s), s);
  });
});

describe("記録の読み書き", () => {
  it("書いて読むと、同じ並びになる", () => {
    const s = renameMixed(three(), "m1", " dev ");
    assert.equal(s.list[0].mixed?.[0].name, "dev");
    assert.deepEqual(parseGws(JSON.parse(JSON.stringify(s))), s);
  });

  it("形の違う組・無い中身だけの組は捨てる（中身のタブは残る）", () => {
    const raw = JSON.parse(JSON.stringify(three()));
    raw.list[0].mixed = [
      { id: "x", tree: { dir: "right" } },
      { id: "y", tree: right(leaf(browserKey("no")), leaf(B)) },
      7,
    ];
    const s = parseGws(raw);
    assert.equal(s.list[0].mixed, undefined);
    assert.equal(s.list[0].tabs.length, 4);
  });
});

describe("Tab を動かす", () => {
  it("組は、中身ごと動く", () => {
    const s = three();
    // 1 つ下へ（隣の Tab を飛び越える）
    const a = moveTabStep(s, "g1", B, "down");
    assert.deepEqual(a && keys(a), [[T2], [T1, B, D]]);
    // 端では動かない
    assert.equal(a && moveTabStep(a, "g1", B, "down"), null);
    const b = a && moveTabBefore(a, "g1", D, T2);
    assert.deepEqual(b && keys(b), [[T1, B, D], [T2]]);
    // 自分の中へは動かない
    assert.equal(moveTabBefore(s, "g1", T1, D), null);
  });

  it("ふつうの Tab は、組の前へ動く（組の間には入らない）", () => {
    const s = moveTabBefore(three(), "g1", T2, D);
    assert.deepEqual(s && keys(s), [[T2], [T1, B, D]]);
  });

  it("別のワークスペースへ移しても、組のまま。最後に使ったターミナルのタブは、残ったものになる", () => {
    const s = moveTabTo(three(), D, "g2", null);
    assert.deepEqual(s && keys(s), [[T2]]);
    assert.deepEqual(s && keys(s, 1), [[T1, B, D]]);
    assert.equal(s?.list[0].mixed, undefined);
    assert.equal(s?.list[1].mixed?.[0].id, "m1");
    assert.deepEqual(s?.list[0].term, { target: "dev", ws: "w2" });
  });
});

describe("閉じたあと・順に回る", () => {
  it("組の中身を閉じると、同じ Tab の次の中身（無ければ前）を出す", () => {
    const g = three().list[0];
    assert.equal(refKey(after(g, B)!), D);
    assert.equal(refKey(after(g, D)!), B);
    assert.equal(sameTabAfter(g, T2), undefined);
    assert.equal(refKey(after(g, T2)!), D);
  });

  it("同じ Tab に別のターミナルのタブがあれば、最後に使ったターミナルのタブを、そこへ渡す", () => {
    const joined = joinTab(
      state({ tabs: [term("w1"), term("w3"), term("w2")] }),
      "g1",
      { leaf: p("t1"), plain: leaf(p("t1")), dir: "right" },
      leaf(p("t1", "w2")),
    );
    const s = dropTerm(joined, "dev", "w1");
    assert.deepEqual(s.list[0].term, { target: "dev", ws: "w2" });
  });

  it("stepDisplay は、Tab を並びの順に回る", () => {
    const list = displayTabs(three().list[0]);
    assert.equal(stepDisplay(list, B, "next")?.key, T2);
    assert.equal(stepDisplay(list, T2, "next")?.key, T1);
    assert.equal(stepDisplay(list, T1, "prev")?.key, T2);
    assert.equal(stepDisplay(list.slice(0, 1), T1, "next"), undefined);
  });
});

describe("ターミナルのタブから見た木", () => {
  it("自分の Pane はマシンの中の id、ほかの葉はキーのまま。書き戻すと、組の木になる", () => {
    const s = three();
    const t = sharedTree(s, "dev", "w1")!;
    assert.deepEqual(
      t,
      right(leaf("t1"), down(leaf("t2"), right(leaf(B), leaf(D)))),
    );
    assert.equal(sharedTree(s, "dev", "w2"), undefined);
    const next = setSharedTree(s, "dev", "w1", right(leaf("t3"), t));
    assert.deepEqual(
      mixedOf(next.list[0], T1)?.tree,
      right(leaf(p("t3")), s.list[0].mixed![0].tree),
    );
    assert.deepEqual(changedTargets(next, s), ["dev"]);
    assert.deepEqual(changedTargets(s, s), []);
    // Pane がまだ分からないターミナルのタブの場所も数える（増えた Pane に替えるため）
    const pending = joinTab(
      state(),
      "g1",
      { leaf: B, plain: leaf(B), dir: "down" },
      leaf(T2),
    );
    assert.deepEqual(changedTargets(pending, state()), ["dev"]);
  });
});
