import { describe, expect, it } from "vitest";

import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import { placeKeys } from "../../../features/commands/placeKeys.ts";
import type { NewPaneKind } from "../../../features/workspaces/emptyTabs.ts";
import { emptyTabKey, machineListKey } from "./emptyTabKey.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});
const ALL: NewPaneKind[] = ["terminal", "browser", "incognito", "db"];

describe("空のタブの画面のキー", () => {
  it("種類の字で、その種類の Pane を作る。無い種類の字は受けない", () => {
    expect(emptyTabKey(key("t"), ALL)).toStrictEqual({
      kind: "make",
      what: "terminal",
    });
    expect(emptyTabKey(key("b"), ALL)).toStrictEqual({
      kind: "make",
      what: "browser",
    });
    expect(emptyTabKey(key("B", { shiftKey: true }), ALL)).toStrictEqual({
      kind: "make",
      what: "incognito",
    });
    expect(emptyTabKey(key("d"), ALL)).toStrictEqual({
      kind: "make",
      what: "db",
    });
    for (const k of ["b", "B"])
      expect(emptyTabKey(key(k), ["terminal", "db"]), k).toBeNull();
  });

  it("j k g G と矢印で選び、Enter で決める。空のタブを作った Enter を押したままでも、決めない", () => {
    expect(emptyTabKey(key("j"), ALL)).toStrictEqual({
      kind: "move",
      to: "next",
    });
    expect(emptyTabKey(key("ArrowUp"), ALL)).toStrictEqual({
      kind: "move",
      to: "prev",
    });
    expect(emptyTabKey(key("G"), ALL)).toStrictEqual({
      kind: "move",
      to: "last",
    });
    expect(emptyTabKey(key("Enter"), ALL)).toStrictEqual({ kind: "choose" });
    expect(emptyTabKey(key("Enter", { repeat: true }), ALL)).toBeNull();
  });

  it("Tab・Shift+Tab でマシンを替え、x で閉じ、? で一覧を出す", () => {
    expect(emptyTabKey(key("Tab"), ALL)).toStrictEqual({
      kind: "machine",
      to: "next",
    });
    expect(emptyTabKey(key("Tab", { shiftKey: true }), ALL)).toStrictEqual({
      kind: "machine",
      to: "prev",
    });
    expect(emptyTabKey(key("x"), ALL)).toStrictEqual({ kind: "close" });
    expect(emptyTabKey(key("?", { shiftKey: true }), ALL)).toStrictEqual({
      kind: "help",
    });
  });

  it("変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない", () => {
    expect(emptyTabKey(key("t", { isComposing: true }), ALL)).toBeNull();
    expect(emptyTabKey(key("Enter", { keyCode: 229 }), ALL)).toBeNull();
    for (const mod of ["ctrlKey", "metaKey", "altKey"] as const)
      for (const k of ["t", "x", "Tab"])
        expect(emptyTabKey(key(k, { [mod]: true }), ALL), k).toBeNull();
  });

  it("`?` の一覧の表のキーは、どれも判定が受ける。判定が受ける字は、どれも表にある", () => {
    const rows = placeKeys().emptyTab.rows;
    for (const r of rows)
      for (const p of r.probes)
        expect(emptyTabKey(key(p), ALL), `${r.keys}: ${p}`).not.toBeNull();
    const listed = new Set(rows.flatMap((r) => r.probes));
    for (const k of "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ?")
      if (emptyTabKey(key(k), ALL) !== null)
        expect(listed.has(k), k).toBeTruthy();
  });
});

describe("マシンの一覧のキー", () => {
  it("j k・矢印で選び、Enter で決め、Esc で閉じる。ほかは受けない", () => {
    expect(machineListKey(key("j"))).toStrictEqual({
      kind: "move",
      to: "next",
    });
    expect(machineListKey(key("ArrowUp"))).toStrictEqual({
      kind: "move",
      to: "prev",
    });
    expect(machineListKey(key("Enter"))).toStrictEqual({ kind: "choose" });
    expect(machineListKey(key("Escape"))).toStrictEqual({ kind: "close" });
    expect(machineListKey(key("t"))).toBeNull();
    expect(machineListKey(key("Enter", { keyCode: 229 }))).toBeNull();
    expect(machineListKey(key("j", { ctrlKey: true }))).toBeNull();
  });
});
