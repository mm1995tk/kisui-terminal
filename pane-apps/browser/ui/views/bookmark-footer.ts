// ブックマークの一覧（bookmark_dialog.tsx）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいるブックマーク」の行に、消す（Ctrl+D）だけ。選んでいる行がブックマークのときだけ出す（フォルダや、行が無いときは見出しだけ）。
// ↓ ↑・Ctrl+J / Ctrl+K・Enter・`?`・Esc は、どの Dialog でも同じキーなので出さない。
// キーは `?` の一覧の表（place_keys.ts の bookmarks）から引く（placeItem）。このファイルのテストが、出す操作を bookmarkKey が受けることを確かめる。
import {
  placeItem,
  type FooterRow,
} from "#desktop/features/commands/place_keys.ts";
import type { BookmarkRow } from "../features/bookmark_tree.ts";
import { T } from "../i18n/index.ts";

/** 選んでいる行を消せるか。消せるのは kisui-terminal 自身のブックマークだけ（Firefox のブックマーク・フォルダ・行が無いときは消せない） */
export function canDeleteRow(row: BookmarkRow | undefined): boolean {
  return row?.kind === "bookmark" && row.bookmark.source !== "firefox";
}

/** Dialog の Key footer。deletable は、選んでいる行を消せるか（canDeleteRow）。消せなければ見出しだけ */
export function bookmarkDialogFooter(deletable: boolean): FooterRow[] {
  return [
    {
      title: T("bookmarks.foot.selected"),
      items: deletable
        ? [placeItem("bookmarks", "Ctrl+D", T("bookmarks.keys.delete"))]
        : [],
    },
  ];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { bookmarkKey } = await import("../features/bookmarks.ts");
  const { keyEvent } = await import("../tests/support/key_event.ts");

  describe("bookmarkDialogFooter（ブックマークの一覧の Key footer の今効く操作。#489）", () => {
    it("消せる行なら Ctrl+D を出し、判定も受ける。消せない行なら見出しだけ", () => {
      const shown = (deletable: boolean) =>
        bookmarkDialogFooter(deletable).map((r) => [
          r.title,
          r.items.flatMap((i) => i.keys),
        ]);
      expect(shown(true)).toStrictEqual([["Selected bookmark", ["Ctrl+D"]]]);
      expect(shown(false)).toStrictEqual([["Selected bookmark", []]]);
      expect(bookmarkKey(keyEvent("Ctrl+d"), false)).toStrictEqual({
        kind: "delete",
      });
    });
  });

  describe("canDeleteRow", () => {
    const own = { url: "https://a.example/", title: "A" };
    it.each<[string, BookmarkRow | undefined, boolean]>([
      [
        "kisui-terminal 自身のブックマーク",
        { kind: "bookmark", bookmark: own, depth: 0 },
        true,
      ],
      [
        "Firefox のブックマーク",
        {
          kind: "bookmark",
          bookmark: { ...own, source: "firefox" },
          depth: 0,
        },
        false,
      ],
      [
        "フォルダ",
        { kind: "folder", key: "0", name: "f", depth: 0, open: true },
        false,
      ],
      ["行が無い", undefined, false],
    ])("%s", (_, row, want) => {
      expect(canDeleteRow(row)).toBe(want);
    });
  });
}
