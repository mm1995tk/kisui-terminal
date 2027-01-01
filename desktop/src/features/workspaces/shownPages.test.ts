import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { Gws } from "./model.ts";

// node では solid-js が SSR 用の版に解決され、effect が動かないので、ブラウザ用の版に向ける
registerHooks({
  resolve(specifier, context, next) {
    return specifier === "solid-js"
      ? next(specifier, { ...context, conditions: ["browser", "import"] })
      : next(specifier, context);
  },
});
const { createShownPages, dropIn, loadViews, moveIn, SHOWN_PAGES_KEY, showIn } =
  await import("./shownPages.ts");

describe("ワークスペースごとに出しているページのタブ", () => {
  it("出すものを替える。ターミナルのタブ（null）に戻せる。ほかのワークスペースは変えない", () => {
    const v = showIn({ g2: "d" }, "g1", "b");
    assert.deepEqual(v, { g1: "b", g2: "d" });
    assert.equal(showIn(v, "g1", "b"), v);
    const back = showIn(v, "g1", null);
    assert.deepEqual(back, { g2: "d" });
    assert.equal(showIn(back, "g1", null), back);
  });

  it("閉じたタブを出していたワークスペースは、ターミナルのタブに戻る。出していなければそのまま", () => {
    const v = dropIn({ g1: "db1", g2: "d" }, "db1");
    assert.deepEqual(v, { g2: "d" });
    assert.equal(dropIn(v, "db1"), v);
  });

  it("タブを別のワークスペースへ移したら、移動元は出すのをやめ、show のときだけ移動先で出す（#308）", () => {
    const v = { g1: "b" };
    const to = { from: "g1", to: "g2" };
    assert.deepEqual(moveIn(v, { ...to, tab: "b", show: true }), { g2: "b" });
    assert.deepEqual(moveIn(v, { ...to, tab: "b", show: false }), {});
    // 移動元が出していないタブを移しても、移動元の表示は変えない
    assert.equal(moveIn(v, { ...to, tab: "a", show: false }), v);
  });

  it("出さずに移すときは、移動先が出していたページのタブを覚えさせる（覚えずに最初のタブを出していたワークスペースの先頭に入れても、出すタブが替わらない）", () => {
    const to = { from: "g1", to: "g2", show: false };
    for (const tab of ["a", null])
      assert.deepEqual(moveIn({}, { ...to, tab, destShown: "d" }), {
        g2: "d",
      });
    // 移動先がターミナルのタブを出していた（destShown が無い）なら、何も覚えさせない
    const none = {};
    assert.equal(moveIn(none, { ...to, tab: null }), none);
  });

  it("ターミナルのタブを移して出すときは、移動先が覚えているページのタブを外す。移動元の表示は変えない", () => {
    assert.deepEqual(
      moveIn(
        { g1: "b", g2: "d" },
        { tab: null, from: "g1", to: "g2", show: true },
      ),
      { g1: "b" },
    );
  });

  it("記録だけが残っているブラウザのタブは出さない。ほかの種類は、あるかを確かめない", () => {
    const p = createShownPages({ hasBrowser: (id) => id === "b" });
    const g: Gws = {
      id: "g1",
      name: "",
      num: 1,
      tabs: [
        { kind: "term", target: "pc", ws: "w1", title: "" },
        { kind: "browser", id: "b" },
        { kind: "browser", id: "gone" },
        { kind: "empty", id: "e1" },
      ],
      term: { target: "pc", ws: "w1" },
    };
    p.show("g1", { kind: "browser", id: "gone" });
    assert.equal(p.pageOf(g), undefined);
    p.show("g1", { kind: "browser", id: "b" });
    assert.equal(p.pageOf(g)?.id, "b");
    p.show("g1", { kind: "empty", id: "e1" });
    assert.equal(p.pageOf(g)?.id, "e1");
    p.show("g1", null);
    assert.equal(p.pageOf(g), undefined);
  });
});

describe("出しているページのタブを、次の起動まで覚える", () => {
  const db = (id: string) => ({ kind: "db" as const, id });
  /** 記録 saved（JSON の文字）から始める。now は、今の記録 */
  const open = (saved: string | null) => {
    let raw = saved;
    const store = {
      getItem: (k: string) => (k === SHOWN_PAGES_KEY ? raw : null),
      setItem: (_: string, v: string) => void (raw = v),
    };
    const pages = createShownPages({ store, hasBrowser: () => true });
    return { pages, now: () => loadViews(store) };
  };

  it("無い・壊れている・形の違う記録は捨てる", () => {
    for (const v of [null, "", "{", "null", "[]", "1"])
      assert.deepEqual(open(v).now(), {}, String(v));
    assert.deepEqual(open('{"g1":"a","g2":1}').now(), { g1: "a" });
  });

  it("restore するまでは出さないが、記録は残す。restore すると出す", () => {
    const { pages, now } = open('{"g1":"a","g2":"b"}');
    assert.deepEqual(pages.views(), {});
    pages.show("g3", db("c"));
    assert.deepEqual(pages.views(), { g3: "c" });
    assert.deepEqual(now(), { g1: "a", g2: "b", g3: "c" });
    pages.restore();
    assert.deepEqual(pages.views(), { g1: "a", g2: "b", g3: "c" });
  });

  it("restore の前に選び直した・閉じたものと、except のワークスペースは、戻さない", () => {
    const { pages, now } = open('{"g1":"a","g2":"b","g3":"c","g4":"d"}');
    pages.show("g1", null);
    pages.drop("b");
    pages.restore("g3");
    assert.deepEqual(pages.views(), { g4: "d" });
    assert.deepEqual(now(), { g4: "d" });
    // 2 回目は何もしない
    pages.show("g4", null);
    pages.restore();
    assert.deepEqual(pages.views(), {});
  });
});
