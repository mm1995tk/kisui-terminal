// Workspace switcher（リーダーの `w`・`t`。createSwitcher.ts）の中のキー。
// 画面の仕組み（Solid）に依らないので、node --test で確かめる。決まりは docs/key-design.md。

import { confirmFooter } from "../../../modules/commands/confirmFooter.ts";
import { isComposingKey } from "../../../../features/commands/ime.ts";
import type { KeyLike } from "../../../../features/commands/guiKeys.ts";
import {
  listStep,
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../../features/commands/placeKeys.ts";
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
  /** キーが効く列を移る（左がワークスペース、右がそのタブ）。ws はワークスペースの一覧を出し、tab は一覧を閉じる */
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
  /** 選んでいるタブをつかむ（タブの列だけ。別のワークスペースへ移すために、つかんでいる間のキーに替わる。switcherHold.ts） */
  | { kind: "hold" }
  /** キーが効く列の、上から n 番目の行を開く（1〜9。その行が無ければ何もしない） */
  | { kind: "number"; n: number }
  /** キーの一覧を出す（`?`） */
  | { kind: "help" }
  /** やめる（Esc） */
  | { kind: "cancel" };

/**
 * 中のキー（打った文字で絞り込む入力欄は無いので、字をそのまま使える）。
 * マシンを選ぶ Dialog と同じ動かし方（j k・矢印・g G・Home End・Ctrl+J / Ctrl+K・Enter）に、ワークスペースの一覧を出す・閉じる（h l・矢印の左右。キーの効く列も移る）と、並べ替え（J K）と、ワークスペースを作る・名前を変える・閉じる（n r x）と、タブを作る（N）と、番号（1〜9。その行を開く）を足した。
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
  /** タブの列にキーがあり、タブを選んでいる。wsShown は、ワークスペースの一覧を出しているか */
  | { mode: "tab"; wsShown: boolean }
  /** ワークスペースの列にキーがある。hasWs は、選んでいるワークスペースがあるか、hasTabs は、それにタブがあるか */
  | { mode: "ws"; hasWs: boolean; hasTabs: boolean };

/**
 * Key footer（共通フッタ）に出す、今効く操作。サイドバーの幅に収めるので、いつも 1 行（見出しは、何に効くか）。
 * どこでも同じ意味のキー（j k h l・矢印・Enter・Esc・`?`）は出さない。意味が変わる間（タブをつかんでいる間）と、
 * ワークスペースの一覧を出す h・閉じる l だけ出す（出せること・閉じられることが、画面から分からないため）。番号は、行の右に出ている。
 * ふだんの操作のキーと probes は `?` の一覧の表（placeKeys.ts の switcher・switcherTabs）から引く（placeItem）。
 * switcherKey.test.ts が、出す操作をその状態の判定が受けることと、表の操作がどれも、どこかの状態で Key footer に出ることを確かめる。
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
      return tabRows(s.wsShown);
    case "ws":
      return wsRows(s.hasWs, s.hasTabs);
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
function tabRows(wsShown: boolean): FooterRow[] {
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
        wsShown
          ? placeItem("switcherTabs", "l / →", T("switcher.keys.hideWs"), ["l"])
          : placeItem("switcherTabs", "h / ←", T("switcher.keys.toWs"), ["h"]),
      ],
    },
  ];
}

/** ワークスペースの列（選んでいるワークスペースへの操作と、ワークスペースを作る操作）。項目は `?` の一覧の表 switcher から引く。 */
function wsRows(hasWs: boolean, hasTabs: boolean): FooterRow[] {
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
        ...(hasTabs
          ? [placeItem("switcher", "l / →", T("switcher.keys.toTabs"), ["l"])]
          : []),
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
