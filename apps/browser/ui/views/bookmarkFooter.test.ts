import { describe, expect, it } from "vitest";

import {
  COMMON_KEYS,
  placeKeys,
} from "#desktop/features/commands/placeKeys.ts";
import { bookmarkKey } from "../features/bookmarks.ts";
import { bookmarkDialogFooter, canDeleteRow } from "./bookmarkFooter.ts";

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
    expect(bookmarkKey(ev("d", true), false)).toStrictEqual({ kind: "delete" });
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
