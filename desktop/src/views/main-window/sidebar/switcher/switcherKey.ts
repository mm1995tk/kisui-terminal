// Workspace switcher（リーダーの `w`・`t`。createSwitcher.ts）の中のキー。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import { confirmFooter } from "../../../modules/commands/confirmFooter.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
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
 * ふだんの操作のキーと probes は `?` の一覧の表（placeKeys.ts の switcher・switcherTabs）から引く（placeItem）。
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
    await import("#ui-kit/components/confirm/confirmKey.ts");
  const { COMMON_KEYS, placeKeys } =
    await import("../../../../features/commands/placeKeys.ts");

  const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    ...mods,
  });

  describe("Workspace switcher のキー", () => {
    it("j k と矢印と Ctrl+J / Ctrl+K で、選ぶ行を動かす", () => {
      for (const k of ["j", "ArrowDown"])
        expect(switcherKey(key(k))).toStrictEqual({ kind: "move", to: "next" });
      for (const k of ["k", "ArrowUp"])
        expect(switcherKey(key(k))).toStrictEqual({ kind: "move", to: "prev" });
      expect(switcherKey(key("j", { ctrlKey: true }))).toStrictEqual({
        kind: "move",
        to: "next",
      });
      expect(switcherKey(key("k", { ctrlKey: true }))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
    });

    it("g G・Home End で、端の行へ", () => {
      for (const k of ["g", "Home"])
        expect(switcherKey(key(k))).toStrictEqual({
          kind: "move",
          to: "first",
        });
      for (const k of ["G", "End"])
        expect(switcherKey(key(k))).toStrictEqual({ kind: "move", to: "last" });
    });

    it("h l と矢印の左右で、キーが効く列を移る", () => {
      for (const k of ["h", "ArrowLeft"])
        expect(switcherKey(key(k))).toStrictEqual({ kind: "col", to: "ws" });
      for (const k of ["l", "ArrowRight"])
        expect(switcherKey(key(k))).toStrictEqual({ kind: "col", to: "tab" });
      expect(switcherKey(key("h", { ctrlKey: true }))).toBeNull();
      expect(switcherKey(key("l", { metaKey: true }))).toBeNull();
      expect(switcherKey(key("l", { altKey: true }))).toBeNull();
      expect(switcherKey(key("h", { isComposing: true }))).toBeNull();
      expect(switcherKey(key("l", { keyCode: 229 }))).toBeNull();
    });

    it("Enter で開き、Esc でやめる。Tab は受けない", () => {
      expect(switcherKey(key("Enter"))).toStrictEqual({ kind: "go" });
      expect(switcherKey(key("Escape"))).toStrictEqual({ kind: "cancel" });
      expect(switcherKey(key("Escape", { isComposing: true }))).toBeNull();
      expect(switcherKey(key("Tab"))).toBeNull();
    });

    it("1〜9 で、その番号の行を開く。0 と、修飾キーを重ねたもの・変換中は受けない", () => {
      expect(switcherKey(key("1"))).toStrictEqual({ kind: "number", n: 1 });
      expect(switcherKey(key("9"))).toStrictEqual({ kind: "number", n: 9 });
      expect(switcherKey(key("0"))).toBeNull();
      expect(switcherKey(key("1", { metaKey: true }))).toBeNull();
      expect(switcherKey(key("1", { isComposing: true }))).toBeNull();
    });

    it("番号は、上から 9 行目までに付く", () => {
      expect(numberAt(0)).toBe(1);
      expect(numberAt(8)).toBe(9);
      expect(numberAt(9)).toBeUndefined();
    });

    it("n は作り、r は名前を変え、x は閉じる", () => {
      expect(switcherKey(key("n"))).toStrictEqual({ kind: "new" });
      expect(switcherKey(key("r"))).toStrictEqual({ kind: "rename" });
      expect(switcherKey(key("x"))).toStrictEqual({ kind: "close" });
      expect(switcherKey(key("x", { ctrlKey: true }))).toBeNull();
      expect(switcherKey(key("n", { metaKey: true }))).toBeNull();
    });

    it("N（Shift+n）は、どちらの列でも空のタブを作る。Cmd・Ctrl・Alt を重ねたものと変換中のキーは受けない", () => {
      expect(switcherKey(key("N", { shiftKey: true }))).toStrictEqual({
        kind: "newTab",
      });
      expect(switcherKey(key("N", { metaKey: true }))).toBeNull();
      expect(switcherKey(key("N", { ctrlKey: true }))).toBeNull();
      expect(switcherKey(key("N", { isComposing: true }))).toBeNull();
      expect(switcherKey(key("N", { keyCode: 229 }))).toBeNull();
    });

    it("J K（Shift+j・Shift+k）は並べ替える", () => {
      expect(switcherKey(key("J", { shiftKey: true }))).toStrictEqual({
        kind: "reorder",
        dir: "down",
      });
      expect(switcherKey(key("K", { shiftKey: true }))).toStrictEqual({
        kind: "reorder",
        dir: "up",
      });
    });

    it("絞り込みの字は受けず、Alt・Cmd を重ねたものと変換中のキーは受けない", () => {
      expect(switcherKey(key("a"))).toBeNull();
      expect(switcherKey(key("q"))).toBeNull();
      expect(switcherKey(key("x", { altKey: true }))).toBeNull();
      expect(switcherKey(key("j", { metaKey: true }))).toBeNull();
      expect(switcherKey(key("Enter", { shiftKey: true }))).toBeNull();
      expect(switcherKey(key("j", { isComposing: true }))).toBeNull();
      // 変換を確定する Enter（compositionend のあとに keyCode 229 で来る）で移らない
      expect(switcherKey(key("Enter", { keyCode: 229 }))).toBeNull();
      expect(switcherKey(key("Process", { keyCode: 229 }))).toBeNull();
    });
  });

  describe("Key footer（共通フッタ）の今効く操作（#487）", () => {
    const states: SwitcherState[] = [
      { mode: "hold" },
      { mode: "typing" },
      { mode: "confirm" },
      { mode: "tab" },
      { mode: "ws", hasWs: true },
      { mode: "ws", hasWs: false },
    ];
    /** その状態でキーを受ける判定 */
    const judge = (s: SwitcherState) => (k: KeyLike) => {
      switch (s.mode) {
        case "hold":
          return holdKey(k);
        case "typing":
          // 字は入力欄に入る（Key footer に操作を出さない）
          return null;
        case "confirm":
          return confirmKey(k);
        default:
          return switcherKey(k);
      }
    };
    const shown = (rows: FooterRow[]) =>
      rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

    it("Key footer に出す操作は、どの状態でも、その状態の判定が受ける（案内と受けるキーがずれない）", () => {
      for (const s of states)
        for (const r of switcherFooter(s))
          for (const i of r.items) {
            expect(i.probes.length > 0, `${s.mode}: ${i.keys}`).toBeTruthy();
            for (const p of i.probes)
              expect(
                judge(s)(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
                `${s.mode}: ${i.keys} ${p}`,
              ).not.toBeNull();
          }
    });

    it("`?` の一覧の表の操作は、どれも、ワークスペースの列かタブの列の Key footer に出る（`?` を開かなくても分かる）。どこでも同じキーと、行の右に出ている番号は除く", () => {
      const onFooter = new Set(
        (
          [{ mode: "tab" }, { mode: "ws", hasWs: true }] as SwitcherState[]
        ).flatMap((s) =>
          switcherFooter(s).flatMap((r) => r.items.flatMap((i) => i.probes)),
        ),
      );
      for (const place of ["switcher", "switcherTabs"] as const)
        for (const r of placeKeys()[place].rows)
          for (const p of r.probes)
            if (!COMMON_KEYS.has(p) && !/^[1-9]$/.test(p))
              expect(onFooter.has(p), `${place}: ${p}`).toBeTruthy();
    });

    it("ふだんは、どこでも同じキー（Enter・Esc・h j k l・矢印・`?`）を出さない（意味が変わる、つかんでいる間を除く）", () => {
      for (const s of states.filter((s) => s.mode !== "hold"))
        for (const r of switcherFooter(s))
          for (const i of r.items)
            for (const p of i.probes)
              expect(!COMMON_KEYS.has(p), `${s.mode}: ${p}`).toBeTruthy();
    });

    it("ワークスペースの列：1 行。ワークスペースが無ければ作る操作だけ", () => {
      expect(shown(switcherFooter({ mode: "ws", hasWs: true }))).toStrictEqual([
        ["Workspace", ["N", "r", "x", "J K", "n"]],
      ]);
      expect(shown(switcherFooter({ mode: "ws", hasWs: false }))).toStrictEqual(
        [["Workspace", ["n"]]],
      );
    });

    it("タブの列：1 行", () => {
      expect(shown(switcherFooter({ mode: "tab" }))).toStrictEqual([
        ["Tab", ["r", "x", "J K", "m", "n"]],
      ]);
    });

    it("つかんでいる間は、意味が変わるので j k・h l・Enter・Esc を出す（`?` は出さない）", () => {
      expect(shown(switcherFooter({ mode: "hold" }))).toStrictEqual([
        ["Moving a tab", ["j k", "h l", "Enter", "Esc"]],
      ]);
      expect(holdKey(key("?", { shiftKey: true }))).toBeNull();
    });

    it("名前を打っている間は見出しだけ", () => {
      expect(shown(switcherFooter({ mode: "typing" }))).toStrictEqual([
        ["Typing a name", []],
      ]);
    });

    it("どの状態でも、少なくとも 1 行を出す（Key footer は出たり消えたりしない）", () => {
      for (const s of states)
        expect(switcherFooter(s).length > 0, s.mode).toBeTruthy();
    });
  });

  describe("`?` の一覧の表（placeKeys.ts の switcher・switcherTabs）", () => {
    it("`?` で、キーの一覧を出す（Ctrl・Cmd・Alt を重ねたものと変換中は受けない）", () => {
      expect(switcherKey(key("?", { shiftKey: true }))).toStrictEqual({
        kind: "help",
      });
      expect(switcherKey(key("?", { ctrlKey: true }))).toBeNull();
      expect(switcherKey(key("?", { isComposing: true }))).toBeNull();
    });

    it("表のキーは、どれも判定が受ける", () => {
      for (const place of ["switcher", "switcherTabs"] as const)
        for (const r of placeKeys()[place].rows)
          for (const p of r.probes)
            expect(
              switcherKey(key(p)),
              `${place} ${r.keys}: ${p}`,
            ).not.toBeNull();
    });

    it("判定が受ける字のキーは、どちらかの列の表にある（表から漏れた操作が無い）", () => {
      const listed = new Set(
        (["switcher", "switcherTabs"] as const).flatMap((place) =>
          placeKeys()[place].rows.flatMap((r) => r.probes),
        ),
      );
      for (const k of "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ?")
        if (switcherKey(key(k)) !== null) expect(listed.has(k), k).toBeTruthy();
    });
  });

  describe("タブをつかむ（m）", () => {
    it("m は、つかむ（Cmd・Ctrl・Alt を重ねたものと変換中は受けない）", () => {
      expect(switcherKey(key("m"))).toStrictEqual({ kind: "hold" });
      expect(switcherKey(key("m", { ctrlKey: true }))).toBeNull();
      expect(switcherKey(key("m", { metaKey: true }))).toBeNull();
      expect(switcherKey(key("m", { isComposing: true }))).toBeNull();
    });
  });

  describe("タブをつかんでいる間のキー", () => {
    it("j k・矢印・Ctrl+J / Ctrl+K で動かす", () => {
      for (const k of ["j", "ArrowDown"])
        expect(holdKey(key(k))).toStrictEqual({ kind: "move", to: "next" });
      for (const k of ["k", "ArrowUp"])
        expect(holdKey(key(k))).toStrictEqual({ kind: "move", to: "prev" });
      expect(holdKey(key("j", { ctrlKey: true }))).toStrictEqual({
        kind: "move",
        to: "next",
      });
      expect(holdKey(key("k", { ctrlKey: true }))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
    });

    it("h l と矢印の左右で、列を移る", () => {
      for (const k of ["h", "ArrowLeft"])
        expect(holdKey(key(k))).toStrictEqual({ kind: "col", to: "ws" });
      for (const k of ["l", "ArrowRight"])
        expect(holdKey(key(k))).toStrictEqual({ kind: "col", to: "tab" });
    });

    it("Enter と m で落とし、Esc でやめる", () => {
      expect(holdKey(key("Enter"))).toStrictEqual({ kind: "drop" });
      expect(holdKey(key("m"))).toStrictEqual({ kind: "drop" });
      expect(holdKey(key("Escape"))).toStrictEqual({ kind: "cancel" });
      expect(holdKey(key("Enter", { shiftKey: true }))).toBeNull();
    });

    it("ほかのキーは受けない（並べ替え・作る・名前を変える・閉じる・Tab）", () => {
      for (const k of ["J", "K", "n", "N", "r", "x", "y", "Tab", "1"])
        expect(holdKey(key(k)), k).toBeNull();
    });

    it("Cmd・Alt を重ねたものと、変換中のキーは受けない", () => {
      expect(holdKey(key("j", { metaKey: true }))).toBeNull();
      expect(holdKey(key("h", { altKey: true }))).toBeNull();
      expect(holdKey(key("Escape", { ctrlKey: true }))).toBeNull();
      expect(holdKey(key("Escape", { isComposing: true }))).toBeNull();
      expect(holdKey(key("Enter", { keyCode: 229 }))).toBeNull();
      expect(holdKey(key("j", { isComposing: true }))).toBeNull();
    });
  });
}
