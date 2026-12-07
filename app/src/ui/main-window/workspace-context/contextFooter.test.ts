import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "../../../features/commands/placeKeys.ts";
import {
  cannotDo,
  contextKey,
  type ContextItem,
  type ContextMachine,
} from "../../../features/workspace-context/items.ts";
import { contextDialogFooter } from "./contextFooter.ts";

const key = (k: string): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
});

const up: ContextMachine = { label: "dev", connected: true, canOpenDir: true };
const machines: Record<string, ContextMachine> = {
  dev: up,
  old: { ...up, label: "old", canOpenDir: false },
};
const can = (item: ContextItem, action: Parameters<typeof cannotDo>[1]) =>
  cannotDo(item, action, (t) => machines[t]);

const url: ContextItem = { kind: "url", url: "https://a.example/", title: "" };
const dir = (machine: string): ContextItem => ({
  kind: "path",
  machine,
  path: "~/work",
  title: "",
});

const shown = (rows: FooterRow[]) =>
  rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);
const footer = (selected: ContextItem | undefined) =>
  contextDialogFooter({ mode: "list", selected, cannotDo: can });

describe("contextDialogFooter（Workspace context の一覧の Key footer の今効く操作。#607）", () => {
  it("URL には Enter o y d を、一覧の行に a を出す", () => {
    assert.deepEqual(shown(footer(url)), [
      ["Selected item", ["Enter", "o", "y", "d"]],
      ["List", ["a"]],
    ]);
  });

  it("パスには o（OS のブラウザで開く）を出さない", () => {
    assert.deepEqual(shown(footer(dir("dev")))[0], [
      "Selected item",
      ["Enter", "y", "d"],
    ]);
  });

  it("古い kisui serve のマシン・一覧に無いマシンのパスには、開く操作（Enter）を出さない", () => {
    for (const m of ["old", "gone"])
      assert.deepEqual(shown(footer(dir(m)))[0], ["Selected item", ["y", "d"]]);
  });

  it("項目が無ければ、選んでいる項目の行は見出しだけ。a は出す", () => {
    assert.deepEqual(shown(footer(undefined)), [
      ["Selected item", []],
      ["List", ["a"]],
    ]);
  });

  it("足す入力欄に打っている間・消すかを聞いている間は、見出しだけ", () => {
    for (const mode of ["adding", "confirming"] as const) {
      const rows = contextDialogFooter({ mode, selected: url, cannotDo: can });
      assert.equal(rows.length, 1);
      assert.deepEqual(rows[0]!.items, []);
    }
  });

  it("出す操作は、どれも一覧の判定（contextKey）が受ける", () => {
    for (const r of footer(url))
      for (const i of r.items)
        for (const p of i.probes)
          assert.notEqual(contextKey(key(p)), null, `${i.label}: ${p}`);
  });

  it("`?` の一覧の表の操作は、どの Dialog でも同じキーを除き、どれも Key footer に出る", () => {
    const out = new Set(
      footer(url).flatMap((r) => r.items.map((i) => i.label)),
    );
    const inFooter = new Set(
      footer(url).flatMap((r) => r.items.flatMap((i) => i.probes)),
    );
    for (const r of placeKeys().workspaceContext.rows)
      for (const p of r.probes)
        if (!COMMON_KEYS.has(p) && !["g", "G", "Home", "End"].includes(p))
          assert.ok(inFooter.has(p), `${r.keys}: ${p}`);
    assert.equal(out.size, 5);
  });
});
