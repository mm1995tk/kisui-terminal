// ブックマークの一覧（BookmarkDialog.tsx）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいるブックマーク」の行に、消す（Ctrl+D）だけ。選んでいる行がブックマークのときだけ出す（フォルダや、行が無いときは見出しだけ）。
// ↓ ↑・Ctrl+J / Ctrl+K・Enter・`?`・Esc は、どの Dialog でも同じキーなので出さない。
// キーは `?` の一覧の表（placeKeys.ts の bookmarks）から引く（placeItem）。このファイルのテストが、出す操作を bookmarkKey が受けることを確かめる。
import {
  placeItem,
  type FooterRow,
} from "#desktop/features/commands/placeKeys.ts";
import type { BookmarkRow } from "../features/bookmarkTree.ts";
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
  const { COMMON_KEYS, placeKeys } =
    await import("#desktop/features/commands/placeKeys.ts");
  const { bookmarkKey } = await import("../features/bookmarks.ts");

  const ev = (key: string, ctrlKey = false) => ({
    key,
    ctrlKey,
    shiftKey: false,
    altKey: false,
    metaKey: false,
  });

  describe("bookmarkDialogFooter（ブックマークの一覧の Key footer の今効く操作。#489）", () => {
    it("選んでいる行がブックマークなら、消す（Ctrl+D）を出す", () => {
      const rows = bookmarkDialogFooter(true);
      expect(
        rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]),
      ).toStrictEqual([["Selected bookmark", ["Ctrl+D"]]]);
      expect(bookmarkKey(ev("d", true), false)).toStrictEqual({
        kind: "delete",
      });
    });

    it("消せるのは kisui-terminal 自身のブックマークだけ（Firefox のブックマーク・フォルダ・行なしは見出しだけ）", () => {
      const own = { url: "https://a.example/", title: "A" };
      const firefox = { ...own, source: "firefox" as const };
      expect(canDeleteRow({ kind: "bookmark", bookmark: own, depth: 0 })).toBe(
        true,
      );
      expect(
        canDeleteRow({ kind: "bookmark", bookmark: firefox, depth: 0 }),
      ).toBe(false);
      expect(
        canDeleteRow({
          kind: "folder",
          key: "0",
          name: "f",
          depth: 0,
          open: true,
        }),
      ).toBe(false);
      expect(canDeleteRow(undefined)).toBe(false);
    });

    it("フォルダや、行が無いときは、効く操作が無いので見出しだけ", () => {
      expect(
        bookmarkDialogFooter(false).map((r) => [r.title, r.items.length]),
      ).toStrictEqual([["Selected bookmark", 0]]);
    });

    it("`?` の一覧の表の操作は、どこでも同じキー（↓ ↑・Enter・Esc・`?`）を除き、Key footer に出る。どこでも同じキーは出さない", () => {
      const keys = bookmarkDialogFooter(true).flatMap((r) =>
        r.items.flatMap((i) => i.keys),
      );
      const common = ["↓", "↑", "Enter", "Esc", "?", "Ctrl+J", "Ctrl+K"];
      for (const k of keys) expect(!common.includes(k), k).toBeTruthy();
      const rest = placeKeys().bookmarks.rows.filter(
        (r) =>
          !r.probes.every((p) => COMMON_KEYS.has(p)) || r.probes.length === 0,
      );
      for (const r of rest)
        if (!/Ctrl\+J|^Esc$/.test(r.keys))
          expect(keys.includes(r.keys), r.keys).toBeTruthy();
    });
  });
}
