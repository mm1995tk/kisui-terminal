// ブラウザのタブの Dialog（リーダーの `a`。BrowserWindow.tsx。#459）の中のキー。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import {
  BROWSER_WINDOW_ORDER,
  type BrowserOp,
  type BrowserWindowRow,
} from "../features/window.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import {
  placeItem,
  type FooterRow,
} from "#desktop/features/commands/placeKeys.ts";
import { T } from "../i18n/index.ts";
import type { BrowserTab } from "../features/tabs.ts";

/** Dialog の中のキーが表す動き。 */
export type BrowserWindowKey =
  /** 選ぶ行を、1 つ下（1）・上（-1）へ動かす（今できない行は飛ばす） */
  | { kind: "select"; step: 1 | -1 }
  /** いちばん上（first）・下（last）の今できる行を選ぶ */
  | { kind: "edge"; to: "first" | "last" }
  /** 選んでいる行の操作を行う */
  | { kind: "run" }
  /** 字で、その操作を行う */
  | { kind: "op"; op: BrowserOp }
  /** この Dialog のキーの一覧を出す（`?`） */
  | { kind: "help" };

/** 字 → 操作。字は Dialog の行の字（apps/browser/ui/features/window.ts の BROWSER_WINDOW_ORDER）から作り、戻る・進むに矢印を（URL バーのボタンと同じ向き）、大きくするに `=`（Shift なしの `+`）を足す。 */
const OPS: Readonly<Record<string, BrowserOp>> = {
  ...Object.fromEntries(BROWSER_WINDOW_ORDER.map((r) => [r.key, r.op])),
  ArrowLeft: "back",
  ArrowRight: "forward",
  "=": "zoomIn",
};

/**
 * Dialog の中のキー（字を打つ入力欄は無いので、字をそのまま使える。Esc は ModalCard が閉じるのに使う）。
 * 選ぶのは、ほかの Dialog と同じ j k（矢印も）と、端の g G（Home End も）。戻る・進むは h l（← → も。URL バーのボタンと同じ向き）。
 * Alt・Cmd・Ctrl を重ねたものと、変換中のキーは受けない。Shift は、字で見分ける（B と ?）。
 */
export function browserWindowKey(e: KeyLike): BrowserWindowKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return e.shiftKey ? null : { kind: "select", step: 1 };
    case "k":
    case "ArrowUp":
      return e.shiftKey ? null : { kind: "select", step: -1 };
    case "g":
    case "Home":
      return { kind: "edge", to: "first" };
    case "G":
    case "End":
      return { kind: "edge", to: "last" };
    case "Enter":
      return e.shiftKey ? null : { kind: "run" };
    case "?":
      return { kind: "help" };
  }
  const op = Object.hasOwn(OPS, e.key) ? OPS[e.key] : undefined;
  if (!op) return null;
  // 矢印は Shift を重ねたら受けない（字は、Shift で大文字になった字そのもので見分ける）
  if (e.shiftKey && e.key.startsWith("Arrow")) return null;
  return { kind: "op", op };
}

/**
 * Dialog の Key footer（共通フッタ）に出す、今効く操作。「移動」と「このページ」の 2 行（ほかの Dialog の「選んでいるタブ」「この DB のタブ」と同じ形）。
 * 今できない行（Dialog の行で薄くなっているもの。why がある）は出さない。どの Dialog でも同じ意味のキー（j k・Enter・Esc・`?`）は出さない
 * （h l は、この Dialog では戻る・進むなので出す）。キーと probes は `?` の一覧の表（placeKeys.ts の browserWindow）から引く（placeItem）。
 * 操作の名前は短い英語（`browserWindow.keys.<op>`。Dialog の行の名前はリーダーの browser.* と同じで長い）。このファイルのテストが、出す操作を判定が受けることと、
 * 表の操作がどれも、どこかの状態で Key footer に出ることを確かめる。
 */
export function browserWindowFooter(
  rows: readonly BrowserWindowRow[],
): FooterRow[] {
  const items = (ops: readonly BrowserOp[]) =>
    rows
      .filter((r) => ops.includes(r.op) && !r.why)
      .map((r) =>
        placeItem(
          "browserWindow",
          FOOTER_KEYS[r.op],
          T(`browserWindow.keys.${r.op}`),
          [r.key],
        ),
      );
  return [
    {
      title: T("browserWindow.foot.nav"),
      items: items(["back", "forward", "reload", "stop", "url"]),
    },
    {
      title: T("browserWindow.foot.page"),
      items: items([
        "copyUrl",
        "external",
        "login",
        "find",
        "zoomIn",
        "zoomOut",
        "zoomReset",
        "bookmark",
        "bookmarks",
        "devtools",
      ]),
    },
  ];
}

/** 操作 → `?` の一覧の表（placeKeys.ts の browserWindow）の行の keys。 */
const FOOTER_KEYS: Readonly<Record<BrowserOp, string>> = {
  back: "h / ←",
  forward: "l / →",
  reload: "r",
  stop: "c",
  url: "u",
  copyUrl: "y",
  external: "e",
  login: "s",
  find: "/",
  zoomIn: "+ =",
  zoomOut: "-",
  zoomReset: "0",
  bookmark: "b",
  bookmarks: "B",
  devtools: "i",
};

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { browserWindowRows } = await import("../features/window.ts");
  const { COMMON_KEYS, placeKeys } =
    await import("#desktop/features/commands/placeKeys.ts");
  const { NEW_TAB_URL } = await import("../features/newTab.ts");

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
      for (const k of footer(full).flatMap((r) =>
        r.items.flatMap((i) => i.keys),
      ))
        expect(!COMMON_KEYS.has(k) || k === "h" || k === "l", k).toBeTruthy();
    });
  });
}
