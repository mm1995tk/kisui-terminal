import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { paneCells, selectedPane, type PaneSource } from "./paneMap.ts";

const video = {
  id: "x1",
  kind: "video" as const,
  path: "/home/u/clips/a.mp4",
  mime: "video/mp4",
  size: 1,
};

/** t1 | (t2 の下に x1) と並ぶターミナルのタブ。 */
const source = (over: Partial<PaneSource> = {}): PaneSource => ({
  coverOf: () => undefined,
  list: [{ id: "t1" }, { id: "t2" }],
  extras: [video],
  layout: {
    dir: "right",
    ratio: 0.5,
    a: { pane: "t1" },
    b: { dir: "down", ratio: 0.5, a: { pane: "t2" }, b: { pane: "x1" } },
  },
  titles: { t2: "logs" },
  activeId: "t2",
  ...over,
});

describe("paneCells（ターミナルのタブの Dialog に出すペインの地図）", () => {
  it("ターミナル、ターミナルでないペインの順に、画面と同じ位置で並べる", () => {
    const cells = paneCells(source(), false);
    assert.deepEqual(
      cells.map((c) => [c.id, c.kind]),
      [
        ["t1", "terminal"],
        ["t2", "terminal"],
        ["x1", "video"],
      ],
    );
    assert.deepEqual(cells[0]!.rect, { x: 0, y: 0, w: 0.5, h: 1 });
    assert.deepEqual(cells[2]!.rect, { x: 0.5, y: 0.5, w: 0.5, h: 0.5 });
  });

  it("名前（kisui pane title）と、ターミナルでないペインのファイルの名前を持つ", () => {
    const cells = paneCells(source(), false);
    assert.equal(cells[0]!.title, undefined);
    assert.equal(cells[1]!.title, "logs");
    assert.equal(cells[2]!.file, "a.mp4");
    assert.equal(cells[0]!.file, undefined);
  });

  it("キーを向けているペインに active が付く", () => {
    assert.deepEqual(
      paneCells(source(), false).map((c) => c.active),
      [false, true, false],
    );
  });

  it("フォーカスしているペインだけを出している間も全部出し、隠れているペインに hidden を付ける", () => {
    assert.deepEqual(
      paneCells(source(), true).map((c) => c.hidden),
      [true, false, true],
    );
    // ターミナルでないペインにキーを向けていれば、そのペインだけが出ている
    assert.deepEqual(
      paneCells(source({ activeId: "x1" }), true).map((c) => c.hidden),
      [true, true, false],
    );
    assert.deepEqual(
      paneCells(source(), false).map((c) => c.hidden),
      [false, false, false],
    );
  });

  it("ペインを出せない（つながっていない）ときは空", () => {
    assert.deepEqual(paneCells(undefined, false), []);
    const over = source({
      coverOf: (id) =>
        id === "t1"
          ? {
              id: "x9",
              kind: "app",
              app: "editor",
              over: "t1",
              path: "/w/project",
              mime: "",
              size: 0,
            }
          : undefined,
    });
    const cell = paneCells(over, false).find((c) => c.id === "t1");
    assert.deepEqual([cell?.kind, cell?.file], ["app", "project"]);
  });
});

describe("selectedPane（Dialog で選んでいるペイン）", () => {
  const cells = paneCells(source(), false);

  it("選んでいたペインがあれば、そのまま", () => {
    assert.equal(selectedPane(cells, "x1"), "x1");
  });

  it("選んでいない・選んでいたペインが無くなったら、キーを向けているペイン", () => {
    assert.equal(selectedPane(cells, undefined), "t2");
    assert.equal(selectedPane(cells, "gone"), "t2");
  });

  it("キーを向けているペインも無ければ最初のペイン、ペインが無ければ undefined", () => {
    assert.equal(
      selectedPane(paneCells(source({ activeId: undefined }), false), "gone"),
      "t1",
    );
    assert.equal(selectedPane([], "t1"), undefined);
  });
});
