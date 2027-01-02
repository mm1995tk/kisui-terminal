import { describe, expect, it } from "vitest";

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
    expect(cells.map((c) => [c.id, c.kind])).toStrictEqual([
      ["t1", "terminal"],
      ["t2", "terminal"],
      ["x1", "video"],
    ]);
    expect(cells[0]!.rect).toStrictEqual({ x: 0, y: 0, w: 0.5, h: 1 });
    expect(cells[2]!.rect).toStrictEqual({ x: 0.5, y: 0.5, w: 0.5, h: 0.5 });
  });

  it("名前（kisui pane title）と、ターミナルでないペインのファイルの名前を持つ", () => {
    const cells = paneCells(source(), false);
    expect(cells[0]!.title).toBeUndefined();
    expect(cells[1]!.title).toBe("logs");
    expect(cells[2]!.file).toBe("a.mp4");
    expect(cells[0]!.file).toBeUndefined();
  });

  it("キーを向けているペインに active が付く", () => {
    expect(paneCells(source(), false).map((c) => c.active)).toStrictEqual([
      false,
      true,
      false,
    ]);
  });

  it("フォーカスしているペインだけを出している間も全部出し、隠れているペインに hidden を付ける", () => {
    expect(paneCells(source(), true).map((c) => c.hidden)).toStrictEqual([
      true,
      false,
      true,
    ]);
    // ターミナルでないペインにキーを向けていれば、そのペインだけが出ている
    expect(
      paneCells(source({ activeId: "x1" }), true).map((c) => c.hidden),
    ).toStrictEqual([true, true, false]);
    expect(paneCells(source(), false).map((c) => c.hidden)).toStrictEqual([
      false,
      false,
      false,
    ]);
  });

  it("ペインを出せない（つながっていない）ときは空", () => {
    expect(paneCells(undefined, false)).toStrictEqual([]);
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
    expect([cell?.kind, cell?.file]).toStrictEqual(["app", "project"]);
  });
});

describe("selectedPane（Dialog で選んでいるペイン）", () => {
  const cells = paneCells(source(), false);

  it("選んでいたペインがあれば、そのまま", () => {
    expect(selectedPane(cells, "x1")).toBe("x1");
  });

  it("選んでいない・選んでいたペインが無くなったら、キーを向けているペイン", () => {
    expect(selectedPane(cells, undefined)).toBe("t2");
    expect(selectedPane(cells, "gone")).toBe("t2");
  });

  it("キーを向けているペインも無ければ最初のペイン、ペインが無ければ undefined", () => {
    expect(
      selectedPane(paneCells(source({ activeId: undefined }), false), "gone"),
    ).toBe("t1");
    expect(selectedPane([], "t1")).toBeUndefined();
  });
});
