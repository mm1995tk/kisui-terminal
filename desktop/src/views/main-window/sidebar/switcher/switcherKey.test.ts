import { describe, expect, it } from "vitest";

import { confirmKey } from "#ui-kit/components/confirm/confirmKey.ts";
import type { KeyLike } from "../../../../features/commands/guiKeys.ts";
import {
  COMMON_KEYS,
  placeKeys,
  type FooterRow,
} from "../../../../features/commands/placeKeys.ts";
import {
  holdKey,
  numberAt,
  switcherFooter,
  switcherKey,
  type SwitcherState,
} from "./switcherKey.ts";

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
      expect(switcherKey(key(k))).toStrictEqual({ kind: "move", to: "first" });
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
    expect(shown(switcherFooter({ mode: "ws", hasWs: false }))).toStrictEqual([
      ["Workspace", ["n"]],
    ]);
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
