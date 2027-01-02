import { describe, expect, it } from "vitest";

import { placeKeys } from "#desktop/features/commands/placeKeys.ts";
import { firefoxTreeFromLoaded } from "./bookmarkTree.ts";
import {
  addBookmark,
  bookmarkKey,
  firefoxProblemFromLoaded,
  firefoxProblemKey,
  filterBookmarks,
  fromLoaded,
  MAX_BOOKMARKS,
  removeBookmark,
  type Bookmark,
} from "./bookmarks.ts";

const ev = (key: string, mods = "", isComposing = false) => ({
  key,
  ctrlKey: mods.includes("c"),
  shiftKey: mods.includes("s"),
  altKey: mods.includes("a"),
  metaKey: mods.includes("m"),
  isComposing,
});

const A: Bookmark = { url: "https://a.example/", title: "Alpha" };
const B: Bookmark = { url: "https://b.example/docs", title: "Beta docs" };

describe("ブックマーク（#205）", () => {
  it("足したものは先頭に入る。同じ URL は 1 つにし、題を新しくして先頭へ", () => {
    let l = addBookmark([], A);
    l = addBookmark(l, B);
    expect(l.map((b) => b.url)).toStrictEqual([B.url, A.url]);
    l = addBookmark(l, { url: A.url, title: "  Alpha 2 " });
    expect(l).toStrictEqual([{ url: A.url, title: "Alpha 2" }, B]);
  });

  it("上限を超えたら古いものから捨てる", () => {
    const many = Array.from({ length: MAX_BOOKMARKS }, (_, i) => ({
      url: `https://e.example/${i}`,
      title: "",
    }));
    const l = addBookmark(many, A);
    expect(l.length).toBe(MAX_BOOKMARKS);
    expect(l[0].url).toBe(A.url);
    expect(
      !l.some((b) => b.url === `https://e.example/${MAX_BOOKMARKS - 1}`),
    ).toBeTruthy();
  });

  it("消すのは URL の同じもの", () => {
    expect(removeBookmark([A, B], A.url)).toStrictEqual([B]);
    expect(removeBookmark([A, B], "https://c.example/")).toStrictEqual([A, B]);
  });

  it("絞り込みは、空白で区切った語がすべて題か URL に含まれるもの（大文字小文字を問わない）", () => {
    expect(filterBookmarks([A, B], "")).toStrictEqual([A, B]);
    expect(filterBookmarks([A, B], "beta")).toStrictEqual([B]);
    expect(filterBookmarks([A, B], "B.EXAMPLE docs")).toStrictEqual([B]);
    expect(filterBookmarks([A, B], "alpha docs")).toStrictEqual([]);
  });

  it("native 側が読んだものは、形の違うもの・同じ URL の 2 つ目を捨てる", () => {
    expect(fromLoaded(null)).toStrictEqual([]);
    expect(
      fromLoaded([
        A,
        { url: 1 },
        "x",
        { url: A.url, title: "dup" },
        { url: B.url },
      ]),
    ).toStrictEqual([A, { url: B.url, title: "" }]);
  });
});

describe("ブックマークの一覧のキー（bookmarkKey）", () => {
  it("↓ ↑ と Ctrl+J / Ctrl+K で選ぶ行を動かす", () => {
    expect(bookmarkKey(ev("ArrowDown"), true)).toStrictEqual({
      kind: "step",
      step: 1,
    });
    expect(bookmarkKey(ev("ArrowUp"), true)).toStrictEqual({
      kind: "step",
      step: -1,
    });
    expect(bookmarkKey(ev("j", "c"), false)).toStrictEqual({
      kind: "step",
      step: 1,
    });
    expect(bookmarkKey(ev("k", "c"), false)).toStrictEqual({
      kind: "step",
      step: -1,
    });
  });

  it("Enter で開き、Ctrl+D で消す", () => {
    expect(bookmarkKey(ev("Enter"), false)).toStrictEqual({ kind: "open" });
    expect(bookmarkKey(ev("d", "c"), false)).toStrictEqual({ kind: "delete" });
    expect(bookmarkKey(ev("D", "c"), false)).toStrictEqual({ kind: "delete" });
    // 修飾キーの違うものは受けない（Ctrl+Shift+D は右に分ける Shortcut）
    expect(bookmarkKey(ev("D", "cs"), false)).toBeNull();
    expect(bookmarkKey(ev("d", "m"), false)).toBeNull();
    expect(bookmarkKey(ev("Enter", "m"), false)).toBeNull();
  });

  it("? は絞り込みが空のときだけキーの一覧。打っている途中の ? は入力欄の字", () => {
    expect(bookmarkKey(ev("?", "s"), true)).toStrictEqual({ kind: "help" });
    expect(bookmarkKey(ev("?", "s"), false)).toBeNull();
  });

  it("字と、変換中のキーは入力欄に渡す", () => {
    for (const k of ["a", "j", "d", "/"])
      expect(bookmarkKey(ev(k), true), k).toBeNull();
    expect(bookmarkKey(ev("Enter", "", true), false)).toBeNull();
  });

  it("`?` の一覧の表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().bookmarks.rows)
      for (const p of r.probes)
        expect(
          bookmarkKey(ev(p, p === "?" ? "s" : ""), true),
          `${r.keys}: ${p}`,
        ).not.toBeNull();
  });
});

it("Firefox のブックマークの読み込みから、ブックマークと読めなかった理由を取り出す（#265）", () => {
  const ok = {
    roots: [
      {
        type: "folder",
        name: "Bookmarks bar",
        children: [{ type: "url", url: "https://a.example/", title: "A" }],
      },
    ],
    problem: null,
  };
  expect(firefoxTreeFromLoaded(ok).length).toBe(1);
  expect(firefoxProblemFromLoaded(ok)).toBeUndefined();
  expect(firefoxProblemFromLoaded([])).toBeUndefined();
  const denied = {
    roots: [],
    problem: {
      path: "/h/Bookmarks",
      reason: "Operation not permitted (os error 1)",
      needsPermission: true,
    },
  };
  expect(firefoxTreeFromLoaded(denied).length).toBe(0);
  const p = firefoxProblemFromLoaded(denied);
  expect(p).toStrictEqual(denied.problem);
  expect(firefoxProblemKey(p!)).toBe(firefoxProblemKey({ ...denied.problem }));
  expect(firefoxProblemKey(p!)).not.toBe(
    firefoxProblemKey({ ...denied.problem, reason: "invalid JSON" }),
  );
  expect(firefoxProblemFromLoaded({ problem: { path: 1 } })).toBeUndefined();
});
