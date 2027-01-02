import { describe, expect, it } from "vitest";

import { browserWindowRows } from "../features/window.ts";
import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "#desktop/features/commands/placeKeys.ts";
import { NEW_TAB_URL } from "../features/newTab.ts";
import type { BrowserTab } from "../features/tabs.ts";
import { browserWindowFooter, browserWindowKey } from "./browserWindowKey.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

describe("ブラウザのタブの Dialog のキー（#459）", () => {
  it("g G・Home End で、端の行を選ぶ", () => {
    for (const k of ["g", "Home"])
      expect(browserWindowKey(key(k))).toStrictEqual({
        kind: "edge",
        to: "first",
      });
    for (const k of ["G", "End"])
      expect(browserWindowKey(key(k))).toStrictEqual({
        kind: "edge",
        to: "last",
      });
  });

  it("j k と ↓ ↑ で選ぶ行を動かし、Enter で行う", () => {
    for (const k of ["j", "ArrowDown"])
      expect(browserWindowKey(key(k))).toStrictEqual({
        kind: "select",
        step: 1,
      });
    for (const k of ["k", "ArrowUp"])
      expect(browserWindowKey(key(k))).toStrictEqual({
        kind: "select",
        step: -1,
      });
    expect(browserWindowKey(key("Enter"))).toStrictEqual({ kind: "run" });
    expect(browserWindowKey(key("Enter", { shiftKey: true }))).toBeNull();
    expect(browserWindowKey(key("ArrowDown", { shiftKey: true }))).toBeNull();
  });

  it("h l と ← → は戻る・進む", () => {
    for (const k of ["h", "ArrowLeft"])
      expect(browserWindowKey(key(k))).toStrictEqual({
        kind: "op",
        op: "back",
      });
    for (const k of ["l", "ArrowRight"])
      expect(browserWindowKey(key(k))).toStrictEqual({
        kind: "op",
        op: "forward",
      });
    expect(browserWindowKey(key("ArrowLeft", { shiftKey: true }))).toBeNull();
  });

  it("行の字は、その行の操作を行う（Dialog の行の字と、判定の字がずれない）", () => {
    for (const r of browserWindowRows({
      id: "b1",
      target: "@local",
      workspace: "w1",
      url: "https://example.com/",
      title: "",
    }))
      expect(
        browserWindowKey(key(r.key, { shiftKey: /^[A-Z]$/.test(r.key) })),
        r.key,
      ).toStrictEqual({ kind: "op", op: r.op });
  });

  it("タブの操作（作る・閉じる・名前を変える・移す・ペインの並び・別の Window へ移す）のキーは持たない（Workspace switcher と、リーダーの p・d がする）", () => {
    for (const k of ["a", "d", "p", "n", "N", "x", "R", "m", "t", "Tab", "1"])
      expect(browserWindowKey(key(k)), k).toBeNull();
  });

  it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
    for (const k of ["j", "h", "r", "Enter", "B", "/"]) {
      expect(browserWindowKey(key(k, { ctrlKey: true }))).toBeNull();
      expect(browserWindowKey(key(k, { altKey: true }))).toBeNull();
      expect(browserWindowKey(key(k, { metaKey: true }))).toBeNull();
      expect(browserWindowKey(key(k, { isComposing: true }))).toBeNull();
    }
    // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
    expect(browserWindowKey(key("Enter", { keyCode: 229 }))).toBeNull();
  });

  it("`?` の一覧の表（placeKeys.ts の browserWindow）のキーを、判定が受ける", () => {
    for (const r of placeKeys().browserWindow.rows)
      for (const p of r.probes)
        expect(
          browserWindowKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
          `${r.keys}: ${p}`,
        ).not.toBeNull();
  });
});

describe("browserWindowFooter（Dialog の Key footer の今効く操作。#488）", () => {
  const tab = (over: Partial<BrowserTab> = {}): BrowserTab => ({
    id: "b1",
    target: "@local",
    workspace: "w1",
    url: "https://example.com/",
    title: "",
    ...over,
  });
  const shown = (rows: FooterRow[]) =>
    rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);
  const footer = (t: BrowserTab) => browserWindowFooter(browserWindowRows(t));
  const full = tab({
    zoom: 1.2,
    history: { back: true, forward: true },
    loading: { progress: 50 },
  });

  it("全部効くときは、移動の行と、このページの行に、全部の操作を出す", () => {
    expect(shown(footer(full))).toStrictEqual([
      ["Navigate", ["h", "l", "r", "c", "u"]],
      ["This page", ["y", "e", "s", "/", "+", "-", "0", "b", "B", "i"]],
    ]);
  });

  it("操作の名前は、短い英語（ほかの Dialog の Key footer と同じ。Dialog の行の長い名前ではない）", () => {
    expect(
      footer(full).flatMap((r) => r.items.map((i) => i.label)),
    ).toStrictEqual([
      "back",
      "forward",
      "reload",
      "stop loading",
      "edit URL",
      "copy URL",
      "external browser",
      "login",
      "find",
      "larger",
      "smaller",
      "original size",
      "bookmark",
      "bookmarks",
      "DevTools",
    ]);
  });

  it("今できない操作は出さない（履歴が無ければ h l、読み込み中でなければ c、シークレットなら s、元の大きさなら 0）", () => {
    expect(shown(footer(tab({ incognito: true })))).toStrictEqual([
      ["Navigate", ["r", "u"]],
      ["This page", ["y", "e", "/", "+", "-", "b", "B", "i"]],
    ]);
  });

  it("新しいタブのページは、ページが無いので、URL を打つ u と、ブックマークの一覧 B だけ", () => {
    expect(shown(footer(tab({ url: NEW_TAB_URL })))).toStrictEqual([
      ["Navigate", ["u"]],
      ["This page", ["B"]],
    ]);
  });

  it("Key footer に出す操作は、どれも判定が受ける（案内と受けるキーがずれない）", () => {
    for (const r of footer(full))
      for (const i of r.items)
        for (const p of i.probes)
          expect(
            browserWindowKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
            `${i.keys}: ${p}`,
          ).not.toBeNull();
  });

  it("`?` の一覧の表の操作は、どこでも同じキー（j k・Enter・Esc・`?`）を除き、どれも Key footer に出る。Key footer には、どこでも同じキーを出さない", () => {
    const probes = footer(full).flatMap((r) =>
      r.items.flatMap((i) => i.probes),
    );
    for (const r of placeKeys().browserWindow.rows)
      for (const p of r.probes)
        if (!COMMON_KEYS.has(p) || p === "h" || p === "l")
          expect(probes.includes(p), `${r.keys}: ${p}`).toBeTruthy();
    // h l は、この Dialog では戻る・進む（列を移るのではない）ので出す。ほかのどこでも同じキーは出さない
    for (const k of footer(full).flatMap((r) => r.items.flatMap((i) => i.keys)))
      expect(!COMMON_KEYS.has(k) || k === "h" || k === "l", k).toBeTruthy();
  });
});
