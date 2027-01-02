import { describe, expect, it } from "vitest";

import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "#desktop/features/commands/placeKeys.ts";
import {
  dbWindowFooter,
  dbWindowKey,
  type DbWindowState,
} from "./dbWindowKey.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

describe("DB のタブの Dialog のキー", () => {
  it("g G・Home End で、端の行を選ぶ", () => {
    for (const k of ["g", "Home"])
      expect(dbWindowKey(key(k))).toStrictEqual({ kind: "edge", to: "first" });
    for (const k of ["G", "End"])
      expect(dbWindowKey(key(k))).toStrictEqual({ kind: "edge", to: "last" });
  });

  it("j k と矢印で、選ぶ結果のタブを動かす", () => {
    for (const k of ["j", "ArrowDown"])
      expect(dbWindowKey(key(k))).toStrictEqual({ kind: "select", step: 1 });
    for (const k of ["k", "ArrowUp"])
      expect(dbWindowKey(key(k))).toStrictEqual({ kind: "select", step: -1 });
    expect(dbWindowKey(key("ArrowDown", { shiftKey: true }))).toBeNull();
  });

  it("選んだ結果のタブへの操作：Enter 出す・x 閉じる・s 切り替え・f b ページ・e 書き出す", () => {
    expect(dbWindowKey(key("Enter"))).toStrictEqual({ kind: "show" });
    expect(dbWindowKey(key("x"))).toStrictEqual({ kind: "close" });
    expect(dbWindowKey(key("s"))).toStrictEqual({ kind: "view" });
    expect(dbWindowKey(key("f"))).toStrictEqual({ kind: "page", step: "next" });
    expect(dbWindowKey(key("b"))).toStrictEqual({ kind: "page", step: "prev" });
    expect(dbWindowKey(key("e"))).toStrictEqual({ kind: "export" });
  });

  it("タブ全体への操作：c 取り消す・t 木・r 読み直す・h 履歴・p 強める・P 戻す・? 一覧", () => {
    expect(dbWindowKey(key("c"))).toStrictEqual({ kind: "cancel" });
    expect(dbWindowKey(key("t"))).toStrictEqual({ kind: "tree" });
    expect(dbWindowKey(key("r"))).toStrictEqual({ kind: "refresh" });
    expect(dbWindowKey(key("h"))).toStrictEqual({ kind: "history" });
    expect(dbWindowKey(key("p"))).toStrictEqual({ kind: "elevate" });
    expect(dbWindowKey(key("P", { shiftKey: true }))).toStrictEqual({
      kind: "elevateEnd",
    });
    expect(dbWindowKey(key("?", { shiftKey: true }))).toStrictEqual({
      kind: "help",
    });
  });

  it("タブを作る・閉じる・名前を変える・移すキーは持たない（Workspace switcher がする）", () => {
    for (const k of ["n", "N", "R", "m", "Tab", "1", "]", "["])
      expect(dbWindowKey(key(k)), k).toBeNull();
    expect(dbWindowKey(key("Enter", { shiftKey: true }))).toBeNull();
  });

  it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
    for (const k of ["j", "x", "Enter", "P", "c"]) {
      expect(dbWindowKey(key(k, { ctrlKey: true }))).toBeNull();
      expect(dbWindowKey(key(k, { altKey: true }))).toBeNull();
      expect(dbWindowKey(key(k, { metaKey: true }))).toBeNull();
      expect(dbWindowKey(key(k, { isComposing: true }))).toBeNull();
    }
    // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
    expect(dbWindowKey(key("Enter", { keyCode: 229 }))).toBeNull();
  });

  it("`?` の一覧の表（placeKeys.ts の dbWindow）のキーを、判定が受ける", () => {
    for (const r of placeKeys().dbWindow.rows)
      for (const p of r.probes)
        expect(
          dbWindowKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
          `${r.keys}: ${p}`,
        ).not.toBeNull();
  });
});

describe("dbWindowFooter（Dialog の Key footer の今効く操作。#487）", () => {
  const all: DbWindowState = {
    selected: true,
    table: true,
    done: true,
    exportable: true,
    running: true,
    elevated: true,
  };
  const none: DbWindowState = {
    selected: false,
    table: false,
    done: false,
    exportable: false,
    running: false,
    elevated: false,
  };
  const shown = (rows: FooterRow[]) =>
    rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

  it("全部効くときは、選んでいるタブの行と、この DB のタブの行に、全部の操作を出す", () => {
    expect(shown(dbWindowFooter(all))).toStrictEqual([
      ["Selected", ["x", "s", "f b", "e"]],
      ["This DB tab", ["c", "t", "r", "h", "p", "P"]],
    ]);
  });

  it("結果のタブが無く、何も実行しておらず、権限も強めていなければ、選んでいるタブの行は出さず、効く操作だけを出す（#526）", () => {
    expect(shown(dbWindowFooter(none))).toStrictEqual([
      ["This DB tab", ["t", "r", "h", "p"]],
    ]);
  });

  it("選んでいる結果のタブの状態に合わせて変わる（テーブルでなければ s、終わっていなければ f b、行が無ければ e を出さない）", () => {
    expect(
      shown(dbWindowFooter({ ...none, selected: true, done: true }))[0],
    ).toStrictEqual(["Selected", ["x", "f b"]]);
    // 選んでいなければ、ほかの印があっても、行ごと出さない
    expect(
      shown(dbWindowFooter({ ...all, selected: false })).map(([t]) => t),
    ).toStrictEqual(["This DB tab"]);
  });

  it("Key footer に出す操作は、どれも判定が受ける（案内と受けるキーがずれない）", () => {
    for (const r of dbWindowFooter(all))
      for (const i of r.items)
        for (const p of i.probes)
          expect(
            dbWindowKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
            `${i.keys}: ${p}`,
          ).not.toBeNull();
  });

  it("`?` の一覧の表の操作は、どこでも同じキー（j k・Enter・Esc・`?`）を除き、どれも Key footer に出る。Key footer には、どこでも同じキーを出さない", () => {
    const probes = dbWindowFooter(all).flatMap((r) =>
      r.items.flatMap((i) => i.probes),
    );
    for (const r of placeKeys().dbWindow.rows)
      for (const p of r.probes)
        if (!COMMON_KEYS.has(p) || p === "h")
          expect(probes.includes(p), `${r.keys}: ${p}`).toBeTruthy();
    // h は、この Dialog では履歴（列を移るのではない）なので出す。ほかのどこでも同じキーは出さない
    for (const p of probes)
      expect(!COMMON_KEYS.has(p) || p === "h", p).toBeTruthy();
  });
});
