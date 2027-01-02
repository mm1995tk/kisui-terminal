import { describe, expect, it } from "vitest";

import { moveIn } from "./shownPages.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import {
  addPage,
  addTerm,
  dropTab,
  moveTabBefore,
  moveTabStep,
  moveTabTo,
  reconcile,
} from "./membership.ts";
import {
  addBrowserWorkspace,
  addEmptyWorkspace,
  addWorkspace,
  autoName,
  browserKey,
  browserOriginOf,
  dbKey,
  dbLabel,
  dbRefLabel,
  dbRefParams,
  dbTabsOf,
  displayName,
  EMPTY_GWS,
  freeNum,
  GWS_KEY,
  gwsOfBrowser,
  gwsOfDb,
  gwsByName,
  gwsOfTerm,
  hiddenGws,
  loadGws,
  move,
  moveBefore,
  shownContent,
  gwsOfTab,
  steppableTabs,
  visibleTabs,
  refKey,
  nameError,
  nameErrorText,
  gwsByRef,
  gwsNameErrorText,
  gwsTabsOf,
  isGwsIdLike,
  newGwsId,
  newDbTabId,
  parseGws,
  removeGws,
  rename,
  renameBrowser,
  renamePage,
  repTerm,
  saveGws,
  setActiveTerm,
  shownPage,
  termKey,
  type Gws,
  type GwsState,
} from "./model.ts";

const term = (target: string, ws: string, title = ws) =>
  ({ kind: "term", target, ws, title }) as const;
const ids = (s: GwsState) => s.list.map((g) => g.id);
const nums = (s: GwsState) => s.list.map((g) => g.num);
const list = (...ws: string[]) => ws.map((id) => ({ id, title: id }));

/** 番号 1・2 の 2 つのワークスペース（g1 は a の w1 と b の w2、g2 は a の w3）。 */
function two(): GwsState {
  let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
  s = {
    list: [{ ...s.list[0], tabs: [...s.list[0].tabs, term("b", "w2")] }],
  };
  return addWorkspace(s, "a", "w3", "w3", "g2");
}

describe("番号の名前", () => {
  it("名前を付けていなければ ws1・ws2…、付ければその名前、空にすれば番号の名前に戻る", () => {
    let s = two();
    expect(s.list.map(displayName)).toStrictEqual(["ws1", "ws2"]);
    s = rename(s, "g1", "  調査 ");
    expect(displayName(s.list[0])).toBe("調査");
    s = rename(s, "g1", "");
    expect(displayName(s.list[0])).toBe("ws1");
    expect(autoName(7)).toBe("ws7");
    expect(rename(s, "g1", "")).toBe(s);
    expect(rename(s, "nope", "x")).toBe(s);
  });

  it("番号は、作ったときに空いている一番小さい番号。閉じるまで変えない", () => {
    let s = two();
    expect(freeNum(s.list)).toBe(3);
    // 1 番のタブが全部閉じても、1 番は空のまま残る（#307）
    s = reconcile(s, {
      lists: { a: list("w3"), b: list() },
    }).state;
    expect(nums(s)).toStrictEqual([1, 2]);
    expect(s.list[0].tabs).toStrictEqual([]);
    // 1 番を閉じたら、次に作るワークスペースが 1 番になる。2 番は変わらない
    s = removeGws(s, "g1");
    expect(nums(s)).toStrictEqual([2]);
    s = addWorkspace(s, "a", "w4");
    expect(nums(s)).toStrictEqual([2, 1]);
    // 名前を付けても、番号は変わらない
    s = rename(s, "g2", "x");
    expect(nums(s)).toStrictEqual([2, 1]);
  });

  it("名前に付けられない理由", () => {
    expect(nameError("a".repeat(100))).toBeUndefined();
    expect(nameError("a".repeat(101))).toBe("too_long");
    expect(nameError("a\nb")).toBe("control");
    expect(nameError("")).toBeUndefined();
  });
});

describe("ワークスペースの操作", () => {
  it("ターミナルのタブを、ワークスペースの一番後ろに足して、最後に使ったタブにする", () => {
    const s = addTerm(two(), "g2", "b", "w9", "新");
    expect(s.list[1].tabs).toStrictEqual([
      term("a", "w3"),
      term("b", "w9", "新"),
    ]);
    expect(s.list[1].term).toStrictEqual({ target: "b", ws: "w9" });
    expect(addTerm(s, "g2", "b", "w9")).toBe(s); // もう入っている
    expect(addTerm(s, "nope", "b", "w8")).toBe(s);
  });

  it("activate が false なら、最後に使っていたタブを変えない（ほかにターミナルのタブが無ければ、足したタブ。kisui pane open）", () => {
    const s = addTerm(two(), "g2", "b", "w9", "", false);
    expect(s.list[1].tabs).toStrictEqual([
      term("a", "w3"),
      term("b", "w9", ""),
    ]);
    expect(s.list[1].term).toStrictEqual({ target: "a", ws: "w3" });
    const e = addTerm(
      addEmptyWorkspace(two(), "", "g3"),
      "g3",
      "b",
      "w9",
      "",
      false,
    );
    expect(e.list[2].term).toStrictEqual({ target: "b", ws: "w9" });
  });

  it("画面に出す名前でワークスペースを探す（kisui pane open --workspace）", () => {
    let s = rename(two(), "g1", "review");
    expect(gwsByName(s, " review ").map((g) => g.id)).toStrictEqual(["g1"]);
    expect(gwsByName(s, "ws2").map((g) => g.id)).toStrictEqual(["g2"]);
    expect(gwsByName(s, "ws1")).toStrictEqual([]);
    expect(gwsByName(s, "")).toStrictEqual([]);
    s = rename(s, "g2", "review");
    expect(gwsByName(s, "review").map((g) => g.id)).toStrictEqual(["g1", "g2"]);
  });

  it("作った直後に別のワークスペースとして入っていたら、そこから移す（空になれば並びから外す）", () => {
    const s = addTerm(
      addWorkspace(two(), "b", "w9", "w9", "g3"),
      "g1",
      "b",
      "w9",
    );
    expect(ids(s)).toStrictEqual(["g1", "g2"]);
    expect(gwsOfTerm(s, "b", "w9")?.id).toBe("g1");
  });

  it("知らせが返事より先に届く順（孤児として入る → 移す → 一覧から消える → 整理）で、閉じたタブの行が残らない", () => {
    // 知らせが先：整理は印なしで走り、新しいタブが別のワークスペースとして入る
    const lists = { b: [...list("w2"), { id: "w9", title: "新" }] };
    let s = reconcile(two(), { lists, keep: new Set() }).state;
    const orphan = gwsOfTerm(s, "b", "w9");
    expect(orphan && !["g1", "g2"].includes(orphan.id)).toBeTruthy();
    // 返事：addTerm が元のワークスペースへ移す。名前は引き継ぐ
    s = addTerm(s, "g1", "b", "w9");
    expect(ids(s)).toStrictEqual(["g1", "g2"]);
    expect(s.list[0].tabs.at(-1)).toStrictEqual(term("b", "w9", "新"));
    // 閉じた知らせ：印を付けていなければ、行は消える
    s = reconcile(s, { lists: { b: list("w2") }, keep: new Set() }).state;
    expect(gwsOfTerm(s, "b", "w9")).toBeUndefined();
    expect(ids(s)).toStrictEqual(["g1", "g2"]);
  });

  it("ターミナルのタブがもうどこかにあれば、足さない", () => {
    const s = two();
    expect(addWorkspace(s, "b", "w2")).toBe(s);
    expect(gwsOfTerm(s, "b", "w2")?.id).toBe("g1");
    expect(gwsOfTerm(s, "b", "nope")).toBeUndefined();
  });

  it("1 つ上・下へ動かす。端では動かさない", () => {
    const s = two();
    expect(ids(move(s, "g1", "down")!)).toStrictEqual(["g2", "g1"]);
    expect(ids(move(s, "g2", "up")!)).toStrictEqual(["g2", "g1"]);
    expect(move(s, "g1", "up")).toBeNull();
    expect(move(s, "g2", "down")).toBeNull();
    expect(move(s, "nope", "up")).toBeNull();
  });

  it("最後に使っていたターミナルのタブを覚え、帯が出すタブはフォーカスのタブ、無ければそれ、無ければ最初", () => {
    let s = two();
    const g = () => s.list[0];
    expect(repTerm(g())?.ws).toBe("w1");
    expect(repTerm(g(), { target: "b", id: "w2" })?.ws).toBe("w2");
    expect(repTerm(g(), { target: "b", id: "other" })?.ws).toBe("w1");
    s = setActiveTerm(s, "b", "w2");
    expect(repTerm(g())?.ws).toBe("w2");
    // 最後に使ったタブのマシンが切れていれば、つながっているマシンのタブにする。どれも切れていればそのまま
    expect(repTerm(g(), null, (t) => t === "a")?.ws).toBe("w1");
    expect(repTerm(g(), null, () => false)?.ws).toBe("w2");
    expect(repTerm(g(), { target: "b", id: "w2" }, () => false)?.ws).toBe("w2");
    expect(setActiveTerm(s, "b", "w2")).toBe(s);
    expect(setActiveTerm(s, "zz", "w2")).toBe(s);
  });

  it("ブラウザのタブを足す・名前を付ける・外す", () => {
    let s = two();
    s = addPage(s, "g1", { kind: "browser", id: "t1" });
    s = addPage(s, "g1", { kind: "browser", id: "t2" });
    expect(addPage(s, "g2", { kind: "browser", id: "t1" })).toBe(s); // どこかにあれば足さない
    expect(s.list[0].tabs.map((r) => r.kind)).toStrictEqual([
      "term",
      "term",
      "browser",
      "browser",
    ]);
    expect(gwsOfBrowser(s, "t2")?.id).toBe("g1");
    s = renameBrowser(s, "t1", " メモ ");
    expect(s.list[0].tabs[2]).toStrictEqual({
      kind: "browser",
      id: "t1",
      name: "メモ",
    });
    s = renameBrowser(s, "t1", "");
    expect(s.list[0].tabs[2]).toStrictEqual({ kind: "browser", id: "t1" });
    s = dropTab(s, browserKey("t1"));
    expect(gwsOfBrowser(s, "t1")).toBeUndefined();
    expect(dropTab(s, browserKey("t1"))).toBe(s);
  });

  it("切れているマシンのタブだけを記録から外す", () => {
    const s = dropTab(two(), termKey("b", "w2"));
    expect(s.list[0].tabs.map((r) => r.kind === "term" && r.ws)).toStrictEqual([
      "w1",
    ]);
    expect(dropTab(s, termKey("b", "w2"))).toBe(s);
  });

  it("最後のタブ（ターミナルのタブ）を外しても、ワークスペースは空のまま残る（#307）", () => {
    const s = setActiveTerm(two(), "a", "w3");
    const r = dropTab(s, termKey("a", "w3"));
    expect(ids(r)).toStrictEqual(["g1", "g2"]);
    expect(r.list[1].tabs).toStrictEqual([]);
    expect(r.list[1].num).toBe(2);
    // 最後に使っていたターミナルのタブの覚えは消す（隣のターミナルのタブが無い）
    expect(r.list[1].term).toBeUndefined();
    expect(repTerm(r.list[1])).toBeUndefined();
  });

  it("removeGws：ワークスペースを並びから外す（空のワークスペースも。#307）。無い id なら、そのまま", () => {
    const s = dropTab(two(), termKey("a", "w3"));
    expect(ids(removeGws(s, "g2"))).toStrictEqual(["g1"]);
    expect(ids(removeGws(s, "g1"))).toStrictEqual(["g2"]);
    expect(removeGws(s, "nope")).toBe(s);
  });

  it("最後に使っていたターミナルのタブを外すと、その隣（後ろ、無ければ前）のターミナルのタブを最後に使ったものにする", () => {
    // g1 は a の w1・b の w2・a の w4（間にブラウザのタブ）
    let s = addPage(two(), "g1", { kind: "browser", id: "t1" });
    s = addTerm(s, "g1", "a", "w4");
    s = setActiveTerm(s, "b", "w2");
    let r = dropTab(s, termKey("b", "w2"));
    expect(r.list[0].term).toStrictEqual({ target: "a", ws: "w4" });
    r = dropTab(r, termKey("a", "w4"));
    expect(r.list[0].term).toStrictEqual({ target: "a", ws: "w1" });
    // 一覧から消えた（reconcile）ときも同じ
    const rc = reconcile(s, {
      lists: { a: list("w1", "w3", "w4"), b: list() },
    }).state;
    expect(rc.list[0].term).toStrictEqual({ target: "a", ws: "w4" });
    // 最後に使っていたのでないタブを外しても、変えない
    expect(dropTab(s, termKey("a", "w1")).list[0].term).toStrictEqual({
      target: "b",
      ws: "w2",
    });
  });

  it("最後のターミナルのタブを外しても、ブラウザのタブがあれば、ワークスペースは残る（#257）", () => {
    const s = addPage(two(), "g2", { kind: "browser", id: "t1" });
    const r = dropTab(s, termKey("a", "w3"));
    expect(ids(r)).toStrictEqual(["g1", "g2"]);
    expect(r.list[1].tabs).toStrictEqual([{ kind: "browser", id: "t1" }]);
    expect(r.list[1].term).toBeUndefined();
    expect(repTerm(r.list[1])).toBeUndefined();
  });

  it("shownPage：ターミナルのタブがあれば出しているブラウザのタブだけ。無ければ、出しているもの、なければ最初のブラウザのタブ（#257）", () => {
    const all = () => true;
    const withTerm = addPage(two(), "g1", { kind: "browser", id: "t1" })
      .list[0];
    expect(shownPage(withTerm, undefined, all)?.id).toBeUndefined();
    expect(shownPage(withTerm, "t1", all)?.id).toBe("t1");
    expect(shownPage(withTerm, "t1", () => false)?.id).toBeUndefined();
    let s = addBrowserWorkspace(two(), "a", "g9");
    s = addPage(s, "g9", { kind: "browser", id: "b" });
    const only = s.list[2];
    expect(shownPage(only, undefined, all)?.id).toBe("a");
    expect(shownPage(only, "b", all)?.id).toBe("b");
    // 出しているタブが無くなっていれば、残っている最初のもの。他のワークスペースのタブは出さない
    expect(shownPage(only, "a", (id) => id === "b")?.id).toBe("b");
    expect(shownPage(only, "t1", all)?.id).toBe("a");
    expect(shownPage(only, undefined, () => false)?.id).toBeUndefined();
  });

  it("ブラウザのタブだけのワークスペースを足せる（#257）。最後のブラウザのタブを外しても、空のまま残る（#307）", () => {
    let s = addBrowserWorkspace(two(), "t1", "g9");
    expect(ids(s)).toStrictEqual(["g1", "g2", "g9"]);
    expect(s.list[2].num).toBe(3);
    expect(gwsOfBrowser(s, "t1")?.id).toBe("g9");
    expect(addBrowserWorkspace(s, "t1")).toBe(s);
    s = addPage(s, "g9", { kind: "browser", id: "t2" });
    s = dropTab(s, browserKey("t1"));
    expect(ids(s)).toStrictEqual(["g1", "g2", "g9"]);
    s = dropTab(s, browserKey("t2"));
    expect(ids(s)).toStrictEqual(["g1", "g2", "g9"]);
    expect(s.list[2].tabs).toStrictEqual([]);
  });

  it("addTerm：作ったばかりのタブのために整理が作ったワークスペースは、タブを移すと外す（空のワークスペースとして残さない）", () => {
    // 一覧の知らせが返事より先に届き、w9 が新しいワークスペース g3 に入ってしまった
    let s = addWorkspace(two(), "a", "w9", "w9", "g3");
    s = addTerm(s, "g1", "a", "w9");
    expect(ids(s)).toStrictEqual(["g1", "g2"]);
    // ユーザーの空のワークスペースは、ほかのワークスペースにタブを足しても残る
    s = dropTab(s, termKey("a", "w3"));
    s = addTerm(s, "g1", "a", "w10");
    expect(ids(s)).toStrictEqual(["g1", "g2"]);
    expect(s.list[1].tabs).toStrictEqual([]);
  });
});

describe("ドラッグでの並べ替え", () => {
  const three = (): GwsState => addWorkspace(two(), "b", "w9", "w9", "g3"); // g1, g2, g3

  it("ワークスペースを、落とした先の帯の前へ動かす（null なら一番後ろ）", () => {
    expect(ids(moveBefore(three(), "g3", "g1")!)).toStrictEqual([
      "g3",
      "g1",
      "g2",
    ]);
    expect(ids(moveBefore(three(), "g1", "g3")!)).toStrictEqual([
      "g2",
      "g1",
      "g3",
    ]);
    expect(ids(moveBefore(three(), "g1", null)!)).toStrictEqual([
      "g2",
      "g3",
      "g1",
    ]);
  });

  it("ワークスペースが動かないとき（今の場所・自分の前・id が無い）は null", () => {
    expect(moveBefore(three(), "g1", "g2")).toBeNull();
    expect(moveBefore(three(), "g3", null)).toBeNull();
    expect(moveBefore(three(), "g2", "g2")).toBeNull();
    expect(moveBefore(three(), "nope", "g1")).toBeNull();
  });

  it("タブを、同じワークスペースの中で動かす", () => {
    const s = addTerm(two(), "g1", "b", "w5", "x"); // g1: w1, w2, w5
    const k = (w: string, t = "b") => termKey(t, w);
    const a = moveTabBefore(s, "g1", k("w5"), termKey("a", "w1"))!;
    expect(
      a.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : "")),
    ).toStrictEqual(["w5", "w1", "w2"]);
    const z = moveTabBefore(s, "g1", termKey("a", "w1"), null)!;
    expect(
      z.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : "")),
    ).toStrictEqual(["w2", "w5", "w1"]);
    expect(z.list[1]).toBe(s.list[1]); // 他のワークスペースはそのまま
  });

  it("タブは別のワークスペースへ移さない（落とし先が別のワークスペースのタブなら、一番後ろ）", () => {
    const s = two();
    const z = moveTabBefore(s, "g1", termKey("a", "w1"), termKey("a", "w3"))!;
    expect(
      z.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : "")),
    ).toStrictEqual(["w2", "w1"]);
    expect(z.list[1]).toStrictEqual(s.list[1]);
  });

  it("タブが動かないとき（今の場所・id やキーが無い）は null", () => {
    const s = two();
    expect(
      moveTabBefore(s, "g1", termKey("a", "w1"), termKey("b", "w2")),
    ).toBeNull();
    expect(moveTabBefore(s, "g1", termKey("b", "w2"), null)).toBeNull();
    expect(moveTabBefore(s, "nope", termKey("a", "w1"), null)).toBeNull();
    expect(moveTabBefore(s, "g1", termKey("a", "zz"), null)).toBeNull();
  });
});

describe("reconcile", () => {
  it("どこにも入っていないターミナルのタブは、1 つにつき新しいワークスペースを 1 つ作る", () => {
    const { state } = reconcile(EMPTY_GWS, {
      lists: { a: list("w1", "w2"), b: list("w3") },
    });
    expect(state.list.map((g) => g.tabs.length)).toStrictEqual([1, 1, 1]);
    expect(nums(state)).toStrictEqual([1, 2, 3]);
    // もう一度合わせても変わらない
    const again = reconcile(state, {
      lists: { a: list("w1", "w2"), b: list("w3") },
    });
    expect(again.state).toBe(state);
    expect(again.close).toStrictEqual([]);
  });

  it("すでに入っているものは、そのワークスペースのまま（別のワークスペースを作らない）。タブの名前は最新にする", () => {
    const s = two();
    const { state } = reconcile(s, {
      lists: {
        a: [
          { id: "w1", title: "新しい名前" },
          { id: "w3", title: "w3" },
        ],
        b: list("w2"),
      },
    });
    expect(ids(state)).toStrictEqual(["g1", "g2"]);
    expect((state.list[0].tabs[0] as { title: string }).title).toBe(
      "新しい名前",
    );
  });

  it("一覧が分かっているマシンで、一覧に無いタブ（閉じたもの）は外す。つながっていない（一覧が分からない）マシンのタブは残す", () => {
    const s = two();
    const { state } = reconcile(s, { lists: { a: list("w1", "w3") } });
    // b は一覧が分からない。w2 は残る
    expect(state.list[0].tabs.length).toBe(2);
    const closed = reconcile(s, { lists: { a: list("w1", "w3"), b: list() } });
    expect(closed.state.list[0].tabs.length).toBe(1);
  });

  it("ターミナルのタブが 1 つも無くなったワークスペースは、ブラウザのタブがあれば残し（#257）、タブが 1 つも無くなっても残す（#307）", () => {
    const s = addPage(two(), "g2", { kind: "browser", id: "t1" });
    const r = reconcile(s, {
      lists: { a: list("w1"), b: list("w2") },
      browser: [{ id: "t1", target: "a", workspace: "w3" }],
    });
    expect(ids(r.state)).toStrictEqual(["g1", "g2"]);
    expect(r.state.list[1].tabs).toStrictEqual([{ kind: "browser", id: "t1" }]);
    expect(r.close).toStrictEqual([]);
    // ブラウザのタブも無くなれば、空のワークスペースになる（並びの場所・名前・番号は変わらない）
    const named = rename(r.state, "g2", "調査");
    const r2 = reconcile(named, {
      lists: { a: list("w1"), b: list("w2") },
      browser: [],
    });
    expect(ids(r2.state)).toStrictEqual(["g1", "g2"]);
    expect(r2.state.list[1].tabs).toStrictEqual([]);
    expect(displayName(r2.state.list[1])).toBe("調査");
    expect(r2.state.list[1].num).toBe(2);
    // 空のワークスペースは、もう一度合わせても変わらない
    const r3 = reconcile(r2.state, {
      lists: { a: list("w1"), b: list("w2") },
      browser: [],
    });
    expect(r3.state).toBe(r2.state);
  });

  it("ターミナルのタブから開いたのではないブラウザのタブ（workspace が空）がどこにも無ければ、新しいワークスペースを作る（#257）", () => {
    const r = reconcile(two(), {
      lists: { a: list("w1", "w3"), b: list("w2") },
      browser: [{ id: "t1", target: "a", workspace: "" }],
    });
    expect(ids(r.state).length).toStrictEqual(3);
    expect(r.state.list[2].tabs).toStrictEqual([{ kind: "browser", id: "t1" }]);
    expect(r.close).toStrictEqual([]);
    // もう入っていれば、足さない
    const again = reconcile(r.state, {
      lists: { a: list("w1", "w3"), b: list("w2") },
      browser: [{ id: "t1", target: "a", workspace: "" }],
    });
    expect(again.state).toBe(r.state);
  });

  it("どこにも入っていないブラウザのタブは、開いたときのターミナルのタブがあるワークスペースに入れる", () => {
    const s = two();
    const r = reconcile(s, {
      lists: { a: list("w1", "w3"), b: list("w2") },
      browser: [
        { id: "t1", target: "b", workspace: "w2" },
        { id: "t2", target: "a", workspace: "w3" },
      ],
    });
    expect(gwsOfBrowser(r.state, "t1")?.id).toBe("g1");
    expect(gwsOfBrowser(r.state, "t2")?.id).toBe("g2");
    expect(r.close).toStrictEqual([]);
  });

  it("元のターミナルのタブが（一覧が分かっているマシンに）無ければ閉じ、元のマシンの一覧がまだ分からなければ待つ", () => {
    const s = two();
    const r = reconcile(s, {
      lists: { a: list("w1", "w3"), b: list("w2") },
      browser: [
        { id: "gone", target: "a", workspace: "w9" },
        { id: "wait", target: "c", workspace: "w1" },
      ],
    });
    expect(r.close).toStrictEqual(["gone"]);
    expect(gwsOfBrowser(r.state, "wait")).toBeUndefined();
  });

  it("ブラウザのタブをまだ読んでいない（undefined）あいだは、記録のブラウザのタブを捨てず、足しもしない", () => {
    const s = addPage(two(), "g1", { kind: "browser", id: "t1" });
    const r = reconcile(s, { lists: { a: list("w1", "w3"), b: list("w2") } });
    expect(r.state).toBe(s);
    // 読み終えて、タブが無ければ外す
    const r2 = reconcile(s, {
      lists: { a: list("w1", "w3"), b: list("w2") },
      browser: [],
    });
    expect(gwsOfBrowser(r2.state, "t1")).toBeUndefined();
  });

  it("並びの記録（前の版）があれば、新しく作るワークスペースをその順に並べる。記録の無いものは一覧の順のまま後ろ", () => {
    const { state } = reconcile(EMPTY_GWS, {
      lists: { a: list("w1", "w2"), b: list("w3") },
      legacyOrder: [
        { target: "b", id: "w3" },
        { target: "a", id: "w2" },
      ],
    });
    expect(
      state.list.map((g) => (g.tabs[0] as { ws: string }).ws),
    ).toStrictEqual(["w3", "w2", "w1"]);
  });

  it("同じタブが 2 つのワークスペースにあれば、先のものだけ残す", () => {
    const s: GwsState = {
      list: [
        { id: "g1", name: "", num: 1, tabs: [term("a", "w1")] },
        {
          id: "g2",
          name: "",
          num: 2,
          tabs: [term("a", "w1"), term("a", "w2")],
        },
      ],
    };
    const { state } = reconcile(s, { lists: { a: list("w1", "w2") } });
    expect(state.list.map((g) => g.tabs.length)).toStrictEqual([1, 1]);
  });
});

describe("記録", () => {
  const mem = (init?: string): KeyValueStore & { v: string | null } => ({
    v: init ?? null,
    getItem() {
      return this.v;
    },
    setItem(_k, value) {
      this.v = value;
    },
  });

  it("書いたものを読める（名前・並び・中のタブ・最後のタブ）。無い・壊れているときは null", () => {
    let s = addPage(two(), "g1", { kind: "browser", id: "t1" });
    s = renameBrowser(rename(s, "g2", "調査"), "t1", "メモ");
    s = setActiveTerm(s, "b", "w2");
    const store = mem();
    saveGws(store, s);
    expect(loadGws(store)).toStrictEqual(s);
    expect(loadGws(mem())).toBeNull();
    expect(loadGws(mem("{"))).toBeNull();
    expect(loadGws(undefined)).toBeNull();
    expect(typeof GWS_KEY).toBe("string");
  });

  it("空のワークスペースも、名前・id・番号・並び順のまま読める（#307）。閉じたものは読んでも戻らない", () => {
    let s = rename(dropTab(two(), termKey("a", "w3")), "g2", "調査");
    s = moveBefore(s, "g2", "g1")!;
    const store = mem();
    saveGws(store, s);
    const loaded = loadGws(store)!;
    expect(loaded).toStrictEqual(s);
    expect(ids(loaded)).toStrictEqual(["g2", "g1"]);
    expect(loaded.list[0].tabs).toStrictEqual([]);
    saveGws(store, removeGws(loaded, "g2"));
    expect(ids(loadGws(store)!)).toStrictEqual(["g1"]);
  });

  it("前の版が書いた folded（タブの並びを畳む印）は読み捨てる（#283）", () => {
    const s = two();
    const store = mem();
    saveGws(store, s);
    const raw = JSON.parse(store.v!);
    raw.list[0].folded = true;
    const loaded = loadGws(mem(JSON.stringify(raw)));
    expect(loaded).toStrictEqual(s);
    expect("folded" in loaded!.list[0]).toBe(false);
  });

  it("保存できなくても例外にしない", () => {
    const bad: KeyValueStore = {
      getItem() {
        throw new Error("x");
      },
      setItem() {
        throw new Error("x");
      },
    };
    saveGws(bad, two());
    expect(loadGws(bad)).toBeNull();
  });

  it("形の違うもの・重なりは捨てる。ブラウザのタブだけのもの・タブが 1 つも無いもの（#307）は残す。番号が壊れていれば振り直す", () => {
    const s = parseGws({
      list: [
        { id: "g1", name: "a", num: 1, tabs: [term("a", "w1"), { kind: "x" }] },
        { id: "g1", name: "dup", num: 2, tabs: [term("a", "w2")] },
        {
          id: "g2",
          name: "",
          num: 1,
          tabs: [term("a", "w1"), term("a", "w3")],
        },
        { id: "g3", name: "", num: 3, tabs: [{ kind: "browser", id: "t" }] },
        { id: "g5", name: "", num: 6, tabs: [{ kind: "x" }] },
        {
          id: "g4",
          name: 5,
          num: "x",
          tabs: [term("c", "w4")],
          term: { target: "z", ws: "z" },
        },
        "x",
      ],
    });
    expect(ids(s)).toStrictEqual(["g1", "g2", "g3", "g5", "g4"]);
    expect(s.list[1].tabs.length).toStrictEqual(1); // w1 は g1 にある
    expect(s.list[3].tabs).toStrictEqual([]); // 形の違うタブだけを捨てて、空のワークスペースとして残る
    expect(s.list[3].num).toBe(6);
    expect(new Set(nums(s)).size).toBe(5);
    expect(s.list[4].name).toBe("");
    expect(s.list[4].term).toBeUndefined();
    expect(parseGws(null)).toStrictEqual(EMPTY_GWS);
    expect(parseGws({ list: 3 })).toStrictEqual(EMPTY_GWS);
  });
});

describe("reconcile の keep", () => {
  it("作ったばかりでまだ一覧に無いタブは、keep に入れておけば外さない", () => {
    const s = addWorkspace(two(), "a", "w9", "", "g3");
    const lists = { a: list("w1", "w3"), b: list("w2") };
    expect(reconcile(s, { lists }).state.list[2].tabs).toStrictEqual([]);
    const kept = reconcile(s, {
      lists,
      keep: new Set([termKey("a", "w9")]),
    });
    expect(kept.state).toBe(s);
  });
});

describe("nameErrorText", () => {
  it("付けられる名前なら undefined、付けられなければ理由の文", () => {
    expect(nameErrorText("調査")).toBeUndefined();
    expect(nameErrorText("a".repeat(101))).toBeTruthy();
    expect(nameErrorText("a\nb")).toBeTruthy();
    expect(nameErrorText("a".repeat(101))).not.toBe(nameErrorText("a\nb"));
  });
});

describe("ワークスペースの id の形と、kisui serve への知らせ（#502）", () => {
  it("newGwsId の id は id の形。ワークスペースの名前には使えない（タブの名前には使える）", () => {
    const id = newGwsId();
    expect(isGwsIdLike(id)).toBeTruthy();
    expect(
      !isGwsIdLike("ws1") &&
        !isGwsIdLike("g123") &&
        !isGwsIdLike("gABCDEFGHIJ"),
    ).toBeTruthy();
    expect(gwsNameErrorText(` ${id} `) ?? "").toMatch(new RegExp(id));
    expect(nameErrorText(id)).toBeUndefined();
    expect(gwsNameErrorText("review")).toBeUndefined();
    expect(gwsNameErrorText("")).toBeUndefined();
    expect(gwsNameErrorText("a".repeat(101))).toBeTruthy();
  });

  it("gwsByRef は、id の形の値を id として探し、無ければ名前で探す", () => {
    let s = addEmptyWorkspace(EMPTY_GWS, "dup", "gaaaaaaaaaa");
    s = addEmptyWorkspace(s, "dup", "gbbbbbbbbbb");
    expect(gwsByRef(s, "dup").map((g) => g.id)).toStrictEqual([
      "gaaaaaaaaaa",
      "gbbbbbbbbbb",
    ]);
    expect(gwsByRef(s, "gbbbbbbbbbb").map((g) => g.id)).toStrictEqual([
      "gbbbbbbbbbb",
    ]);
    expect(gwsByRef(s, "gcccccccccc")).toStrictEqual([]);
  });

  it("gwsTabsOf は、そのマシンのタブごとに、入っているワークスペースの id と画面に出す名前を返す", () => {
    let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
    s = addWorkspace(s, "b", "w1", "w1", "g2");
    s = addTerm(s, "g1", "a", "w2", "w2");
    s = rename(s, "g1", "review");
    expect(gwsTabsOf(s, "a", ["w2", "w1", "w9"])).toStrictEqual([
      { workspaceId: "w2", id: "g1", name: "review" },
      { workspaceId: "w1", id: "g1", name: "review" },
    ]);
    // 名前を付けていなければ番号の名前
    expect(gwsTabsOf(s, "b", ["w1"])).toStrictEqual([
      { workspaceId: "w1", id: "g2", name: "ws2" },
    ]);
  });
});

describe("moveTabTo（タブを別のワークスペースへ移す。#308）", () => {
  const keys = (s: GwsState, id: string) =>
    s.list.find((g) => g.id === id)!.tabs.map(refKey);
  /** g1 は a の w1・b の w2・ブラウザの t1、g2 は a の w3、g3 は空。 */
  function three(): GwsState {
    const s = addPage(two(), "g1", { kind: "browser", id: "t1" });
    return {
      list: [...s.list, { id: "g3", name: "", num: 3, tabs: [] }],
    };
  }

  it("ターミナルのタブを、別のワークスペースの一番後ろへ移す。タブそのもの（マシン・ワークスペース・名前）は変わらない", () => {
    const s = three();
    const ref = s.list[0].tabs[1];
    const z = moveTabTo(s, termKey("b", "w2"), "g2", null)!;
    expect(keys(z, "g1")).toStrictEqual([termKey("a", "w1"), browserKey("t1")]);
    expect(keys(z, "g2")).toStrictEqual([
      termKey("a", "w3"),
      termKey("b", "w2"),
    ]);
    expect(z.list[1].tabs[1]).toBe(ref);
    expect(gwsOfTab(z, termKey("b", "w2"))?.id).toBe("g2");
    // どのタブも、どこか 1 つのワークスペースにだけある
    const all = z.list.flatMap((g) => g.tabs.map(refKey));
    expect(new Set(all).size).toBe(all.length);
    expect(all.length).toBe(4);
  });

  it("ブラウザのタブを、落とした位置（before の前）に入れる。つけた名前も付いて行く", () => {
    const s = renameBrowser(three(), "t1", "docs");
    const z = moveTabTo(s, browserKey("t1"), "g2", termKey("a", "w3"))!;
    expect(keys(z, "g2")).toStrictEqual([browserKey("t1"), termKey("a", "w3")]);
    expect(z.list[1].tabs[0]).toStrictEqual({
      kind: "browser",
      id: "t1",
      name: "docs",
    });
    // before が移動先のタブでなければ、一番後ろ
    const y = moveTabTo(s, browserKey("t1"), "g2", termKey("a", "w1"))!;
    expect(keys(y, "g2")).toStrictEqual([termKey("a", "w3"), browserKey("t1")]);
  });

  it("空のワークスペースへ移せる。移動元の最後のタブを移しても、移動元は空のまま残る", () => {
    const s = three();
    const z = moveTabTo(s, termKey("a", "w3"), "g3", null)!;
    expect(ids(z)).toStrictEqual(["g1", "g2", "g3"]);
    expect(keys(z, "g2")).toStrictEqual([]);
    expect(keys(z, "g3")).toStrictEqual([termKey("a", "w3")]);
    expect(nums(z)).toStrictEqual([1, 2, 3]);
    // 移動元に、最後に使ったターミナルのタブの古い参照を残さない
    expect(z.list[1].term).toBeUndefined();
    expect(repTerm(z.list[2])).toStrictEqual(term("a", "w3"));
  });

  it("移動元が最後に使っていたターミナルのタブを移したら、隣のターミナルのタブを最後に使ったものにする。移動先のものは変えない", () => {
    const s = setActiveTerm(three(), "a", "w1");
    const z = moveTabTo(s, termKey("a", "w1"), "g2", null)!;
    expect(z.list[0].term).toStrictEqual({ target: "b", ws: "w2" });
    expect(z.list[1].term).toStrictEqual({ target: "a", ws: "w3" });
    // 使っていなかったタブを移しても、移動元の最後に使ったタブは変わらない
    const y = moveTabTo(s, termKey("b", "w2"), "g2", null)!;
    expect(y.list[0].term).toStrictEqual({ target: "a", ws: "w1" });
  });

  it("同じワークスペースへは、中での並べ替えになる", () => {
    const s = three();
    const z = moveTabTo(s, browserKey("t1"), "g1", termKey("a", "w1"))!;
    expect(keys(z, "g1")).toStrictEqual([
      browserKey("t1"),
      termKey("a", "w1"),
      termKey("b", "w2"),
    ]);
    expect(moveTabTo(s, browserKey("t1"), "g1", null)).toBeNull();
  });

  it("タブか移動先が無ければ null", () => {
    const s = three();
    expect(moveTabTo(s, termKey("a", "zz"), "g2", null)).toBeNull();
    expect(moveTabTo(s, termKey("a", "w1"), "nope", null)).toBeNull();
  });

  it("移した所属と並びは、記録に書いて読み直しても同じ", () => {
    const z = moveTabTo(three(), termKey("b", "w2"), "g3", null)!;
    expect(parseGws(JSON.parse(JSON.stringify(z)))).toStrictEqual(z);
  });

  it("移したあとの整理（reconcile）は、タブを元のワークスペースへ戻さない（ブラウザのタブの開いたところが移動元のターミナルのタブでも）", () => {
    const z = moveTabTo(three(), browserKey("t1"), "g2", null)!;
    const r = reconcile(z, {
      lists: { a: list("w1", "w3"), b: list("w2") },
      browser: [{ id: "t1", target: "a", workspace: "w1" }],
    });
    expect(r.state).toBe(z);
    expect(r.close).toStrictEqual([]);
  });
});

describe("タブを移したあとに、移動先が出すタブ（moveTabTo と shownPages.ts の moveIn）", () => {
  it("出していないブラウザのタブを、ブラウザのタブだけのワークスペースの先頭へ入れても、移動先が出すタブは替わらない", () => {
    // A = [ターミナルのタブ, b0]（ターミナルのタブを出している）、B = [b1]。出すタブは、どちらも覚えていない
    let s = addPage(addWorkspace(EMPTY_GWS, "a", "w1", "w1", "A"), "A", {
      kind: "browser",
      id: "b0",
    });
    s = addBrowserWorkspace(s, "b1", "B");
    const has = () => true;
    const before = shownPage(s.list[1], undefined, has)?.id;
    expect(before).toBe("b1");
    const z = moveTabTo(s, browserKey("b0"), "B", browserKey("b1"))!;
    const v = moveIn(
      {},
      {
        tab: "b0",
        from: "A",
        to: "B",
        show: false,
        destShown: before,
      },
    );
    expect(z.list[1].tabs.map(refKey)).toStrictEqual([
      browserKey("b0"),
      browserKey("b1"),
    ]);
    expect(shownPage(z.list[1], v.B, has)?.id).toBe("b1");
  });
});

describe("shownContent", () => {
  it("ブラウザのタブを出していればそれ、そうでなければ最後に使ったターミナルのタブ。タブが無ければ undefined", () => {
    const s = addPage(two(), "g1", { kind: "browser", id: "t1" });
    const has = () => true;
    expect(refKey(shownContent(s.list[0], "t1", has)!)).toBe(browserKey("t1"));
    expect(refKey(shownContent(s.list[0], undefined, has)!)).toBe(
      termKey("a", "w1"),
    );
    expect(
      shownContent({ id: "g", name: "", num: 9, tabs: [] }, undefined, has),
    ).toBeUndefined();
  });
});

describe("moveTabStep（t J / t K）", () => {
  const mk = (): GwsState => ({
    list: [
      {
        id: "g1",
        num: 1,
        name: "",
        tabs: [
          { kind: "term", target: "m", ws: "a", title: "" },
          { kind: "browser", id: "b1" },
          { kind: "term", target: "m", ws: "c", title: "" },
        ],
      } as never,
    ],
  });
  const keys = (s: GwsState) => s.list[0].tabs.map(refKey);
  it("1 つ下・上へ動かし、端では動かさない", () => {
    const s = mk();
    const [a, b, c] = keys(s);
    expect(keys(moveTabStep(s, "g1", a, "down")!)).toStrictEqual([b, a, c]);
    expect(keys(moveTabStep(s, "g1", b, "down")!)).toStrictEqual([a, c, b]);
    expect(keys(moveTabStep(s, "g1", c, "up")!)).toStrictEqual([a, c, b]);
    expect(moveTabStep(s, "g1", c, "down")).toBeNull();
    expect(moveTabStep(s, "g1", a, "up")).toBeNull();
    expect(moveTabStep(s, "g1", "nope", "up")).toBeNull();
  });
});

describe("t の操作が数えるタブ（visibleTabs・steppableTabs・moveTabStep の visible）", () => {
  const g = {
    id: "g1",
    num: 1,
    name: "",
    tabs: [
      { kind: "term", target: "m", ws: "a", title: "" },
      { kind: "browser", id: "gone" },
      { kind: "term", target: "off", ws: "b", title: "" },
      { kind: "browser", id: "b1" },
    ],
  } as unknown as Gws;
  const s: GwsState = { list: [g] };
  const has = (id: string) => id === "b1";
  it("消えたブラウザのタブは出ない。つながっていないマシンのタブは t j で飛ばす（今のタブなら残す）", () => {
    const v = visibleTabs(g, has);
    expect(v.map(refKey)).toStrictEqual([
      termKey("m", "a"),
      termKey("off", "b"),
      browserKey("b1"),
    ]);
    const up = (m: string) => m === "m";
    expect(steppableTabs(v, up, termKey("m", "a")).map(refKey)).toStrictEqual([
      termKey("m", "a"),
      browserKey("b1"),
    ]);
    expect(steppableTabs(v, up, termKey("off", "b")).map(refKey)).toStrictEqual(
      [termKey("m", "a"), termKey("off", "b"), browserKey("b1")],
    );
  });
  it("t J は、出ていないタブを飛び越えて、出ている隣と入れ替える", () => {
    const v = visibleTabs(g, has);
    const n = moveTabStep(s, "g1", termKey("m", "a"), "down", v)!;
    expect(n.list[0].tabs.map(refKey)).toStrictEqual([
      browserKey("gone"),
      termKey("off", "b"),
      termKey("m", "a"),
      browserKey("b1"),
    ]);
    const u = moveTabStep(s, "g1", browserKey("b1"), "up", v)!;
    expect(u.list[0].tabs.map(refKey)).toStrictEqual([
      termKey("m", "a"),
      browserKey("gone"),
      browserKey("b1"),
      termKey("off", "b"),
    ]);
    expect(moveTabStep(s, "g1", browserKey("b1"), "down", v)).toBeNull();
  });
});

describe("browserOriginOf（足すブラウザのタブの開いたところ）", () => {
  it("ターミナルのタブがあれば、最後に使ったそのタブ", () => {
    const s = setActiveTerm(two(), "b", "w2");
    expect(browserOriginOf(s.list[0], [], "local")).toStrictEqual({
      target: "b",
      ws: "w2",
    });
  });

  it("ターミナルのタブが無ければ、中のブラウザのタブのマシンか fallback と、空のワークスペース。ほかのワークスペースのタブは元にしない（#307）", () => {
    const empty = dropTab(two(), termKey("a", "w3")).list[1];
    const tabs = [{ id: "other", target: "far" }];
    expect(browserOriginOf(empty, tabs, "local")).toStrictEqual({
      target: "local",
      ws: "",
    });
    const only = addBrowserWorkspace(EMPTY_GWS, "t1", "g9").list[0];
    expect(
      browserOriginOf(only, [...tabs, { id: "t1", target: "dev" }], "local"),
    ).toStrictEqual({ target: "dev", ws: "" });
  });
});

describe("hiddenGws（行に出ないワークスペース）", () => {
  it("内蔵ブラウザを使わないとき、ターミナルのタブが無く、ブラウザのタブの記録を持つものだけ", () => {
    // ターミナルのタブ 1 つとブラウザのタブの記録を持つワークスペースの、最後のターミナルのタブを閉じた
    const s = dropTab(
      addPage(two(), "g2", { kind: "browser", id: "t1" }),
      termKey("a", "w3"),
    );
    const g2 = s.list[1];
    expect(hiddenGws(g2, false)).toBe(true);
    expect(hiddenGws(g2, true)).toBe(false);
    // ターミナルのタブがあれば出る。空のワークスペースは出る
    expect(
      hiddenGws(
        addPage(two(), "g2", { kind: "browser", id: "t1" }).list[1],
        false,
      ),
    ).toBe(false);
    expect(hiddenGws(dropTab(two(), termKey("a", "w3")).list[1], false)).toBe(
      false,
    );
  });
});

describe("addEmptyWorkspace（Workspace switcher の n。#330）", () => {
  it("タブの無いワークスペースを、並びの一番下に足す", () => {
    let s = addWorkspace(EMPTY_GWS, "local", "w1", "", "g1");
    s = addEmptyWorkspace(s, "", "g2");
    expect(
      s.list.map((g) => [g.id, g.name, g.num, g.tabs.length]),
    ).toStrictEqual([
      ["g1", "", 1, 1],
      ["g2", "", 2, 0],
    ]);
    expect(displayName(s.list[1])).toBe("ws2");
  });
  it("名前を付けて作れる（前後の空白は除く）。空きの一番小さい番号になる", () => {
    let s = addEmptyWorkspace(EMPTY_GWS, "  docs ", "g1");
    s = addEmptyWorkspace(s, "", "g2");
    s = removeGws(s, "g1");
    s = addEmptyWorkspace(s, "", "g3");
    expect(s.list[0].num).toBe(2);
    expect(s.list[1].num).toBe(1);
    expect(displayName(addEmptyWorkspace(EMPTY_GWS, "  docs ").list[0])).toBe(
      "docs",
    );
  });
});

describe("DB のタブ（#347）", () => {
  const db = (id: string, target = "a", connection = "prod") =>
    ({ kind: "db", id, target, connection }) as const;
  const none = () => false;
  /** g1 に a の w1 と DB のタブ db1、g2 に DB のタブ db2 だけ。 */
  function withDb(): GwsState {
    let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
    s = addEmptyWorkspace(s, "", "g2");
    s = addPage(s, "g1", db("db1"));
    return addPage(s, "g2", db("db2", "b", "dev"));
  }

  it("id は db で始まり、ブラウザのタブの id（t で始まる）と重ならない", () => {
    expect(newDbTabId(() => 0.5)).toMatch(/^db[0-9a-z]{12}$/);
    expect(dbKey("x")).not.toBe(browserKey("x"));
  });

  it("足す・外す。同じ id は 2 度足さない。外しても、ワークスペースは空のまま残る", () => {
    let s = withDb();
    expect(gwsOfDb(s, "db1")?.id).toBe("g1");
    expect(addPage(s, "g2", db("db1"))).toBe(s);
    expect(dbTabsOf(s).map((r) => r.id)).toStrictEqual(["db1", "db2"]);
    s = dropTab(s, dbKey("db2"));
    expect(gwsOfDb(s, "db2")).toBeUndefined();
    expect(ids(s)).toStrictEqual(["g1", "g2"]);
    expect(s.list[1].tabs.length).toBe(0);
  });

  it("記録に書いて読み直すと、マシン・接続・名前・並びが戻る。形の違うものは捨てる", () => {
    const s = renamePage(withDb(), dbKey("db1"), " main ");
    const back = parseGws(JSON.parse(JSON.stringify(s)));
    expect(back.list[0].tabs[1]).toStrictEqual({
      kind: "db",
      id: "db1",
      target: "a",
      connection: "prod",
      name: "main",
    });
    expect(
      parseGws({
        list: [
          {
            id: "g",
            num: 1,
            tabs: [
              { kind: "db", id: "x", target: "a" },
              { kind: "db", id: "y", connection: "c" },
            ],
          },
        ],
      }).list[0].tabs,
    ).toStrictEqual([]);
  });

  it("環境の変種は、記録に書いて読み直すと戻る。変種の無い接続には付かない", () => {
    let s = addEmptyWorkspace(EMPTY_GWS, "", "g1");
    s = addPage(s, "g1", { ...db("db1", "a", "shop"), variant: "prod" });
    s = addPage(s, "g1", db("db2", "a", "shop"));
    const back = parseGws({
      ...JSON.parse(JSON.stringify(s)),
    });
    expect(back.list[0].tabs).toStrictEqual([
      {
        kind: "db",
        id: "db1",
        target: "a",
        connection: "shop",
        variant: "prod",
      },
      { kind: "db", id: "db2", target: "a", connection: "shop" },
    ]);
    // 文字でない・空の variant は、変種が無いものとして読む
    const odd = JSON.parse(JSON.stringify(s));
    odd.list[0].tabs[0].variant = 1;
    odd.list[0].tabs[1].variant = "";
    expect(parseGws(odd).list[0].tabs.map((r) => "variant" in r)).toStrictEqual(
      [false, false],
    );
  });

  it("出す名前は、変種があれば「接続 (変種)」。要求の引数は、変種があるときだけ variant を持つ", () => {
    expect(dbLabel("shop", "prod")).toBe("shop (prod)");
    expect(dbLabel("shop")).toBe("shop");
    expect(dbLabel("shop", "")).toBe("shop");
    expect(dbRefLabel({ connection: "shop", variant: "prod" })).toBe(
      "shop (prod)",
    );
    expect(dbRefParams({ connection: "shop", variant: "prod" })).toStrictEqual({
      connection: "shop",
      variant: "prod",
    });
    expect(dbRefParams({ connection: "shop" })).toStrictEqual({
      connection: "shop",
    });
  });

  it("名前を空にすると、接続の名前に戻る（名前を外す）", () => {
    let s = renamePage(withDb(), dbKey("db1"), "main");
    s = renamePage(s, dbKey("db1"), "  ");
    expect("name" in s.list[0].tabs[1]).toBe(false);
  });

  it("出しているタブ：views に DB のタブがあればそれ。ターミナルのタブが無ければ、並びで最初のページのタブ", () => {
    const s = withDb();
    const [g1, g2] = s.list;
    expect(shownPage(g1, "db1", none)).toStrictEqual(db("db1"));
    expect(shownPage(g1, undefined, none)).toBeUndefined();
    expect(shownPage(g2, undefined, none)).toStrictEqual(db("db2", "b", "dev"));
    expect(shownContent(g1, "db1", none)).toStrictEqual(db("db1"));
    expect(refKey(shownContent(g1, undefined, none)!)).toBe(termKey("a", "w1"));
  });

  it("ブラウザのタブより前にある DB のタブは、ターミナルのタブが無いワークスペースで先に出る", () => {
    let s = addEmptyWorkspace(EMPTY_GWS, "", "g");
    s = addPage(s, "g", db("d"));
    s = addPage(s, "g", { kind: "browser", id: "t1" });
    expect(shownPage(s.list[0], undefined, () => true)?.id).toBe("d");
    expect(shownPage(s.list[0], "t1", () => true)?.id).toBe("t1");
  });

  it("サイドバーに出て、t j / t k で移れる（マシンにつながっていなくても、入力欄は見られる）", () => {
    const g = withDb().list[0];
    expect(visibleTabs(g, none).map(refKey)).toStrictEqual([
      termKey("a", "w1"),
      dbKey("db1"),
    ]);
    expect(
      steppableTabs(visibleTabs(g, none), none, termKey("a", "w1")).map(refKey),
    ).toStrictEqual([termKey("a", "w1"), dbKey("db1")]);
  });

  it("DB のタブがあるワークスペースは、内蔵ブラウザを使わなくても行に出る", () => {
    let s = addEmptyWorkspace(EMPTY_GWS, "", "g");
    s = addPage(s, "g", { kind: "browser", id: "t1" });
    expect(hiddenGws(s.list[0], false)).toBe(true);
    s = addPage(s, "g", db("d"));
    expect(hiddenGws(s.list[0], false)).toBe(false);
  });

  it("reconcile は DB のタブを外さない（ブラウザのタブの一覧に無くても）", () => {
    const s = withDb();
    const r = reconcile(s, { lists: { a: list("w1") }, browser: [] });
    expect(dbTabsOf(r.state).map((x) => x.id)).toStrictEqual(["db1", "db2"]);
    expect(r.close).toStrictEqual([]);
  });

  it("別のワークスペースへ移せる。移す先で出すと、views は DB のタブの id になる", () => {
    const s = withDb();
    const next = moveTabTo(s, dbKey("db1"), "g2", null)!;
    expect(gwsOfDb(next, "db1")?.id).toBe("g2");
    expect(
      moveIn({ g1: "db1" }, { tab: "db1", from: "g1", to: "g2", show: true }),
    ).toStrictEqual({ g2: "db1" });
  });
});
