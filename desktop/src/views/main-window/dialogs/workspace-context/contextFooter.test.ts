import { describe, expect, it } from "vitest";

import type { KeyLike } from "../../../../features/commands/guiKeys.ts";
import { confirmKey } from "#ui-kit/components/confirm/confirmKey.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "../../../../features/commands/placeKeys.ts";
import {
  cannotDo,
  contextKey,
  type ContextItem,
  type ContextMachine,
} from "../../../../features/workspace-context/items.ts";
import { contextDialogFooter } from "./contextFooter.ts";

const key = (k: string): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
});

const up: ContextMachine = {
  label: "dev",
  connected: true,
  canOpenDir: true,
  canOpenPane: true,
};
const machines: Record<string, ContextMachine> = {
  dev: up,
  other: { ...up, label: "other" },
  old: { ...up, label: "old", canOpenDir: false, canOpenPane: false },
  // フォルダを決めたタブは作れるが、フォルダを決めたペインは足せない kisui serve（#607 と #610 の間の版）
  noPane: { ...up, label: "noPane", canOpenPane: false },
};
type Action = Parameters<typeof cannotDo>[1];
/** 今出している Terminal tab が、マシン dev のもの。 */
const can = (item: ContextItem, action: Action) =>
  cannotDo(item, action, (t) => machines[t], "dev");

const url: ContextItem = { kind: "url", url: "https://a.example/", title: "" };
const dir = (machine: string): ContextItem => ({
  kind: "path",
  machine,
  path: "~/work",
  title: "",
});

const memo: ContextItem = {
  kind: "memo",
  id: "m0123456789abcdef",
  title: "",
};

const shown = (rows: FooterRow[]) =>
  rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);
const footer = (
  selected: ContextItem | undefined,
  cannot: (item: ContextItem, action: Action) => string | null = can,
) => contextDialogFooter({ mode: "list", selected, cannotDo: cannot });

describe("contextDialogFooter（Workspace context の一覧の Key footer の今効く操作。#607）", () => {
  it("URL には Enter o w e y d を、このワークスペースの行に a m を出す。Global context の行を選んでいれば、足す先は Global context", () => {
    expect(shown(footer(url))).toStrictEqual([
      ["Selected item", ["Enter", "o", "w", "e", "y", "d"]],
      ["This workspace", ["a", "m"]],
    ]);
    expect(
      shown(
        contextDialogFooter({
          mode: "list",
          selected: url,
          scope: "global",
          cannotDo: can,
        }),
      )[1],
    ).toStrictEqual(["Global context", ["a", "m"]]);
  });

  it("パスには o（OS のブラウザで開く）を出さない。今出している Terminal tab と同じマシンのパスには p（ペインで開く）を出す", () => {
    expect(shown(footer(dir("dev")))[0]).toStrictEqual([
      "Selected item",
      ["Enter", "p", "e", "y", "d"],
    ]);
  });

  it("違うマシンのパスには、p（ペインで開く）を出さない（#610）。Enter（新しいタブ）は出す", () => {
    expect(shown(footer(dir("other")))[0]).toStrictEqual([
      "Selected item",
      ["Enter", "e", "y", "d"],
    ]);
  });

  it("Terminal tab を出していない間・ペインを足せない古い kisui serve のマシンのパスには、p を出さない", () => {
    const noTab = (item: ContextItem, action: Action) =>
      cannotDo(item, action, (t) => machines[t], undefined);
    expect(shown(footer(dir("dev"), noTab))[0]).toStrictEqual([
      "Selected item",
      ["Enter", "e", "y", "d"],
    ]);
    const onNoPane = (item: ContextItem, action: Action) =>
      cannotDo(item, action, (t) => machines[t], "noPane");
    expect(shown(footer(dir("noPane"), onNoPane))[0]).toStrictEqual([
      "Selected item",
      ["Enter", "e", "y", "d"],
    ]);
  });

  it("古い kisui serve のマシン・一覧に無いマシンのパスには、開く操作（Enter）を出さない。直す（e）は出す", () => {
    for (const m of ["old", "gone"])
      expect(shown(footer(dir(m)))[0]).toStrictEqual([
        "Selected item",
        ["e", "y", "d"],
      ]);
  });

  it("項目が無ければ、選んでいる項目の行は見出しだけ。a と m は出す", () => {
    expect(shown(footer(undefined))).toStrictEqual([
      ["Selected item", []],
      ["This workspace", ["a", "m"]],
    ]);
  });

  it("メモには Enter（プレビュー）e（書く）d を出す（#612）", () => {
    expect(shown(footer(memo))[0]).toStrictEqual([
      "Selected item",
      ["Enter", "e", "d"],
    ]);
  });

  it("メモの中身を出している間は e だけ（#612）", () => {
    expect(
      shown(
        contextDialogFooter({ mode: "viewing", selected: memo, cannotDo: can }),
      ),
    ).toStrictEqual([["Text of the memo", ["e"]]]);
  });

  it("消すかを聞いている間は y と n だけで、どちらも問いの判定（confirmKey）が受ける", () => {
    const rows = contextDialogFooter({
      mode: "confirming",
      selected: memo,
      cannotDo: can,
    });
    expect(shown(rows)).toStrictEqual([["Asking", ["y", "n"]]]);
    for (const i of rows[0]!.items)
      for (const p of i.probes)
        expect(confirmKey(key(p)), `${i.label}: ${p}`).not.toBeNull();
  });

  it("足す・直す入力欄に打っている間は、見出しだけ", () => {
    for (const mode of [
      "adding",
      "editing",
      "editingMemo",
      "addingMemo",
    ] as const) {
      const rows = contextDialogFooter({ mode, selected: url, cannotDo: can });
      expect(rows.length).toBe(1);
      expect(rows[0]!.items).toStrictEqual([]);
    }
    // Global context に足すときは、見出しで分かる
    for (const mode of ["adding", "addingMemo"] as const)
      expect(
        contextDialogFooter({
          mode,
          selected: url,
          scope: "global",
          cannotDo: can,
        })[0]!.title,
      ).toMatch(/Global context/);
  });

  it("出す操作は、どれも一覧の判定（contextKey）が受ける", () => {
    for (const r of [...footer(url), ...footer(dir("dev")), ...footer(memo)])
      for (const i of r.items)
        for (const p of i.probes)
          expect(contextKey(key(p)), `${i.label}: ${p}`).not.toBeNull();
  });

  it("`?` の一覧の表の操作は、どの Dialog でも同じキーを除き、どれも Key footer に出る", () => {
    // URL に効く操作と、パスに効く操作と、メモに効く操作を合わせたもの（o・w は URL だけ、p はパスだけ）
    const rows = [...footer(url), ...footer(dir("dev")), ...footer(memo)];
    const out = new Set(rows.flatMap((r) => r.items.map((i) => i.label)));
    const inFooter = new Set(
      rows.flatMap((r) => r.items.flatMap((i) => i.probes)),
    );
    for (const r of placeKeys().workspaceContext.rows)
      for (const p of r.probes)
        if (!COMMON_KEYS.has(p))
          expect(inFooter.has(p), `${r.keys}: ${p}`).toBeTruthy();
    expect(out.size).toBe(9);
  });
});
