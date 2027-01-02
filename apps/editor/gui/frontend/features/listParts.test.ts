import { expect, it } from "vitest";

import {
  byFile,
  kindMark,
  pathParts,
  splitAt,
  splitAtCol,
  textOf,
  toggleParts,
  trimEnd,
  typeWords,
} from "./listParts.ts";
import type { ListItem } from "../../schema/wire.ts";

it("並びを、色を残したまま、文字の数で 2 つに分ける", () => {
  const spans = [{ s: "日本/", fg: "a" }, { s: "a.go" }];
  expect(splitAt(spans, 3)).toStrictEqual([
    [{ s: "日本/", fg: "a" }],
    [{ s: "a.go" }],
  ]);
  expect(splitAt(spans, 1)).toStrictEqual([
    [{ s: "日", fg: "a" }],
    [{ s: "本/", fg: "a" }, { s: "a.go" }],
  ]);
  expect(splitAt(spans, 0)).toStrictEqual([[], spans]);
  // 2 つの符号で 1 文字の字も、1 文字に数える
  expect(splitAt([{ s: "𠮷野/x" }], 3)).toStrictEqual([
    [{ s: "𠮷野/" }],
    [{ s: "x" }],
  ]);
});

it("桁から後ろを、全角の字を割らずに出す", () => {
  const spans = [{ s: "日本 a" }, { s: "b", bg: "match" }];
  expect(textOf(splitAtCol(spans, 5))).toBe("ab");
  expect(textOf(splitAtCol(spans, 3))).toBe("本 ab");
  expect(textOf(splitAtCol(spans, 0))).toBe("日本 ab");
});

it("終わりの区切りの字だけを除く", () => {
  expect(textOf(trimEnd([{ s: "a/" }, { s: "b/ " }]))).toBe("a/b");
  expect(trimEnd([])).toStrictEqual([]);
});

it("パスを、フォルダとファイル名に分ける", () => {
  expect(pathParts("a/b/c.go")).toStrictEqual({ dir: "a/b", name: "c.go" });
  expect(pathParts("c.go")).toStrictEqual({ dir: "", name: "c.go" });
});

it("種類の印と、型の文", () => {
  expect(kindMark("method")).toStrictEqual({ sign: "ƒ", tone: "func" });
  expect(kindMark("keyword")).toStrictEqual({ sign: "k", tone: "other" });
  const item = (kind: string, s: string): ListItem => ({
    label: [],
    detail: [{ s }],
    kind,
  });
  expect(typeWords(item("func", "func(a int) error"))).toBe("(a int) error");
  expect(typeWords(item("var", "error"))).toBe("error");
});

it("検索に合った行を、続いている同じファイルごとにまとめる", () => {
  const hit = (path: string, line: number): ListItem => ({
    label: [{ s: `${path}:${line}` }],
    about: { path, line },
  });
  const old: ListItem = { label: [{ s: "z.go:3" }] };
  expect(
    byFile([hit("a.go", 1), hit("a.go", 4), hit("b.go", 2), old]).map((g) => [
      g.file,
      ...g.hits.map((h) => [h.at, h.line]),
    ]),
  ).toStrictEqual([
    ["a.go", [0, 1], [1, 4]],
    ["b.go", [2, 2]],
    ["z.go:3", [3, 0]],
  ]);
});

it("切り替えの項目を、印と名前に分ける", () => {
  expect(toggleParts("[Aa] Match case")).toStrictEqual({
    sign: "Aa",
    name: "Match case",
  });
  expect(toggleParts("[.*]")).toStrictEqual({ sign: ".*", name: "" });
  expect(toggleParts("Aa")).toStrictEqual({ sign: "Aa", name: "" });
});
