// 内蔵ブラウザのブックマーク（#205）。すべてのワークスペースで共有し、native 側がデータのフォルダの `browser-bookmarks.json` に覚える
// （pane-apps/browser/native/src/bookmarks.rs。形は Bookmark と同じ）。並びは新しく足したものが先。同じ URL は 1 つだけ持つ。
// ブラウザのタブの Dialog（リーダーの `a`）の `b` で今のページを足し、`B` で一覧のダイアログ（bookmark_dialog.tsx）を開く。
// DOM も Tauri も使わない。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import { listStep } from "#desktop/features/commands/place_keys.ts";

/** ブックマーク 1 つ。 */
export interface Bookmark {
  url: string;
  /** ページの題（分からなければ空） */
  title: string;
  /** Firefox から読んだものなら "firefox"（#543。kisui-terminal 自身のものは付けない。覚えるファイルには入らない） */
  source?: "firefox";
}

/** 覚えるブックマークの数の上限（bookmarks.rs の MAX_BOOKMARKS と同じ）。 */
const MAX_BOOKMARKS = 5000;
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { placeKeys } =
    await import("#desktop/features/commands/place_keys.ts");
  const { keyEvent } = await import("../tests/support/key_event.ts");

  const A: Bookmark = { url: "https://a.example/", title: "Alpha" };
  const B: Bookmark = { url: "https://b.example/docs", title: "Beta docs" };

  describe("ブックマーク（#205）", () => {
    it("足したものは先頭に入る。同じ URL は 1 つにし、題を新しくして先頭へ", () => {
      const l = addBookmark([A], B);
      expect(l).toStrictEqual([B, A]);
      expect(addBookmark(l, { url: A.url, title: "  Alpha 2 " })).toStrictEqual(
        [{ url: A.url, title: "Alpha 2" }, B],
      );
    });

    it("上限を超えたら古いものから捨てる", () => {
      const many = Array.from({ length: MAX_BOOKMARKS }, (_, i) => ({
        url: `https://e.example/${i}`,
        title: "",
      }));
      expect(addBookmark(many, A)).toStrictEqual([A, ...many.slice(0, -1)]);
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
          { ...A, title: "dup" },
          { url: B.url },
        ]),
      ).toStrictEqual([A, { url: B.url, title: "" }]);
    });
  });

  describe("bookmarkKey（ブックマークの一覧のキー）", () => {
    it.each<[string, BookmarkKey | null]>([
      ["ArrowDown", { kind: "step", step: 1 }],
      ["ArrowUp", { kind: "step", step: -1 }],
      ["Ctrl+j", { kind: "step", step: 1 }],
      ["Ctrl+k", { kind: "step", step: -1 }],
      ["Enter", { kind: "open" }],
      ["Ctrl+d", { kind: "delete" }],
      ["Ctrl+D", { kind: "delete" }], // CapsLock
      // 修飾キーの違うものは受けない（Ctrl+Shift+D は右に分ける Shortcut）
      ["Ctrl+Shift+D", null],
      ["Cmd+d", null],
      ["Cmd+Enter", null],
      // 字は入力欄に渡す
      ...["a", "j", "d", "/"].map((k): [string, null] => [k, null]),
    ])("%s は %j", (keys, want) => {
      expect(bookmarkKey(keyEvent(keys), true)).toStrictEqual(want);
      expect(bookmarkKey(keyEvent(keys), false)).toStrictEqual(want);
    });

    it("? は絞り込みが空のときだけキーの一覧。打っている途中の ? は入力欄の字", () => {
      expect(bookmarkKey(keyEvent("Shift+?"), true)).toStrictEqual({
        kind: "help",
      });
      expect(bookmarkKey(keyEvent("Shift+?"), false)).toBeNull();
    });

    it("変換中のキーは入力欄に渡す", () => {
      expect(
        bookmarkKey(keyEvent("Enter", { isComposing: true }), false),
      ).toBeNull();
    });

    it("`?` の一覧の表のキーは、どれも判定が受ける", () => {
      for (const r of placeKeys().bookmarks.rows)
        for (const p of r.probes)
          expect(
            bookmarkKey(keyEvent(p), true),
            `${r.keys}: ${p}`,
          ).not.toBeNull();
    });
  });
}
