// DB のタブの Dialog（リーダーの `a`。db_window.tsx。#458）の中のキー。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import {
  placeItem,
  type FooterRow,
} from "#desktop/features/commands/place_keys.ts";
import { T } from "../i18n/index.ts";

/** Dialog の中のキーが表す動き。select・show・close・view・page・export は、一覧で選んでいる結果のタブに行う。ほかは DB のタブ全体に行う。 */
export type DbWindowKey =
  /** 選ぶ結果のタブを、1 つ下（1）・上（-1）へ動かす */
  | { kind: "select"; step: 1 | -1 }
  /** いちばん上（first）・下（last）の結果のタブを選ぶ */
  | { kind: "edge"; to: "first" | "last" }
  /** 選んでいる結果のタブを出して、Dialog を閉じる */
  | { kind: "show" }
  /** 選んでいる結果のタブを閉じる */
  | { kind: "close" }
  /** 選んでいる結果のタブを出し、データと Structure を切り替える */
  | { kind: "view" }
  /** 選んでいる結果のタブを出し、次・前のページを出す */
  | { kind: "page"; step: "next" | "prev" }
  /** 実行している SQL を取り消す */
  | { kind: "cancel" }
  /** 選んでいる結果のタブを出し、書き出しの Dialog を開く */
  | { kind: "export" }
  /** サイドバーのスキーマの木にキーを向ける */
  | { kind: "tree" }
  /** スキーマの木とテーブルの構造を読み直す */
  | { kind: "refresh" }
  /** この接続の SQL の履歴の Dialog を開く */
  | { kind: "history" }
  /** 権限を時間を決めて強める Dialog を開く */
  | { kind: "elevate" }
  /** 強めている権限を全部元に戻す */
  | { kind: "elevateEnd" }
  /** この Dialog のキーの一覧を出す（`?`） */
  | { kind: "help" };

/**
 * Dialog の中のキー（字を打つ入力欄は無いので、字をそのまま使える。Esc は ModalCard が閉じるのに使う）。
 * 選ぶのは、ほかの Dialog と同じ j k（矢印も）と、端の g G（Home End も）。ほかの字は、#458 までのリーダーの `d` のグループの字を引き継ぐ（t r e h s x p P）。
 * ページは、j k が選ぶになったので f b（forward・back。less・vim のページ送りの字）。
 * Alt・Cmd・Ctrl を重ねたものと、変換中のキーは受けない。Shift は、字で見分ける（P と ?）。
 */
export function dbWindowKey(e: KeyLike): DbWindowKey | null {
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
      return e.shiftKey ? null : { kind: "show" };
    case "x":
      return { kind: "close" };
    case "s":
      return { kind: "view" };
    case "f":
      return { kind: "page", step: "next" };
    case "b":
      return { kind: "page", step: "prev" };
    case "c":
      return { kind: "cancel" };
    case "e":
      return { kind: "export" };
    case "t":
      return { kind: "tree" };
    case "r":
      return { kind: "refresh" };
    case "h":
      return { kind: "history" };
    case "p":
      return { kind: "elevate" };
    case "P":
      return { kind: "elevateEnd" };
    case "?":
      return { kind: "help" };
  }
  return null;
}

/** Dialog の Key footer を決める、Dialog の今の状態。 */
export interface DbWindowState {
  /** 結果のタブを選んでいるか（結果のタブが 1 つも無ければ false） */
  selected: boolean;
  /** 選んでいる結果のタブが、木で選んだテーブルのものか（データと Structure を切り替えられる） */
  table: boolean;
  /** 選んでいる結果のタブの SQL が終わって結果があるか（ページを送れる） */
  done: boolean;
  /** 選んでいる結果のタブに、書き出せる行があるか */
  exportable: boolean;
  /** SQL を実行している最中か（取り消せる） */
  running: boolean;
  /** 強めている権限があるか（元に戻せる） */
  elevated: boolean;
}

/**
 * Dialog の Key footer（共通フッタ）に出す、今効く操作。「選んでいるタブ」（結果のタブがあるときだけ。無ければ操作の無い見出しだけになるので出さない。#526）と「この DB のタブ」の行。
 * 効かない操作は出さない。どの Dialog でも同じ意味のキー（j k・Enter・Esc・`?`）は出さない（h は、この Dialog では履歴なので出す）。
 * キーと probes は `?` の一覧の表（place_keys.ts の dbWindow）から引く（placeItem）。このファイルのテストが、出す操作を判定が受けることと、
 * 表の操作がどれも、どこかの状態で Key footer に出ることを確かめる。
 */
export function dbWindowFooter(s: DbWindowState): FooterRow[] {
  const item = (keys: string, label: Parameters<typeof T>[0]) =>
    placeItem("dbWindow", keys, T(label));
  const on = <V>(cond: boolean, v: V): V[] => (cond ? [v] : []);
  const selected: FooterRow = {
    title: T("dbWindow.foot.selected"),
    items: [
      item("x", "dbWindow.keys.close"),
      ...on(s.table, item("s", "dbWindow.keys.view")),
      ...on(s.done, item("f b", "dbWindow.keys.page")),
      ...on(s.exportable, item("e", "dbWindow.keys.export")),
    ],
  };
  return [
    ...on(s.selected, selected),
    {
      title: T("dbWindow.foot.tab"),
      items: [
        ...on(s.running, item("c", "dbWindow.keys.cancel")),
        item("t", "dbWindow.keys.tree"),
        item("r", "dbWindow.keys.refresh"),
        item("h", "dbWindow.keys.history"),
        item("p", "dbWindow.keys.elevate"),
        ...on(s.elevated, item("P", "dbWindow.keys.elevateEnd")),
      ],
    },
  ];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { COMMON_KEYS, placeKeys } =
    await import("#desktop/features/commands/place_keys.ts");
  const { keyEvent } = await import("../tests/support/key_event.ts");

  describe("dbWindowKey（DB のタブの Dialog のキー）", () => {
    it.each<[string, DbWindowKey | null]>([
      // 結果のタブを選ぶ
      ["j", { kind: "select", step: 1 }],
      ["ArrowDown", { kind: "select", step: 1 }],
      ["k", { kind: "select", step: -1 }],
      ["ArrowUp", { kind: "select", step: -1 }],
      ["Shift+ArrowDown", null],
      ["g", { kind: "edge", to: "first" }],
      ["Home", { kind: "edge", to: "first" }],
      ["G", { kind: "edge", to: "last" }],
      ["End", { kind: "edge", to: "last" }],
      // 選んだ結果のタブへの操作
      ["Enter", { kind: "show" }],
      ["x", { kind: "close" }],
      ["s", { kind: "view" }],
      ["f", { kind: "page", step: "next" }],
      ["b", { kind: "page", step: "prev" }],
      ["e", { kind: "export" }],
      // DB のタブ全体への操作
      ["c", { kind: "cancel" }],
      ["t", { kind: "tree" }],
      ["r", { kind: "refresh" }],
      ["h", { kind: "history" }],
      ["p", { kind: "elevate" }],
      ["Shift+P", { kind: "elevateEnd" }],
      ["Shift+?", { kind: "help" }],
      // タブを作る・閉じる・名前を変える・移すキーは持たない（Workspace switcher がする）
      ...["n", "N", "R", "m", "Tab", "1", "]", "[", "Shift+Enter"].map(
        (k): [string, null] => [k, null],
      ),
    ])("%s は %j", (keys, want) => {
      expect(dbWindowKey(keyEvent(keys))).toStrictEqual(want);
    });

    it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
      for (const k of ["j", "x", "Enter", "P", "c"]) {
        for (const mod of ["Ctrl", "Alt", "Cmd"])
          expect(dbWindowKey(keyEvent(`${mod}+${k}`))).toBeNull();
        expect(dbWindowKey(keyEvent(k, { isComposing: true }))).toBeNull();
      }
      // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
      expect(dbWindowKey(keyEvent("Enter", { keyCode: 229 }))).toBeNull();
    });

    it("`?` の一覧の表（place_keys.ts の dbWindow）のキーを、判定が受ける", () => {
      for (const r of placeKeys().dbWindow.rows)
        for (const p of r.probes)
          expect(dbWindowKey(keyEvent(p)), `${r.keys}: ${p}`).not.toBeNull();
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
    const tab = (...keys: string[]) => ["This DB tab", keys];

    it.each<[string, DbWindowState, unknown[]]>([
      [
        "全部効くとき",
        all,
        [
          ["Selected", ["x", "s", "f b", "e"]],
          tab("c", "t", "r", "h", "p", "P"),
        ],
      ],
      [
        "結果のタブが無く、何も実行しておらず、権限も強めていなければ、選んでいるタブの行は出さない（#526）",
        none,
        [tab("t", "r", "h", "p")],
      ],
      [
        "テーブルでなければ s、行が無ければ e を出さない",
        { ...none, selected: true, done: true },
        [["Selected", ["x", "f b"]], tab("t", "r", "h", "p")],
      ],
      [
        "選んでいなければ、ほかの印があっても、選んでいるタブの行を出さない",
        { ...all, selected: false },
        [tab("c", "t", "r", "h", "p", "P")],
      ],
    ])("%s", (_, state, want) => {
      expect(
        dbWindowFooter(state).map((r) => [
          r.title,
          r.items.map((i) => i.keys.join(" ")),
        ]),
      ).toStrictEqual(want);
    });

    it("`?` の一覧の表の操作は、どこでも同じキー（j k・Enter・Esc・`?`）を除き、どれも Key footer に出る。Key footer には、どこでも同じキーを出さない", () => {
      // h は、この Dialog では履歴（列を移るのではない）なので出す
      const common = (key: string) => COMMON_KEYS.has(key) && key !== "h";
      const shown = dbWindowFooter(all).flatMap((r) =>
        r.items.flatMap((i) => i.probes),
      );
      const table = placeKeys().dbWindow.rows.flatMap((r) => r.probes);
      expect(shown.sort()).toStrictEqual(
        table.filter((p) => !common(p)).sort(),
      );
    });
  });
}
