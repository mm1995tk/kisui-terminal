import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(emptyTabKey(key("t"), ALL), {
      kind: "make",
      what: "terminal",
    });
    assert.deepEqual(emptyTabKey(key("b"), ALL), {
      kind: "make",
      what: "browser",
    });
    assert.deepEqual(emptyTabKey(key("B", { shiftKey: true }), ALL), {
      kind: "make",
      what: "incognito",
    });
    assert.deepEqual(emptyTabKey(key("d"), ALL), { kind: "make", what: "db" });
    for (const k of ["b", "B"])
      assert.equal(emptyTabKey(key(k), ["terminal", "db"]), null, k);
  });

  it("j k g G と矢印で選び、Enter で決める。空のタブを作った Enter を押したままでも、決めない", () => {
    assert.deepEqual(emptyTabKey(key("j"), ALL), { kind: "move", to: "next" });
    assert.deepEqual(emptyTabKey(key("ArrowUp"), ALL), {
      kind: "move",
      to: "prev",
    });
    assert.deepEqual(emptyTabKey(key("G"), ALL), { kind: "move", to: "last" });
    assert.deepEqual(emptyTabKey(key("Enter"), ALL), { kind: "choose" });
    assert.equal(emptyTabKey(key("Enter", { repeat: true }), ALL), null);
  });

  it("Tab・Shift+Tab でマシンを替え、x で閉じ、? で一覧を出す", () => {
    assert.deepEqual(emptyTabKey(key("Tab"), ALL), {
      kind: "machine",
      to: "next",
    });
    assert.deepEqual(emptyTabKey(key("Tab", { shiftKey: true }), ALL), {
      kind: "machine",
      to: "prev",
    });
    assert.deepEqual(emptyTabKey(key("x"), ALL), { kind: "close" });
    assert.deepEqual(emptyTabKey(key("?", { shiftKey: true }), ALL), {
      kind: "help",
    });
  });

  it("変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない", () => {
    assert.equal(emptyTabKey(key("t", { isComposing: true }), ALL), null);
    assert.equal(emptyTabKey(key("Enter", { keyCode: 229 }), ALL), null);
    for (const mod of ["ctrlKey", "metaKey", "altKey"] as const)
      for (const k of ["t", "x", "Tab"])
        assert.equal(emptyTabKey(key(k, { [mod]: true }), ALL), null, k);
  });

  it("`?` の一覧の表のキーは、どれも判定が受ける。判定が受ける字は、どれも表にある", () => {
    const rows = placeKeys().emptyTab.rows;
    for (const r of rows)
      for (const p of r.probes)
        assert.notEqual(emptyTabKey(key(p), ALL), null, `${r.keys}: ${p}`);
    const listed = new Set(rows.flatMap((r) => r.probes));
    for (const k of "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ?")
      if (emptyTabKey(key(k), ALL) !== null) assert.ok(listed.has(k), k);
  });
});

describe("マシンの一覧のキー", () => {
  it("j k・矢印で選び、Enter で決め、Esc で閉じる。ほかは受けない", () => {
    assert.deepEqual(machineListKey(key("j")), { kind: "move", to: "next" });
    assert.deepEqual(machineListKey(key("ArrowUp")), {
      kind: "move",
      to: "prev",
    });
    assert.deepEqual(machineListKey(key("Enter")), { kind: "choose" });
    assert.deepEqual(machineListKey(key("Escape")), { kind: "close" });
    assert.equal(machineListKey(key("t")), null);
    assert.equal(machineListKey(key("Enter", { keyCode: 229 })), null);
    assert.equal(machineListKey(key("j", { ctrlKey: true })), null);
  });
});
