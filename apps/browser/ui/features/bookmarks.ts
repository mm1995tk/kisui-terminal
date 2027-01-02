// 内蔵ブラウザのブックマーク（#205）。すべてのワークスペースで共有し、native 側がデータのフォルダの `browser-bookmarks.json` に覚える
// （apps/browser/native/src/bookmarks.rs。形は Bookmark と同じ）。並びは新しく足したものが先。同じ URL は 1 つだけ持つ。
// ブラウザのタブの Dialog（リーダーの `a`）の `b` で今のページを足し、`B` で一覧のダイアログ（BookmarkDialog.tsx）を開く。
// DOM も Tauri も使わない。

import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import { listStep } from "#desktop/features/commands/placeKeys.ts";

/** ブックマーク 1 つ。 */
export interface Bookmark {
  url: string;
  /** ページの題（分からなければ空） */
  title: string;
  /** Firefox から読んだものなら "firefox"（#543。kisui-terminal 自身のものは付けない。覚えるファイルには入らない） */
  source?: "firefox";
}

/** 覚えるブックマークの数の上限（bookmarks.rs の MAX_BOOKMARKS と同じ）。 */
export const MAX_BOOKMARKS = 5000;
/** 題の長さの上限（bookmarks.rs と同じ。バイトではなく字で数え、短めに切る）。 */
const MAX_TITLE = 300;

/**
 * ブックマークを足す。同じ URL があれば、それを除いてから先頭に足す（題は新しいものにする）。
 * 上限を超えたら、古いもの（後ろ）から捨てる。
 */
export function addBookmark(
  list: readonly Bookmark[],
  b: Bookmark,
): Bookmark[] {
  const title = b.title.trim().slice(0, MAX_TITLE);
  return [{ url: b.url, title }, ...list.filter((x) => x.url !== b.url)].slice(
    0,
    MAX_BOOKMARKS,
  );
}

/** URL の同じブックマークを消す。 */
export function removeBookmark(
  list: readonly Bookmark[],
  url: string,
): Bookmark[] {
  return list.filter((x) => x.url !== url);
}

/** 絞り込む。空白で区切った語がすべて、題か URL に（大文字小文字を問わず）含まれるもの。並びは変えない。 */
export function filterBookmarks(
  list: readonly Bookmark[],
  query: string,
): Bookmark[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [...list];
  return list.filter((b) => {
    const t = `${b.title}\n${b.url}`.toLowerCase();
    return words.every((w) => t.includes(w));
  });
}

/** native 側が読んだもの。形の違うもの・同じ URL の 2 つ目は捨てる。 */
export function fromLoaded(v: unknown): Bookmark[] {
  if (!Array.isArray(v)) return [];
  const out: Bookmark[] = [];
  for (const b of v as unknown[]) {
    if (typeof b !== "object" || b === null) continue;
    const { url, title } = b as Partial<Bookmark>;
    if (typeof url !== "string" || out.some((x) => x.url === url)) continue;
    out.push({ url, title: typeof title === "string" ? title : "" });
  }
  return out.slice(0, MAX_BOOKMARKS);
}

/** ブックマークの一覧のダイアログで押したキーの動き。 */
export type BookmarkKey =
  | { kind: "step"; step: 1 | -1 }
  | { kind: "open" }
  | { kind: "delete" }
  | { kind: "help" };

/**
 * ダイアログ（絞り込みの入力欄にキーがある）のキー。当たらなければ null（入力欄に字を打つ）。
 * ↓ ↑・Ctrl+J / Ctrl+K で選ぶ行を動かし、Enter で開き、Ctrl+D で消す。`?` は、絞り込みが空のときだけキーの一覧を出す
 * （打っている途中の `?` は、URL の `?` を探す字として入力欄に入れる）。Esc は ModalCard が受ける。
 */
export function bookmarkKey(
  e: KeyLike,
  queryEmpty: boolean,
): BookmarkKey | null {
  if (isComposingKey(e)) return null;
  const plain = !e.ctrlKey && !e.metaKey && !e.altKey;
  if (plain && !e.shiftKey && e.key === "ArrowDown")
    return { kind: "step", step: 1 };
  if (plain && !e.shiftKey && e.key === "ArrowUp")
    return { kind: "step", step: -1 };
  const step = listStep(e);
  if (step !== 0) return { kind: "step", step };
  if (plain && !e.shiftKey && e.key === "Enter") return { kind: "open" };
  if (
    e.ctrlKey &&
    !e.metaKey &&
    !e.altKey &&
    !e.shiftKey &&
    e.key.toLowerCase() === "d"
  )
    return { kind: "delete" };
  if (plain && e.key === "?" && queryEmpty) return { kind: "help" };
  return null;
}

/** Firefox のブックマークを読めなかった理由（#265）。native 側の `FirefoxProblem`。 */
export type FirefoxProblem = {
  path: string;
  reason: string;
  needsPermission: boolean;
};

/** native 側が返した Firefox のブックマークの読み込みから、読めなかった理由を取り出す。無い・形が違うときは undefined。 */
export function firefoxProblemFromLoaded(
  v: unknown,
): FirefoxProblem | undefined {
  if (typeof v !== "object" || v === null || !("problem" in v)) return;
  const p = (v as { problem: unknown }).problem;
  if (typeof p !== "object" || p === null) return;
  const { path, reason, needsPermission } = p as Record<string, unknown>;
  if (typeof path !== "string" || typeof reason !== "string") return;
  return { path, reason, needsPermission: needsPermission === true };
}

/** 同じ理由を何度も知らせないための印（読もうとしたファイルと理由が同じなら同じ）。 */
export function firefoxProblemKey(p: FirefoxProblem): string {
  return `${p.path}\n${p.reason}\n${p.needsPermission}`;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { placeKeys } = await import("#desktop/features/commands/placeKeys.ts");
  const { firefoxTreeFromLoaded } = await import("./bookmarkTree.ts");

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
      expect(removeBookmark([A, B], "https://c.example/")).toStrictEqual([
        A,
        B,
      ]);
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
      expect(bookmarkKey(ev("d", "c"), false)).toStrictEqual({
        kind: "delete",
      });
      expect(bookmarkKey(ev("D", "c"), false)).toStrictEqual({
        kind: "delete",
      });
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
    expect(firefoxProblemKey(p!)).toBe(
      firefoxProblemKey({ ...denied.problem }),
    );
    expect(firefoxProblemKey(p!)).not.toBe(
      firefoxProblemKey({ ...denied.problem, reason: "invalid JSON" }),
    );
    expect(firefoxProblemFromLoaded({ problem: { path: 1 } })).toBeUndefined();
  });
}
