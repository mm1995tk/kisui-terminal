import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { KeyLike } from "#gui/features/commands/guiKeys.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "#gui/features/commands/placeKeys.ts";
import {
  splitDirKey,
  splitTarget,
  terminalWindowFooter,
  terminalWindowKey,
  type TerminalWindowState,
} from "./terminalWindowKey.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

const DIRS = [
  ["h", "ArrowLeft", "left"],
  ["j", "ArrowDown", "down"],
  ["k", "ArrowUp", "up"],
  ["l", "ArrowRight", "right"],
] as const;

describe("ターミナルのタブの Dialog のキー", () => {
  it("h j k l と矢印で、選ぶペインを隣へ移す", () => {
    for (const [letter, arrow, dir] of DIRS)
      for (const k of [letter, arrow])
        assert.deepEqual(terminalWindowKey(key(k)), { kind: "select", dir });
  });

  it("H J K L（Shift）で、選んでいるペインを隣と入れ替える", () => {
    for (const [letter, , dir] of DIRS)
      assert.deepEqual(
        terminalWindowKey(key(letter.toUpperCase(), { shiftKey: true })),
        { kind: "swap", dir },
      );
    // Shift+矢印は受けない（入れ替えは字だけ）
    assert.equal(terminalWindowKey(key("ArrowLeft", { shiftKey: true })), null);
  });

  it("Enter はフォーカスを移して閉じ、s は分け、o は外に出し、x は閉じ、z は隠し、r はリサイズモード、? は一覧", () => {
    assert.deepEqual(terminalWindowKey(key("Enter")), { kind: "focus" });
    assert.deepEqual(terminalWindowKey(key("s")), { kind: "split" });
    assert.deepEqual(terminalWindowKey(key("o")), { kind: "leave" });
    assert.deepEqual(terminalWindowKey(key("x")), { kind: "close" });
    assert.deepEqual(terminalWindowKey(key("z")), { kind: "zoom" });
    assert.deepEqual(terminalWindowKey(key("r")), { kind: "resize" });
    assert.deepEqual(terminalWindowKey(key("d")), { kind: "detach" });
    assert.deepEqual(terminalWindowKey(key("?", { shiftKey: true })), {
      kind: "help",
    });
  });

  it("タブを作る・閉じる・名前を変える・移すキーは持たない（Workspace switcher がする）", () => {
    for (const k of ["n", "N", "R", "m", "Tab", "1"])
      assert.equal(terminalWindowKey(key(k)), null, k);
    assert.equal(terminalWindowKey(key("Enter", { shiftKey: true })), null);
  });

  it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
    for (const k of ["h", "s", "x", "Enter", "H"]) {
      assert.equal(terminalWindowKey(key(k, { ctrlKey: true })), null);
      assert.equal(terminalWindowKey(key(k, { altKey: true })), null);
      assert.equal(terminalWindowKey(key(k, { metaKey: true })), null);
      assert.equal(terminalWindowKey(key(k, { isComposing: true })), null);
    }
    // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
    assert.equal(terminalWindowKey(key("Enter", { keyCode: 229 })), null);
  });

  it("`?` の一覧の表（placeKeys.ts の termWindow）のキーを、判定が受ける", () => {
    for (const r of placeKeys().termWindow.rows)
      for (const p of r.probes)
        assert.notEqual(
          terminalWindowKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
          null,
          `${r.keys}: ${p}`,
        );
  });
});

describe("分ける向きを待つ間のキー（s のあと）", () => {
  it("h j k l と矢印で、その向きに分ける", () => {
    for (const [letter, arrow, dir] of DIRS)
      for (const k of [letter, arrow])
        assert.deepEqual(splitDirKey(key(k)), { kind: "dir", dir });
  });

  it("Esc でやめる。変換を取り消す Esc ではやめない", () => {
    assert.deepEqual(splitDirKey(key("Escape")), { kind: "cancel" });
    assert.equal(splitDirKey(key("Escape", { isComposing: true })), null);
    assert.equal(splitDirKey(key("Escape", { keyCode: 229 })), null);
  });

  it("足すものを、空のタブと同じ字で決める。足せないものの字は受けない", () => {
    const kinds = ["terminal", "browser", "incognito", "db", "tab"] as const;
    const what = (k: string) =>
      splitDirKey(key(k, { shiftKey: k === "B" }), kinds);
    assert.deepEqual(
      ["t", "b", "B", "d", "m"].map(what),
      kinds.map((w) => ({ kind: "what", what: w })),
    );
    assert.equal(splitDirKey(key("b"), ["terminal", "db"]), null);
    assert.equal(splitDirKey(key("d")), null);
    assert.equal(splitDirKey(key("d", { ctrlKey: true }), kinds), null);
  });

  it("Tab で足す Pane のマシンを次に、Shift+Tab で前に替える", () => {
    assert.deepEqual(splitDirKey(key("Tab")), { kind: "machine", to: "next" });
    assert.deepEqual(splitDirKey(key("Tab", { shiftKey: true })), {
      kind: "machine",
      to: "prev",
    });
    assert.equal(splitDirKey(key("Tab", { ctrlKey: true })), null);
  });

  it("ほかのキーと、修飾キーを重ねたものは受けない", () => {
    for (const k of ["s", "x", "Enter", "?", "z"])
      assert.equal(splitDirKey(key(k)), null, k);
    assert.equal(splitDirKey(key("H", { shiftKey: true })), null);
    assert.equal(splitDirKey(key("h", { ctrlKey: true })), null);
  });
});

describe("terminalWindowFooter（Dialog の Key footer の今効く操作。#488）", () => {
  const all: TerminalWindowState = {
    splitting: false,
    kinds: ["terminal", "browser", "incognito", "db", "tab"],
    canLeave: true,
    empty: false,
    swappable: true,
    canZoom: true,
    canResize: true,
    detached: false,
  };
  const shown = (rows: FooterRow[]) =>
    rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

  it("全部効くときは、選んでいるペインの行と、このタブの行に、全部の操作を出す", () => {
    assert.deepEqual(shown(terminalWindowFooter(all)), [
      ["Selected pane", ["s", "H J K L", "o", "x"]],
      ["This tab", ["z", "r", "d"]],
    ]);
  });

  it("Detached Window にあるタブでは、d は戻す操作の名前で出る", () => {
    const items = terminalWindowFooter({ ...all, detached: true })[1].items;
    assert.deepEqual(items.at(-1)?.label, "attach");
    assert.deepEqual(
      terminalWindowFooter(all)[1].items.at(-1)?.label,
      "detach",
    );
  });

  it("隣が無ければ H J K L を、隠せなければ z を出さない（x は、どのペインでも出す）", () => {
    assert.deepEqual(
      shown(
        terminalWindowFooter({
          ...all,
          swappable: false,
          canZoom: false,
        }),
      ),
      [
        ["Selected pane", ["s", "o", "x"]],
        ["This tab", ["r", "d"]],
      ],
    );
  });

  it("動かせる境目が無ければ（ペインが 1 つ）r を出さない（#706）", () => {
    assert.deepEqual(
      shown(
        terminalWindowFooter({
          ...all,
          swappable: false,
          canZoom: false,
          canResize: false,
        }),
      ),
      [
        ["Selected pane", ["s", "o", "x"]],
        ["This tab", ["d"]],
      ],
    );
  });

  it("分ける向きを待つ間は、足すものと、向きと、やめる Esc だけ。ターミナルしか足せなければ、向きと Esc だけ", () => {
    const split = { ...all, splitting: true };
    assert.deepEqual(shown(terminalWindowFooter(split)), [
      ["What to open", ["t", "b", "B", "d", "m"]],
      ["Split direction", ["h j k l", "Esc"]],
    ]);
    assert.deepEqual(
      shown(terminalWindowFooter({ ...split, kinds: ["terminal", "db"] }))[0],
      ["What to open", ["t", "d"]],
    );
    assert.deepEqual(shown(terminalWindowFooter({ ...split, kinds: [] })), [
      ["Split direction", ["h j k l", "Esc"]],
    ]);
  });

  it("違う種類のペインと並んでいなければ、o を出さない", () => {
    assert.deepEqual(
      shown(terminalWindowFooter({ ...all, canLeave: false }))[0],
      ["Selected pane", ["s", "H J K L", "x"]],
    );
  });

  it("ペインを出せない間は、効く操作が無いので、見出しだけ", () => {
    for (const splitting of [false, true])
      assert.deepEqual(
        shown(terminalWindowFooter({ ...all, empty: true, splitting })),
        [
          ["Selected pane", []],
          ["This tab", []],
        ],
      );
  });

  it("Key footer に出す操作は、どれも判定が受ける（案内と受けるキーがずれない）", () => {
    for (const r of terminalWindowFooter(all))
      for (const i of r.items)
        for (const p of i.probes)
          assert.notEqual(
            terminalWindowKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
            null,
            `${i.keys}: ${p}`,
          );
    for (const r of terminalWindowFooter({ ...all, splitting: true }))
      for (const i of r.items)
        for (const p of i.probes)
          assert.notEqual(
            splitDirKey(key(p, { shiftKey: p === "B" }), all.kinds),
            null,
            `${i.keys}: ${p}`,
          );
  });

  it("`?` の一覧の表の操作は、どこでも同じキー（h j k l・Enter・Esc・`?`）を除き、どれも Key footer に出る。ふだんの Key footer には、どこでも同じキーを出さない", () => {
    const probes = terminalWindowFooter(all).flatMap((r) =>
      r.items.flatMap((i) => i.probes),
    );
    for (const r of placeKeys().termWindow.rows)
      for (const p of r.probes)
        if (!COMMON_KEYS.has(p))
          assert.ok(probes.includes(p), `${r.keys}: ${p}`);
    for (const p of probes) assert.ok(!COMMON_KEYS.has(p), p);
  });
});

it("分ける：選んだマシンが切れて、選ぶ欄が消えても、別のマシンに替えない", () => {
  assert.equal(splitTarget("devbox", false, "local"), "devbox");
  assert.equal(splitTarget("devbox", true, "local"), "devbox");
});

it("分ける：マシンを選んでいなければ、分ける Pane のマシンか、ふだんの決め方", () => {
  assert.equal(splitTarget(undefined, true, "local"), "local");
  assert.equal(splitTarget(undefined, false, "local"), undefined);
});
