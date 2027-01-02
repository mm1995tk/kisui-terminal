import { describe, expect, it } from "vitest";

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
  expect(settle(s, s)).toBe(s);
}

describe("中身の並びを変えると、組と、最後に使ったターミナルのタブも合う", () => {
  it("ターミナルのタブを外す：組は無くなり、隣のターミナルのタブが最後に使ったものになる", () => {
    const s = dropTab(start(), key("a"));
    expect(s.list[0].mixed).toBeUndefined();
    expect(s.list[0].term).toStrictEqual({ target: "local", ws: "b" });
    assertConsistent(s);
  });

  it("ページのタブを外す：組は無くなり、最後に使ったターミナルのタブは変わらない", () => {
    const s = dropTab(start(), browserKey("p"));
    expect(s.list[0].mixed).toBeUndefined();
    expect(s.list[0].term).toStrictEqual({ target: "local", ws: "a" });
    assertConsistent(s);
  });

  it("別のワークスペースへ移す：組ごと移り、移動元の最後に使ったターミナルのタブは隣になる", () => {
    const s = moveTabTo(start(), key("a"), "g2", null)!;
    expect(s.list[0].mixed).toBeUndefined();
    expect(s.list[1].mixed?.[0].id).toBe("m1");
    expect(s.list[0].term).toStrictEqual({ target: "local", ws: "b" });
    expect(s.list[1].term).toStrictEqual({ target: "local", ws: "c" });
    assertConsistent(s);
  });

  it("ほかのワークスペースに入っていたターミナルのタブを足す：元のワークスペースの組と最後に使ったものも合う", () => {
    const s = addTerm(start(), "g2", "local", "a");
    expect(s.list[0].mixed).toBeUndefined();
    expect(s.list[0].term).toStrictEqual({ target: "local", ws: "b" });
    expect(s.list[1].term).toStrictEqual({ target: "local", ws: "a" });
    assertConsistent(s);
  });

  it("マシンの一覧から消える：組も最後に使ったものも合う", () => {
    const { state } = reconcile(start(), {
      lists: { local: ["b", "c"].map((id) => ({ id, title: "" })) },
    });
    expect(state.list[0].mixed).toBeUndefined();
    expect(state.list[0].term).toStrictEqual({ target: "local", ws: "b" });
    assertConsistent(state);
  });

  it("変えることが無ければ、同じ記録を返す", () => {
    const s = start();
    expect(settle(s, s)).toBe(s);
    expect(dropTab(s, key("none"))).toBe(s);
    expect(addPage(s, "g2", page("p"))).toBe(s); // もうどこかにある
  });
});
