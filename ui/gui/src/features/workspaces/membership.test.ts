import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  addPage,
  addTerm,
  dropTab,
  moveTabTo,
  reconcile,
  settle,
} from "./membership.ts";
import { paneKey } from "./mixed.ts";
import type { Gws, GwsState } from "./model.ts";
import { browserKey, termKey, type TabRef } from "./refs.ts";

const term = (ws: string): TabRef => ({
  kind: "term",
  target: "local",
  ws,
  title: "",
});
const page = (id: string) => ({ kind: "browser", id }) as const;
const key = (ws: string) => termKey("local", ws);

/** g1：ターミナルの a・b と、ブラウザの p。a と p を 1 つの Tab に並べ、最後に使ったのは a。g2：ターミナルの c。 */
function start(): GwsState {
  const g1: Gws = {
    id: "g1",
    name: "",
    num: 1,
    tabs: [term("a"), page("p"), term("b")],
    mixed: [
      {
        id: "m1",
        tree: {
          dir: "right",
          ratio: 0.5,
          a: { pane: paneKey("local", "a", "1") },
          b: { pane: browserKey("p") },
        },
      },
    ],
    term: { target: "local", ws: "a" },
  };
  const g2: Gws = {
    id: "g2",
    name: "",
    num: 2,
    tabs: [term("c")],
    term: { target: "local", ws: "c" },
  };
  return { list: [g1, g2] };
}

/** どのワークスペースの組も term も、その中身だけを指しているか */
function assertConsistent(s: GwsState): void {
  assert.equal(settle(s, s), s);
}

describe("中身の並びを変えると、組と、最後に使ったターミナルのタブも合う", () => {
  it("ターミナルのタブを外す：組は無くなり、隣のターミナルのタブが最後に使ったものになる", () => {
    const s = dropTab(start(), key("a"));
    assert.equal(s.list[0].mixed, undefined);
    assert.deepEqual(s.list[0].term, { target: "local", ws: "b" });
    assertConsistent(s);
  });

  it("ページのタブを外す：組は無くなり、最後に使ったターミナルのタブは変わらない", () => {
    const s = dropTab(start(), browserKey("p"));
    assert.equal(s.list[0].mixed, undefined);
    assert.deepEqual(s.list[0].term, { target: "local", ws: "a" });
    assertConsistent(s);
  });

  it("別のワークスペースへ移す：組ごと移り、移動元の最後に使ったターミナルのタブは隣になる", () => {
    const s = moveTabTo(start(), key("a"), "g2", null)!;
    assert.equal(s.list[0].mixed, undefined);
    assert.equal(s.list[1].mixed?.[0].id, "m1");
    assert.deepEqual(s.list[0].term, { target: "local", ws: "b" });
    assert.deepEqual(s.list[1].term, { target: "local", ws: "c" });
    assertConsistent(s);
  });

  it("ほかのワークスペースに入っていたターミナルのタブを足す：元のワークスペースの組と最後に使ったものも合う", () => {
    const s = addTerm(start(), "g2", "local", "a");
    assert.equal(s.list[0].mixed, undefined);
    assert.deepEqual(s.list[0].term, { target: "local", ws: "b" });
    assert.deepEqual(s.list[1].term, { target: "local", ws: "a" });
    assertConsistent(s);
  });

  it("マシンの一覧から消える：組も最後に使ったものも合う", () => {
    const { state } = reconcile(start(), {
      lists: { local: ["b", "c"].map((id) => ({ id, title: "" })) },
    });
    assert.equal(state.list[0].mixed, undefined);
    assert.deepEqual(state.list[0].term, { target: "local", ws: "b" });
    assertConsistent(state);
  });

  it("変えることが無ければ、同じ記録を返す", () => {
    const s = start();
    assert.equal(settle(s, s), s);
    assert.equal(dropTab(s, key("none")), s);
    assert.equal(addPage(s, "g2", page("p")), s); // もうどこかにある
  });
});
