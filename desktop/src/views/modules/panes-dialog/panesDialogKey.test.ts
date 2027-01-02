import { describe, expect, it } from "vitest";

import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "../../../features/commands/placeKeys.ts";
import {
  splitDirKey,
  splitTarget,
  panesDialogFooter,
  panesDialogKey,
  type PanesDialogState,
} from "./panesDialogKey.ts";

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
        expect(panesDialogKey(key(k))).toStrictEqual({ kind: "select", dir });
  });

  it("H J K L（Shift）で、選んでいるペインを隣と入れ替える", () => {
    for (const [letter, , dir] of DIRS)
      expect(
        panesDialogKey(key(letter.toUpperCase(), { shiftKey: true })),
      ).toStrictEqual({ kind: "swap", dir });
    // Shift+矢印は受けない（入れ替えは字だけ）
    expect(panesDialogKey(key("ArrowLeft", { shiftKey: true }))).toBeNull();
  });

  it("Enter はフォーカスを移して閉じ、s は分け、o は外に出し、x は閉じ、z は隠し、r はリサイズモード、? は一覧", () => {
    expect(panesDialogKey(key("Enter"))).toStrictEqual({ kind: "focus" });
    expect(panesDialogKey(key("s"))).toStrictEqual({ kind: "split" });
    expect(panesDialogKey(key("o"))).toStrictEqual({ kind: "leave" });
    expect(panesDialogKey(key("x"))).toStrictEqual({ kind: "close" });
    expect(panesDialogKey(key("z"))).toStrictEqual({ kind: "zoom" });
    expect(panesDialogKey(key("r"))).toStrictEqual({ kind: "resize" });
    expect(panesDialogKey(key("d"))).toStrictEqual({ kind: "detach" });
    expect(panesDialogKey(key("?", { shiftKey: true }))).toStrictEqual({
      kind: "help",
    });
  });

  it("タブを作る・閉じる・名前を変える・移すキーは持たない（Workspace switcher がする）", () => {
    for (const k of ["n", "N", "R", "m", "Tab", "1"])
      expect(panesDialogKey(key(k)), k).toBeNull();
    expect(panesDialogKey(key("Enter", { shiftKey: true }))).toBeNull();
  });

  it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
    for (const k of ["h", "s", "x", "Enter", "H"]) {
      expect(panesDialogKey(key(k, { ctrlKey: true }))).toBeNull();
      expect(panesDialogKey(key(k, { altKey: true }))).toBeNull();
      expect(panesDialogKey(key(k, { metaKey: true }))).toBeNull();
      expect(panesDialogKey(key(k, { isComposing: true }))).toBeNull();
    }
    // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
    expect(panesDialogKey(key("Enter", { keyCode: 229 }))).toBeNull();
  });

  it("`?` の一覧の表（placeKeys.ts の termWindow）のキーを、判定が受ける", () => {
    for (const r of placeKeys().termWindow.rows)
      for (const p of r.probes)
        expect(
          panesDialogKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
          `${r.keys}: ${p}`,
        ).not.toBeNull();
  });
});

describe("分ける向きを待つ間のキー（s のあと）", () => {
  it("h j k l と矢印で、その向きに分ける", () => {
    for (const [letter, arrow, dir] of DIRS)
      for (const k of [letter, arrow])
        expect(splitDirKey(key(k))).toStrictEqual({ kind: "dir", dir });
  });

  it("Esc でやめる。変換を取り消す Esc ではやめない", () => {
    expect(splitDirKey(key("Escape"))).toStrictEqual({ kind: "cancel" });
    expect(splitDirKey(key("Escape", { isComposing: true }))).toBeNull();
    expect(splitDirKey(key("Escape", { keyCode: 229 }))).toBeNull();
  });

  it("足すものを、空のタブと同じ字で決める。足せないものの字は受けない", () => {
    const kinds = ["terminal", "browser", "incognito", "db", "tab"] as const;
    const what = (k: string) =>
      splitDirKey(key(k, { shiftKey: k === "B" }), kinds);
    expect(["t", "b", "B", "d", "m"].map(what)).toStrictEqual(
      kinds.map((w) => ({ kind: "what", what: w })),
    );
    expect(splitDirKey(key("b"), ["terminal", "db"])).toBeNull();
    expect(splitDirKey(key("d"))).toBeNull();
    expect(splitDirKey(key("d", { ctrlKey: true }), kinds)).toBeNull();
  });

  it("Tab で足す Pane のマシンを次に、Shift+Tab で前に替える", () => {
    expect(splitDirKey(key("Tab"))).toStrictEqual({
      kind: "machine",
      to: "next",
    });
    expect(splitDirKey(key("Tab", { shiftKey: true }))).toStrictEqual({
      kind: "machine",
      to: "prev",
    });
    expect(splitDirKey(key("Tab", { ctrlKey: true }))).toBeNull();
  });

  it("ほかのキーと、修飾キーを重ねたものは受けない", () => {
    for (const k of ["s", "x", "Enter", "?", "z"])
      expect(splitDirKey(key(k)), k).toBeNull();
    expect(splitDirKey(key("H", { shiftKey: true }))).toBeNull();
    expect(splitDirKey(key("h", { ctrlKey: true }))).toBeNull();
  });
});

describe("panesDialogFooter（Dialog の Key footer の今効く操作。#488）", () => {
  const all: PanesDialogState = {
    splitting: false,
    kinds: ["terminal", "browser", "incognito", "db", "tab"],
    canLeave: true,
    float: "float",
    empty: false,
    swappable: true,
    canZoom: true,
    canResize: true,
    detached: false,
  };
  const shown = (rows: FooterRow[]) =>
    rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

  it("全部効くときは、選んでいるペインの行と、このタブの行に、全部の操作を出す", () => {
    expect(shown(panesDialogFooter(all))).toStrictEqual([
      ["Selected pane", ["s", "H J K L", "o", "f", "x"]],
      ["This tab", ["z", "r", "d"]],
    ]);
  });

  it("Detached Window にあるタブでは、d は戻す操作の名前で出る", () => {
    const items = panesDialogFooter({ ...all, detached: true })[1].items;
    expect(items.at(-1)?.label).toStrictEqual("attach");
    expect(panesDialogFooter(all)[1].items.at(-1)?.label).toStrictEqual(
      "detach",
    );
  });

  it("隣が無ければ H J K L を、隠せなければ z を出さない（x は、どのペインでも出す）", () => {
    expect(
      shown(
        panesDialogFooter({
          ...all,
          swappable: false,
          canZoom: false,
        }),
      ),
    ).toStrictEqual([
      ["Selected pane", ["s", "o", "f", "x"]],
      ["This tab", ["r", "d"]],
    ]);
  });

  it("動かせる境目が無ければ（ペインが 1 つ）r を出さない（#706）", () => {
    expect(
      shown(
        panesDialogFooter({
          ...all,
          swappable: false,
          canZoom: false,
          canResize: false,
        }),
      ),
    ).toStrictEqual([
      ["Selected pane", ["s", "o", "f", "x"]],
      ["This tab", ["d"]],
    ]);
  });

  it("分ける向きを待つ間は、足すものと、向きと、やめる Esc だけ。ターミナルしか足せなければ、向きと Esc だけ", () => {
    const split = { ...all, splitting: true };
    expect(shown(panesDialogFooter(split))).toStrictEqual([
      ["What to open", ["t", "b", "B", "d", "m"]],
      ["Split direction", ["h j k l", "Esc"]],
    ]);
    expect(
      shown(panesDialogFooter({ ...split, kinds: ["terminal", "db"] }))[0],
    ).toStrictEqual(["What to open", ["t", "d"]]);
    expect(shown(panesDialogFooter({ ...split, kinds: [] }))).toStrictEqual([
      ["Split direction", ["h j k l", "Esc"]],
    ]);
  });

  it("違う種類のペインと並んでいなければ、o を出さない", () => {
    expect(
      shown(panesDialogFooter({ ...all, canLeave: false }))[0],
    ).toStrictEqual(["Selected pane", ["s", "H J K L", "f", "x"]]);
  });

  it("f は、浮いているペインでは戻す操作の名前になり、浮かせられなければ出さない（#1013）", () => {
    const f = (float: PanesDialogState["float"]) =>
      panesDialogFooter({ ...all, float })[0].items.find(
        (i) => i.keys[0] === "f",
      )?.label;
    expect(f("float")).toBe("float");
    expect(f("dock")).toBe("dock");
    expect(f(undefined)).toBeUndefined();
  });

  it("ペインを出せない間は、効く操作が無いので、見出しだけ", () => {
    for (const splitting of [false, true])
      expect(
        shown(panesDialogFooter({ ...all, empty: true, splitting })),
      ).toStrictEqual([
        ["Selected pane", []],
        ["This tab", []],
      ]);
  });

  it("Key footer に出す操作は、どれも判定が受ける（案内と受けるキーがずれない）", () => {
    for (const r of panesDialogFooter(all))
      for (const i of r.items)
        for (const p of i.probes)
          expect(
            panesDialogKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
            `${i.keys}: ${p}`,
          ).not.toBeNull();
    for (const r of panesDialogFooter({ ...all, splitting: true }))
      for (const i of r.items)
        for (const p of i.probes)
          expect(
            splitDirKey(key(p, { shiftKey: p === "B" }), all.kinds),
            `${i.keys}: ${p}`,
          ).not.toBeNull();
  });

  it("`?` の一覧の表の操作は、どこでも同じキー（h j k l・Enter・Esc・`?`）を除き、どれも Key footer に出る。ふだんの Key footer には、どこでも同じキーを出さない", () => {
    const probes = panesDialogFooter(all).flatMap((r) =>
      r.items.flatMap((i) => i.probes),
    );
    for (const r of placeKeys().termWindow.rows)
      for (const p of r.probes)
        if (!COMMON_KEYS.has(p))
          expect(probes.includes(p), `${r.keys}: ${p}`).toBeTruthy();
    for (const p of probes) expect(!COMMON_KEYS.has(p), p).toBeTruthy();
  });
});

it("分ける：選んだマシンが切れて、選ぶ欄が消えても、別のマシンに替えない", () => {
  expect(splitTarget("devbox", false, "local")).toBe("devbox");
  expect(splitTarget("devbox", true, "local")).toBe("devbox");
});

it("分ける：マシンを選んでいなければ、分ける Pane のマシンか、ふだんの決め方", () => {
  expect(splitTarget(undefined, true, "local")).toBe("local");
  expect(splitTarget(undefined, false, "local")).toBeUndefined();
});
