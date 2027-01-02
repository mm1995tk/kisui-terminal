// 空のタブの画面（EmptyTab.tsx）のキー。画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。
import { WHAT_KEYS } from "../../../features/serve-panes/paneMap.ts";
import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
import {
  pickerKey,
  type PickerKey,
} from "../../../features/sessions/machineList.ts";
import type { NewPaneKind } from "../../../features/workspaces/emptyTabs.ts";

/** 空のタブの画面のキーが表す動き。 */
export type EmptyTabKey =
  /** 選んでいる種類を動かす・選んでいる種類に決める・キーの一覧を出す */
  | PickerKey
  /** その種類の Pane を作る（種類の字） */
  | { kind: "make"; what: NewPaneKind }
  /** 次・前のマシンに替える（Tab・Shift+Tab） */
  | { kind: "machine"; to: "next" | "prev" }
  /** このタブを閉じる */
  | { kind: "close" };

/**
 * 空のタブの画面のキー。kinds にある種類の字だけを受ける。選ぶ・決める・`?` は、一覧から 1 つ選ぶ Dialog と同じ（machineList.ts の
 * pickerKey）。押したままのリピートの Enter では決めない（空のタブを作った Enter を押したままにして、Pane まで作らないように）。
 */
export function emptyTabKey(
  e: KeyLike,
  kinds: readonly NewPaneKind[],
): EmptyTabKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter" && e.repeat) return null;
  const pick = pickerKey(e);
  if (pick) return pick;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.key === "Tab")
    return { kind: "machine", to: e.shiftKey ? "prev" : "next" };
  if (e.key === "x") return { kind: "close" };
  const what = kinds.find((k) => WHAT_KEYS[k] === e.key);
  return what ? { kind: "make", what } : null;
}

/** マシンの一覧（MachineList.tsx）のキーが表す動き。 */
export type MachineListKey =
  | { kind: "move"; to: "next" | "prev" }
  /** 選んでいるマシンに決めて、一覧を閉じる */
  | { kind: "choose" }
  /** 替えずに、一覧を閉じる */
  | { kind: "close" };

/** マシンの一覧のキー（j k・↓ ↑・Enter・Esc）。変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない。 */
export function machineListKey(e: KeyLike): MachineListKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return { kind: "move", to: "next" };
    case "k":
    case "ArrowUp":
      return { kind: "move", to: "prev" };
    case "Enter":
      return { kind: "choose" };
    case "Escape":
      return { kind: "close" };
  }
  return null;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { placeKeys } = await import("../../../features/commands/placeKeys.ts");

  const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    ...mods,
  });
  const ALL: NewPaneKind[] = ["terminal", "browser", "incognito", "db"];

  describe("空のタブの画面のキー", () => {
    it("種類の字で、その種類の Pane を作る。無い種類の字は受けない", () => {
      expect(emptyTabKey(key("t"), ALL)).toStrictEqual({
        kind: "make",
        what: "terminal",
      });
      expect(emptyTabKey(key("b"), ALL)).toStrictEqual({
        kind: "make",
        what: "browser",
      });
      expect(emptyTabKey(key("B", { shiftKey: true }), ALL)).toStrictEqual({
        kind: "make",
        what: "incognito",
      });
      expect(emptyTabKey(key("d"), ALL)).toStrictEqual({
        kind: "make",
        what: "db",
      });
      for (const k of ["b", "B"])
        expect(emptyTabKey(key(k), ["terminal", "db"]), k).toBeNull();
    });

    it("j k g G と矢印で選び、Enter で決める。空のタブを作った Enter を押したままでも、決めない", () => {
      expect(emptyTabKey(key("j"), ALL)).toStrictEqual({
        kind: "move",
        to: "next",
      });
      expect(emptyTabKey(key("ArrowUp"), ALL)).toStrictEqual({
        kind: "move",
        to: "prev",
      });
      expect(emptyTabKey(key("G"), ALL)).toStrictEqual({
        kind: "move",
        to: "last",
      });
      expect(emptyTabKey(key("Enter"), ALL)).toStrictEqual({ kind: "choose" });
      expect(emptyTabKey(key("Enter", { repeat: true }), ALL)).toBeNull();
    });

    it("Tab・Shift+Tab でマシンを替え、x で閉じ、? で一覧を出す", () => {
      expect(emptyTabKey(key("Tab"), ALL)).toStrictEqual({
        kind: "machine",
        to: "next",
      });
      expect(emptyTabKey(key("Tab", { shiftKey: true }), ALL)).toStrictEqual({
        kind: "machine",
        to: "prev",
      });
      expect(emptyTabKey(key("x"), ALL)).toStrictEqual({ kind: "close" });
      expect(emptyTabKey(key("?", { shiftKey: true }), ALL)).toStrictEqual({
        kind: "help",
      });
    });

    it("変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない", () => {
      expect(emptyTabKey(key("t", { isComposing: true }), ALL)).toBeNull();
      expect(emptyTabKey(key("Enter", { keyCode: 229 }), ALL)).toBeNull();
      for (const mod of ["ctrlKey", "metaKey", "altKey"] as const)
        for (const k of ["t", "x", "Tab"])
          expect(emptyTabKey(key(k, { [mod]: true }), ALL), k).toBeNull();
    });

    it("`?` の一覧の表のキーは、どれも判定が受ける。判定が受ける字は、どれも表にある", () => {
      const rows = placeKeys().emptyTab.rows;
      for (const r of rows)
        for (const p of r.probes)
          expect(emptyTabKey(key(p), ALL), `${r.keys}: ${p}`).not.toBeNull();
      const listed = new Set(rows.flatMap((r) => r.probes));
      for (const k of "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ?")
        if (emptyTabKey(key(k), ALL) !== null)
          expect(listed.has(k), k).toBeTruthy();
    });
  });

  describe("マシンの一覧のキー", () => {
    it("j k・矢印で選び、Enter で決め、Esc で閉じる。ほかは受けない", () => {
      expect(machineListKey(key("j"))).toStrictEqual({
        kind: "move",
        to: "next",
      });
      expect(machineListKey(key("ArrowUp"))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
      expect(machineListKey(key("Enter"))).toStrictEqual({ kind: "choose" });
      expect(machineListKey(key("Escape"))).toStrictEqual({ kind: "close" });
      expect(machineListKey(key("t"))).toBeNull();
      expect(machineListKey(key("Enter", { keyCode: 229 }))).toBeNull();
      expect(machineListKey(key("j", { ctrlKey: true }))).toBeNull();
    });
  });
}
