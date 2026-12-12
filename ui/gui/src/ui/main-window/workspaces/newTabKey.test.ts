import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import {
  NEW_TAB_KIND_KEYS,
  newTabInputKey,
  newTabKinds,
  newTabListKey,
  newTabMenuItems,
} from "./newTabKey.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

describe("タブを作る行の、名前の入力欄のキー", () => {
  it("Tab で次のマシン、Shift+Tab で前のマシンに替える", () => {
    assert.deepEqual(newTabInputKey(key("Tab")), {
      kind: "machine",
      to: "next",
    });
    assert.deepEqual(newTabInputKey(key("Tab", { shiftKey: true })), {
      kind: "machine",
      to: "prev",
    });
    assert.equal(newTabInputKey(key("Tab", { ctrlKey: true })), null);
  });

  it("↓ で一覧を開く。Enter で作り、Esc でやめる", () => {
    assert.deepEqual(newTabInputKey(key("ArrowDown")), { kind: "openList" });
    assert.deepEqual(newTabInputKey(key("Enter")), { kind: "submit" });
    assert.deepEqual(newTabInputKey(key("Escape")), { kind: "cancel" });
  });

  it("押したままのリピートの Enter では作らない（行を出した Enter を押したままでも、空の名前で作らない。#461）", () => {
    assert.equal(newTabInputKey(key("Enter", { repeat: true })), null);
    assert.deepEqual(newTabInputKey(key("Enter", { repeat: false })), {
      kind: "submit",
    });
  });

  it("字（j n N など）は受けない（入力欄にそのまま打てる）", () => {
    for (const k of ["j", "n", "N", "x", " "])
      assert.equal(newTabInputKey(key(k)), null);
  });

  it("変換中のキーでは、決めない・やめない・マシンを替えない・一覧を開かない", () => {
    for (const k of ["Enter", "Escape", "Tab", "ArrowDown"]) {
      assert.equal(newTabInputKey(key(k, { isComposing: true })), null);
      assert.equal(newTabInputKey(key(k, { keyCode: 229 })), null);
    }
  });
});

describe("タブを作る行の、マシンの一覧のキー", () => {
  it("j k と ↓ ↑ で選び、Enter で決め、Esc で一覧だけを閉じる", () => {
    for (const k of ["j", "ArrowDown"])
      assert.deepEqual(newTabListKey(key(k)), { kind: "move", to: "next" });
    for (const k of ["k", "ArrowUp"])
      assert.deepEqual(newTabListKey(key(k)), { kind: "move", to: "prev" });
    assert.deepEqual(newTabListKey(key("Enter")), { kind: "choose" });
    assert.deepEqual(newTabListKey(key("Escape")), { kind: "close" });
  });

  it("ほかのキーと、Ctrl・Cmd・Alt を重ねたものと、変換中のキーは受けない", () => {
    assert.equal(newTabListKey(key("a")), null);
    assert.equal(newTabListKey(key("j", { ctrlKey: true })), null);
    assert.equal(newTabListKey(key("Enter", { keyCode: 229 })), null);
    assert.equal(newTabListKey(key("Escape", { isComposing: true })), null);
  });
});

describe("作るタブの種類のメニュー（#456・#576）", () => {
  const all = newTabKinds(true);
  const run = () => {};

  it("内蔵ブラウザが無効なら、ブラウザとシークレットは一覧に無い", () => {
    assert.deepEqual(all, ["terminal", "browser", "incognito", "db"]);
    assert.deepEqual(newTabKinds(false), ["terminal", "db"]);
  });

  it("種類の字は、種類どうしで重ならない", () => {
    const keys = all.map((k) => NEW_TAB_KIND_KEYS[k]);
    assert.equal(new Set(keys).size, keys.length);
  });

  it("Workspace switcher のメニュー：上から Terminal・Browser・Private browser・Database に、t・b・B・d", () => {
    const items = newTabMenuItems(true, run, false);
    assert.deepEqual(
      items.map((i) => [i.label, i.key]),
      [
        ["Terminal", "t"],
        ["Browser", "b"],
        ["Private browser", "B"],
        ["Database", "d"],
      ],
    );
  });

  it("内蔵ブラウザが無効なら、Terminal と Database だけ", () => {
    assert.deepEqual(
      newTabMenuItems(false, run, true).map((i) => i.key),
      ["t", "T", "d"],
    );
    assert.deepEqual(
      newTabMenuItems(false, run, false).map((i) => i.key),
      ["t", "d"],
    );
  });

  it("サイドバーのメニューは、Terminal の下に Terminal (choose a machine)（T）を足す。字はどれも重ならない", () => {
    const items = newTabMenuItems(true, run, true);
    assert.deepEqual(
      items.map((i) => [i.label, i.key]),
      [
        ["Terminal", "t"],
        ["Terminal (choose a machine)", "T"],
        ["Browser", "b"],
        ["Private browser", "B"],
        ["Database", "d"],
      ],
    );
    const keys = items.map((i) => i.key);
    assert.equal(new Set(keys).size, keys.length);
  });

  it("項目を決めると、その種類で run を呼ぶ", () => {
    const got: string[] = [];
    for (const i of newTabMenuItems(true, (w) => got.push(w), true)) i.run();
    assert.deepEqual(got, [
      "terminal",
      "terminal.pick",
      "browser",
      "incognito",
      "db",
    ]);
  });
});
