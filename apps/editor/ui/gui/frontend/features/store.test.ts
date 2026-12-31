import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { activePane, activeText, EditorStore, focusedText } from "./store.ts";
import type { Edit, View } from "../../schema/wire.ts";

const edit: Edit = {
  row: 0,
  no: 0,
  lit: true,
  focused: true,
  numbers: 9,
  color: "mode.normal",
  cursors: [{ row: 0, col: 0, w: 1 }],
};
const text = (key: string, e?: Edit): View => ({
  kind: "text",
  key,
  id: key,
  edit: e,
});
const hello = { t: "hello", v: 1 };
const lines = (id: string, parts: unknown[], from = 0) => ({
  t: "lines",
  key: "k",
  id,
  total: 9,
  wide: 3,
  from,
  parts,
});
const row = (no: number) => ({ no, w: 1, t: [{ s: "x" }] });

describe("EditorStore", () => {
  it("形は、変わったものだけを知らせる。空の slice は空の並びにする", () => {
    const s = new EditorStore();
    const ch = s.apply([
      hello,
      { t: "head", bars: null },
      { t: "main", view: text("k") },
      { t: "popups", popups: null },
      { t: "いつか足す種類" },
    ]);
    assert.deepEqual(ch.shapes, { head: [], main: text("k"), popups: [] });
    assert.equal(ch.fresh, true);
  });

  it("違う版の shj のメッセージは当てない", () => {
    const s = new EditorStore();
    const ch = s.apply([
      { t: "hello", v: 2 },
      { t: "head", bars: null },
    ]);
    assert.equal(s.ready, false);
    assert.deepEqual(ch.shapes, {});
  });

  it("使い回した行は、番号がずれても中身は同じもの。別の文章に替わったら知らせる", () => {
    const s = new EditorStore();
    s.apply([hello, lines("a", [{ lines: [row(0), row(-1), row(1)] }])]);
    const was = s.text("k")!.rows;
    const ch = s.apply([
      lines("a", [{ lines: [row(0)] }, { row: 0, n: 3, shift: 1 }]),
    ]);
    const now = s.text("k")!.rows;
    assert.deepEqual(
      now.map((r) => r.no),
      [0, 1, -1, 2],
    );
    assert.equal(now[1]!.line, was[0]!.line);
    assert.equal(now[2], was[1]);
    assert.deepEqual([...ch.texts], [["k", false]]);
    assert.deepEqual(
      [...s.apply([lines("b", [{ lines: [row(0)] }])]).texts],
      [["k", true]],
    );
  });

  it("持っていない行を使い回すと言われたら、lost。もう一度始まったら、前の行は捨てる", () => {
    const s = new EditorStore();
    s.apply([hello, lines("a", [{ lines: [row(0)] }])]);
    assert.equal(s.apply([lines("a", [{ row: 5, n: 1 }])]).lost, true);
    s.apply([hello]);
    assert.equal(s.text("k"), undefined);
  });

  it("外への頼みは、届いた順に渡す", () => {
    const s = new EditorStore();
    const { outside, scrolls, images } = s.apply([
      hello,
      { t: "copy", text: "a" },
      { t: "terminal", do: "toggle", env: ["SOCKET=/a=b"] },
      { t: "title", path: "x.go", dirty: true, folder: "work" },
      { t: "title", path: "", dirty: false },
      { t: "scroll", key: "k", top: 3, left: 0, n: 7 },
      { t: "readClipboard", n: 2 },
      { t: "copied" },
      { t: "borders", borders: { side: 0.3, tree: 0 } },
      { t: "image", blob: "b", data: "AA" },
    ]);
    assert.deepEqual(outside, [
      { do: "copy", text: "a" },
      {
        do: "terminal",
        act: "toggle",
        text: "",
        env: { SOCKET: "/a=b" },
      },
      { do: "title", path: "x.go", dirty: true, folder: "work" },
      { do: "title", path: "", dirty: false, folder: "" },
      { do: "readClipboard", n: 2 },
      { do: "copied" },
      { do: "borders", shares: { side: 0.3, tree: 0 } },
    ]);
    assert.deepEqual([...scrolls], [["k", { top: 3, left: 0, n: 7 }]]);
    assert.deepEqual([...images], ["b"]);
    assert.equal(s.image("b"), "data:image/png;base64,AA");
  });

  it("画面から消えた文章は忘れる。残った文章は、持ったまま", () => {
    const s = new EditorStore();
    const main = (view: View) => ({ t: "main", view });
    s.apply([
      hello,
      main(text("k")),
      lines("a", [{ lines: [row(0), row(1)] }]),
    ]);
    s.apply([
      main({
        kind: "split",
        border: "panes",
        first: text("k"),
        second: text("n"),
        active: 0,
      } as View),
    ]);
    assert.equal(s.text("k")?.rows.length, 2);
    s.apply([main(text("n"))]);
    assert.equal(s.text("k"), undefined);
    // 忘れた行を使い回す頼みは当てられないので、もう一度もらう
    assert.equal(s.apply([lines("a", [{ row: 0, n: 2 }])]).lost, true);
  });

  it("木の項目も、使い回す", () => {
    const s = new EditorStore();
    const node = (n: string) => ({ depth: 0, label: { s: n } });
    s.apply([
      hello,
      { t: "nodes", key: "files", parts: [{ nodes: [node("a"), node("b")] }] },
      {
        t: "nodes",
        key: "files",
        parts: [{ row: 1, n: 1 }, { nodes: [node("c")] }],
      },
    ]);
    assert.deepEqual(
      s.nodes("files").map((n) => n.label.s),
      ["b", "c"],
    );
  });
});

it("今いる区画と、カーソルのある文章を引く", () => {
  const diff: View = {
    kind: "split",
    border: "diff",
    first: text("old", { ...edit, focused: false }),
    second: text("new", edit),
    active: 1,
  };
  const main: View = {
    kind: "split",
    border: "panes",
    first: text("a", { ...edit, focused: false }),
    second: diff,
    active: 1,
  };
  assert.equal(activePane(main), diff);
  assert.equal(activePane(diff), diff);
  assert.equal(focusedText(main)?.key, "new");
  assert.equal(focusedText(text("p")), undefined);
});

it("今いる文章を引く。差分では、カーソルのある側", () => {
  const text = (key: string): View => ({ kind: "text", key, id: key });
  const split = (border: "diff" | "panes", active: number, ...v: View[]) =>
    ({ kind: "split", border, first: v[0]!, second: v[1]!, active }) as View;
  const diff = (active: number) =>
    split("diff", active, text("0.base"), text("0.text"));
  assert.equal(activeText(diff(0))?.key, "0.base");
  assert.equal(activeText(diff(1))?.key, "0.text");
  assert.equal(
    activeText(split("panes", 1, diff(0), text("1.text")))?.key,
    "1.text",
  );
  assert.equal(
    activeText(split("panes", 0, diff(0), text("1.text")))?.key,
    "0.base",
  );
  assert.equal(activeText(text("k"))?.key, "k");
  assert.equal(activeText(null), undefined);
});
