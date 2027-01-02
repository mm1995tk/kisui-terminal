// Workspace switcher（リーダーの `w`・`t`。create_switcher.ts）の中のキー。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import { confirmFooter } from "../../../modules/commands/confirm-footer.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "../../../../features/commands/gui_keys.ts";
import {
  listStep,
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../../features/commands/place_keys.ts";
import { T } from "../../../../i18n/index.ts";

/** 番号のキーで移れる行の数（1〜9） */
const NUMBERED = 9;

/** 上から i 番目（0 から）の行に出す番号。番号が付かない行なら undefined */
export const numberAt = (i: number): number | undefined =>
  i >= 0 && i < NUMBERED ? i + 1 : undefined;

/** 中のキーが表す動き。 */
export type SwitcherKey =
  /** キーが効く列の中で、選ぶ行を動かす（next・prev は、端では反対の端へ回る） */
  | { kind: "move"; to: "next" | "prev" | "first" | "last" }
  /** キーが効く列を移る（左がワークスペース、右がそのタブ） */
  | { kind: "col"; to: "ws" | "tab" }
  /** 選んでいる行を開いて閉じる（ワークスペースの列ならそのワークスペースへ移り、タブの列ならそのタブを出す） */
  | { kind: "go" }
  /** 選んでいる行（ワークスペースかタブ）を 1 つ下・上へ並べ替える */
  | { kind: "reorder"; dir: "up" | "down" }
  /** 作る（ワークスペースの列ならワークスペース、タブの列ならタブ。タブは、空のタブ） */
  | { kind: "new" }
  /** 選んでいるワークスペースに空のタブを作る（どちらの列でも。タブの無いワークスペースでも使える） */
  | { kind: "newTab" }
  /** 選んでいる行（ワークスペースかタブ）の名前を変える */
  | { kind: "rename" }
  /** 選んでいる行を閉じる（失うものがあれば、その行で y / n で確かめる） */
  | { kind: "close" }
  /** 選んでいるタブをつかむ（タブの列だけ。別のワークスペースへ移すために、つかんでいる間のキーに替わる。switcher-hold.ts） */
  | { kind: "hold" }
  /** キーが効く列の、上から n 番目の行を開く（1〜9。その行が無ければ何もしない） */
  | { kind: "number"; n: number }
  /** キーの一覧を出す（`?`） */
  | { kind: "help" }
  /** やめる（Esc） */
  | { kind: "cancel" };

/**
 * 中のキー（打った文字で絞り込む入力欄は無いので、字をそのまま使える）。
 * マシンを選ぶ Dialog と同じ動かし方（j k・矢印・g G・Home End・Ctrl+J / Ctrl+K・Enter）に、列を移る（h l・矢印の左右）と、並べ替え（J K）と、ワークスペースを作る・名前を変える・閉じる（n r x）と、タブを作る（N）と、番号（1〜9。その行を開く）を足した。
 * 並べ替え・名前を変える・閉じる・作る（n）は、効いている列の選んでいる行（ワークスペースかタブ）に効く（n は、ワークスペースの列ならワークスペース、タブの列ならタブを作る）。N は、どちらの列でも、選んでいるワークスペースにタブを作る。閉じるときは、失うものがあれば、その行で y / n で確かめる。
 * Alt・Cmd・Ctrl を重ねたものは受けない（Ctrl+J・Ctrl+K を除く）。変換中のキーも受けない。
 */
export function switcherKey(e: KeyLike): SwitcherKey | null {
  if (isComposingKey(e)) return null;
  const step = listStep(e);
  if (step !== 0) return { kind: "move", to: step === 1 ? "next" : "prev" };
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return { kind: "move", to: "next" };
    case "k":
    case "ArrowUp":
      return { kind: "move", to: "prev" };
    case "g":
    case "Home":
      return { kind: "move", to: "first" };
    case "G":
    case "End":
      return { kind: "move", to: "last" };
    case "h":
    case "ArrowLeft":
      return { kind: "col", to: "ws" };
    case "l":
    case "ArrowRight":
      return { kind: "col", to: "tab" };
    case "J":
      return { kind: "reorder", dir: "down" };
    case "K":
      return { kind: "reorder", dir: "up" };
    case "Enter":
      return e.shiftKey ? null : { kind: "go" };
    case "n":
      return { kind: "new" };
    case "N":
      return { kind: "newTab" };
    case "r":
      return { kind: "rename" };
    case "x":
      return { kind: "close" };
    case "m":
      return { kind: "hold" };
    case "?":
      return { kind: "help" };
    case "Escape":
      return { kind: "cancel" };
  }
  return /^[1-9]$/.test(e.key) ? { kind: "number", n: Number(e.key) } : null;
}

/** タブをつかんでいる間のキーが表す動き。 */
export type HoldKey =
  /** ワークスペースの列なら移す先のワークスペースを（端では反対の端へ回る）、タブの列ならつかんだタブの入る位置を（端では止まる）、1 つ動かす */
  | { kind: "move"; to: "next" | "prev" }
  /** キーが効く列を移る（入る位置は変えない） */
  | { kind: "col"; to: "ws" | "tab" }
  /** 落とす（Enter・m） */
  | { kind: "drop" }
  /** やめて、つかんだときの所に戻す（Workspace switcher は閉じない） */
  | { kind: "cancel" };

/**
 * タブをつかんでいる間（m のあと）のキー。動かす（j k・矢印・Ctrl+J / Ctrl+K）・列を移る（h l・矢印の左右）・落とす（Enter・m）・やめる（Esc）だけで、ほかは受けない。
 * Alt・Cmd・Ctrl を重ねたもの（Ctrl+J・Ctrl+K を除く）と変換中のキーも受けない。
 */
export function holdKey(e: KeyLike): HoldKey | null {
  if (isComposingKey(e)) return null;
  const step = listStep(e);
  if (step !== 0) return { kind: "move", to: step === 1 ? "next" : "prev" };
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return { kind: "move", to: "next" };
    case "k":
    case "ArrowUp":
      return { kind: "move", to: "prev" };
    case "h":
    case "ArrowLeft":
      return { kind: "col", to: "ws" };
    case "l":
    case "ArrowRight":
      return { kind: "col", to: "tab" };
    case "Enter":
      return e.shiftKey ? null : { kind: "drop" };
    case "m":
      return { kind: "drop" };
    case "Escape":
      return { kind: "cancel" };
  }
  return null;
}

/** Key footer を決める、今の状態（上ほど先に見る）。 */
export type SwitcherState =
  /** タブをつかんでいる（m のあと） */
  | { mode: "hold" }
  /** ワークスペースかタブの名前を打っている */
  | { mode: "typing" }
  /** ワークスペースを閉じるか確かめている（y / n） */
  | { mode: "confirm" }
  /** タブの列にキーがあり、タブを選んでいる */
  | { mode: "tab" }
  /** ワークスペースの列にキーがある。hasWs は、選んでいるワークスペースがあるか */
  | { mode: "ws"; hasWs: boolean };

/**
 * Key footer（共通フッタ）に出す、今効く操作。サイドバーの幅に収めるので、いつも 1 行（見出しは、何に効くか）。
 * どこでも同じ意味のキー（j k h l・矢印・Enter・Esc・`?`）は出さない。
 * 意味が変わる間（タブをつかんでいる間）だけ出す。番号は、行の右に出ている。
 * ふだんの操作のキーと probes は `?` の一覧の表（place_keys.ts の switcher・switcherTabs）から引く（placeItem）。
 * このファイルのテストが、出す操作をその状態の判定が受けることと、表の操作がどれも、どこかの状態で Key footer に出ることを確かめる。
 */
export function switcherFooter(s: SwitcherState): FooterRow[] {
  switch (s.mode) {
    case "hold":
      return holdRows();
    case "typing":
      return typingRows();
    case "confirm":
      return confirmFooter(T("confirm.keys.close"));
    case "tab":
      return tabRows();
    case "ws":
      return wsRows(s.hasWs);
  }
}

type Label = Parameters<typeof T>[0];

/** タブをつかんでいる間（意味が変わるので、j k・h l・Enter・Esc も出す）。 */
function holdRows(): FooterRow[] {
  return [
    {
      title: T("switcher.foot.hold"),
      items: [
        item(["j", "k"], "switcher.keys.holdMove", ["j", "k"]),
        item(["h", "l"], "switcher.keys.holdCols", ["h", "l"]),
        item(["Enter"], "switcher.keys.holdDrop", ["Enter"]),
        item(["Esc"], "switcher.keys.holdCancel", ["Escape"]),
      ],
    },
  ];
}

/** 名前を打っている間。決める Enter・やめる Esc は、どの入力欄でも同じなので、見出しだけを出す。 */
function typingRows(): FooterRow[] {
  return [{ title: T("switcher.foot.typing"), items: [] }];
}

/** タブの列（選んでいるタブへの操作）。項目は `?` の一覧の表 switcherTabs から引く。 */
function tabRows(): FooterRow[] {
  const tab = (keys: string, label: Label) =>
    placeItem("switcherTabs", keys, T(label));
  return [
    {
      title: T("switcher.foot.tab"),
      items: [
        tab("r", "switcher.keys.rename"),
        tab("x", "switcher.keys.close"),
        tab("J K", "switcher.keys.reorder"),
        tab("m", "switcher.keys.hold"),
        tab("n", "switcher.keys.newTab"),
      ],
    },
  ];
}

/** ワークスペースの列（選んでいるワークスペースへの操作と、ワークスペースを作る操作）。項目は `?` の一覧の表 switcher から引く。 */
function wsRows(hasWs: boolean): FooterRow[] {
  const ws = (keys: string, label: Label) =>
    placeItem("switcher", keys, T(label));
  return [
    {
      title: T("switcher.foot.ws"),
      items: [
        ...(hasWs
          ? [
              ws("N", "switcher.keys.newTab"),
              ws("r", "switcher.keys.rename"),
              ws("x", "switcher.keys.close"),
              ws("J K", "switcher.keys.reorder"),
            ]
          : []),
        ws("n", "switcher.keys.new"),
      ],
    },
  ];
}

/** `?` の一覧の表に無い状態（つかんでいる間・確かめている間）の項目。probes はその状態の判定が受けるはずのキー */
function item(
  keys: string[],
  label: Label,
  probes: readonly string[],
): FooterItem {
  return { keys, label: T(label), probes };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { confirmKey } =
    await import("#support/ui/components/confirm/confirm-key.ts");
  const { COMMON_KEYS, placeKeys } =
    await import("../../../../features/commands/place_keys.ts");
  const { composing, footerKeys, footerProbes, press, presses } =
    await import("../../../../../tests/support/keys.ts");

  /** 行と列の動かし方は、ふだんも、タブをつかんでいる間も同じ */
  const MOVES: [string, HoldKey & SwitcherKey][] = [
    ["j ArrowDown Ctrl+j", { kind: "move", to: "next" }],
    ["k ArrowUp Ctrl+k", { kind: "move", to: "prev" }],
    ["h ArrowLeft", { kind: "col", to: "ws" }],
    ["l ArrowRight", { kind: "col", to: "tab" }],
  ];

  it("Workspace switcher のキー", () => {
    const table: [string, SwitcherKey][] = [
      ...MOVES,
      ["g Home", { kind: "move", to: "first" }],
      ["G End", { kind: "move", to: "last" }],
      ["Enter", { kind: "go" }],
      ["Escape", { kind: "cancel" }],
      ["J", { kind: "reorder", dir: "down" }],
      ["K", { kind: "reorder", dir: "up" }],
      ["n", { kind: "new" }],
      ["N", { kind: "newTab" }],
      ["r", { kind: "rename" }],
      ["x", { kind: "close" }],
      ["m", { kind: "hold" }],
      ["?", { kind: "help" }],
      ["1", { kind: "number", n: 1 }],
      ["9", { kind: "number", n: 9 }],
    ];
    for (const [keys, want] of table)
      for (const [k, e] of presses(keys))
        expect(switcherKey(e), k).toStrictEqual(want);
  });

  it("タブをつかんでいる間（m のあと）のキー。並べ替え・作る・閉じる・`?` などは受けない", () => {
    const table: [string, HoldKey][] = [
      ...MOVES,
      ["Enter m", { kind: "drop" }],
      ["Escape", { kind: "cancel" }],
    ];
    for (const [keys, want] of table)
      for (const [k, e] of presses(keys))
        expect(holdKey(e), k).toStrictEqual(want);
    for (const [k, e] of presses("J K n N r x y Tab 1 ?"))
      expect(holdKey(e), k).toBeNull();
  });

  it("どちらも、修飾キーを重ねたものと、変換中のキーは受けない。使わない字と Tab も受けない", () => {
    const withMods =
      "Shift+Enter Cmd+j Ctrl+h Alt+l Cmd+l Ctrl+x Cmd+n Cmd+N Ctrl+m Cmd+1 Ctrl+? Ctrl+Escape";
    for (const judge of [switcherKey, holdKey]) {
      for (const [k, e] of presses(withMods)) expect(judge(e), k).toBeNull();
      for (const k of ["j", "h", "Enter", "Escape", "m", "1"])
        for (const e of composing(k)) expect(judge(e), k).toBeNull();
    }
    for (const [k, e] of presses("a q Tab 0"))
      expect(switcherKey(e), k).toBeNull();
  });

  it("番号は、上から 9 行目までに付く", () => {
    expect([0, 8, 9].map(numberAt)).toStrictEqual([1, 9, undefined]);
  });

  describe("Key footer の今効く操作（#487）", () => {
    it("どの状態でも 1 行だけ。意味が変わる、つかんでいる間だけ、どこでも同じキーも出す", () => {
      const table: [SwitcherState, title: string, keys: string[]][] = [
        [{ mode: "ws", hasWs: true }, "Workspace", ["N", "r", "x", "J K", "n"]],
        [{ mode: "ws", hasWs: false }, "Workspace", ["n"]],
        [{ mode: "tab" }, "Tab", ["r", "x", "J K", "m", "n"]],
        [{ mode: "hold" }, "Moving a tab", ["j k", "h l", "Enter", "Esc"]],
        [{ mode: "typing" }, "Typing a name", []],
        [{ mode: "confirm" }, "Asking", ["y", "n"]],
      ];
      for (const [s, title, keys] of table)
        expect(footerKeys(switcherFooter(s))).toStrictEqual([[title, keys]]);
    });

    it("出すキーは、どれもその状態の判定が受ける", () => {
      const judges: [SwitcherState, (e: KeyLike) => unknown][] = [
        [{ mode: "ws", hasWs: true }, switcherKey],
        [{ mode: "tab" }, switcherKey],
        [{ mode: "hold" }, holdKey],
        [{ mode: "confirm" }, confirmKey],
      ];
      for (const [s, judge] of judges)
        for (const p of footerProbes(switcherFooter(s)))
          expect(judge(press(p)), `${s.mode}: ${p}`).not.toBeNull();
    });
  });

  describe("`?` の一覧の表（place_keys.ts の switcher・switcherTabs）", () => {
    const table = (["switcher", "switcherTabs"] as const).flatMap((place) =>
      placeKeys()[place].rows.flatMap((r) => r.probes),
    );

    it("表のキーは、どれも判定が受ける。判定が受ける字は、どれも表にある", () => {
      for (const p of table) expect(switcherKey(press(p)), p).not.toBeNull();
      for (const k of "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ?")
        if (switcherKey(press(k)) !== null) expect(table).toContain(k);
    });

    it("表の操作は、どこでも同じキーと、行の右に出ている番号を除き、どちらかの列の Key footer に出る", () => {
      const shown = [
        ...footerProbes(switcherFooter({ mode: "ws", hasWs: true })),
        ...footerProbes(switcherFooter({ mode: "tab" })),
      ];
      const own = table.filter(
        (p) => !COMMON_KEYS.has(p) && !/^[1-9]$/.test(p),
      );
      expect(new Set(shown)).toStrictEqual(new Set(own));
    });
  });
}
