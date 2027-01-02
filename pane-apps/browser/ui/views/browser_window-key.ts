// ブラウザのタブの Dialog（リーダーの `a`。browser_window.tsx。#459）の中のキー。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import {
  BROWSER_WINDOW_ORDER,
  type BrowserOp,
  type BrowserWindowRow,
} from "../features/window.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import {
  placeItem,
  type FooterRow,
} from "#desktop/features/commands/place_keys.ts";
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

/** 字 → 操作。字は Dialog の行の字（pane-apps/browser/ui/features/window.ts の BROWSER_WINDOW_ORDER）から作り、戻る・進むに矢印を（URL バーのボタンと同じ向き）、大きくするに `=`（Shift なしの `+`）を足す。 */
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
 * （h l は、この Dialog では戻る・進むなので出す）。キーと probes は `?` の一覧の表（place_keys.ts の browserWindow）から引く（placeItem）。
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

/** 操作 → `?` の一覧の表（place_keys.ts の browserWindow）の行の keys。 */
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
    await import("#desktop/features/commands/place_keys.ts");
  const { NEW_TAB_URL } = await import("../features/new_tab.ts");
  const { keyEvent } = await import("../tests/support/key_event.ts");

  const rows = (over: Partial<BrowserTab> = {}) =>
    browserWindowRows({
      id: "b1",
      target: "@local",
      workspace: "w1",
      url: "https://example.com/",
      title: "",
      ...over,
    });

  describe("browserWindowKey（ブラウザのタブの Dialog のキー。#459）", () => {
    it.each<[string, BrowserWindowKey | null]>([
      ["j", { kind: "select", step: 1 }],
      ["ArrowDown", { kind: "select", step: 1 }],
      ["k", { kind: "select", step: -1 }],
      ["ArrowUp", { kind: "select", step: -1 }],
      ["g", { kind: "edge", to: "first" }],
      ["Home", { kind: "edge", to: "first" }],
      ["G", { kind: "edge", to: "last" }],
      ["End", { kind: "edge", to: "last" }],
      ["Enter", { kind: "run" }],
      ["Shift+Enter", null],
      ["Shift+ArrowDown", null],
      // 字のほかに、矢印でも戻る・進む
      ["ArrowLeft", { kind: "op", op: "back" }],
      ["ArrowRight", { kind: "op", op: "forward" }],
      ["Shift+ArrowLeft", null],
      ["=", { kind: "op", op: "zoomIn" }],
      ["Shift+?", { kind: "help" }],
      // 行の字は、その行の操作を行う
      ...rows().map((r): [string, BrowserWindowKey] => [
        r.key,
        { kind: "op", op: r.op },
      ]),
      // タブの操作（作る・閉じる・名前を変える・移す・ペインの並び・別の Window へ移す）のキーは持たない（Workspace switcher と、リーダーの p・d がする）
      ...["a", "d", "p", "n", "N", "x", "R", "m", "t", "Tab", "1"].map(
        (k): [string, null] => [k, null],
      ),
    ])("%s は %j", (keys, want) => {
      expect(browserWindowKey(keyEvent(keys))).toStrictEqual(want);
    });

    it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
      for (const k of ["j", "h", "r", "Enter", "B", "/"]) {
        for (const mod of ["Ctrl", "Alt", "Cmd"])
          expect(browserWindowKey(keyEvent(`${mod}+${k}`))).toBeNull();
        expect(browserWindowKey(keyEvent(k, { isComposing: true }))).toBeNull();
      }
      // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
      expect(browserWindowKey(keyEvent("Enter", { keyCode: 229 }))).toBeNull();
    });

    it("`?` の一覧の表（place_keys.ts の browserWindow）のキーを、判定が受ける", () => {
      for (const r of placeKeys().browserWindow.rows)
        for (const p of r.probes)
          expect(
            browserWindowKey(keyEvent(p)),
            `${r.keys}: ${p}`,
          ).not.toBeNull();
    });
  });

  describe("browserWindowFooter（Dialog の Key footer の今効く操作。#488）", () => {
    const full = browserWindowFooter(
      rows({
        zoom: 1.2,
        history: { back: true, forward: true },
        loading: { progress: 50 },
      }),
    );

    it("全部効くときは、移動の行と、このページの行に、全部の操作を、短い英語の名前で出す（Dialog の行の長い名前ではない）", () => {
      expect(
        full.map((r) => [
          r.title,
          r.items.map((i) => `${i.keys.join(" ")} ${i.label}`),
        ]),
      ).toStrictEqual([
        [
          "Navigate",
          ["h back", "l forward", "r reload", "c stop loading", "u edit URL"],
        ],
        [
          "This page",
          [
            "y copy URL",
            "e external browser",
            "s login",
            "/ find",
            "+ larger",
            "- smaller",
            "0 original size",
            "b bookmark",
            "B bookmarks",
            "i DevTools",
          ],
        ],
      ]);
    });

    it.each<[string, Partial<BrowserTab>, string, string]>([
      [
        "今できない操作（履歴が無ければ h l、読み込み中でなければ c、シークレットなら s、元の大きさなら 0）",
        { incognito: true },
        "r u",
        "y e / + - b B i",
      ],
      [
        "新しいタブのページでは、ページへの操作",
        { url: NEW_TAB_URL },
        "u",
        "B",
      ],
    ])("出さない：%s", (_, tab, navigate, page) => {
      expect(
        browserWindowFooter(rows(tab)).map((r) =>
          r.items.flatMap((i) => i.keys).join(" "),
        ),
      ).toStrictEqual([navigate, page]);
    });

    it("`?` の一覧の表の操作は、どこでも同じキー（j k・Enter・Esc・`?`）を除き、どれも Key footer に出る。Key footer には、どこでも同じキーを出さない", () => {
      // h l は、この Dialog では戻る・進む（列を移るのではない）なので出す。矢印は、字と同じ項目の別のキー
      const common = (key: string) =>
        COMMON_KEYS.has(key) && !/^([hl]|Arrow(Left|Right))$/.test(key);
      const shown = full.flatMap((r) => r.items.flatMap((i) => i.probes));
      const table = placeKeys().browserWindow.rows.flatMap((r) => r.probes);
      expect(shown.sort()).toStrictEqual(
        table.filter((p) => !common(p)).sort(),
      );
    });
  });
}
