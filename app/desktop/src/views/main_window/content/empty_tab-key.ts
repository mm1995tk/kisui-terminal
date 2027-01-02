// 空のタブの画面（empty.tsx の EmptyTab）のキー。画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。
import { WHAT_KEYS } from "../../../features/serve_panes/pane_map.ts";
import type { KeyLike } from "../../../features/commands/gui_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import {
  pickerKey,
  type PickerKey,
} from "../../../features/sessions/machine_list.ts";
import type { NewPaneKind } from "../../../features/workspaces/empty_tabs.ts";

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
 * 空のタブの画面のキー。kinds にある種類の字だけを受ける。選ぶ・決める・`?` は、一覧から 1 つ選ぶ Dialog と同じ（machine_list.ts の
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

/** マシンの一覧（machine_list.tsx）のキーが表す動き。 */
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
  const { expect, it } = import.meta.vitest;
  const { placeKeys } =
    await import("../../../features/commands/place_keys.ts");
  const { composing, press, presses } =
    await import("../../../../tests/support/keys.ts");

  const ALL: NewPaneKind[] = ["terminal", "browser", "incognito", "db"];

  it("空のタブの画面のキー：種類の字で作り、選んで決め、Tab でマシンを替え、x で閉じる", () => {
    const table: [string, EmptyTabKey][] = [
      ["t", { kind: "make", what: "terminal" }],
      ["b", { kind: "make", what: "browser" }],
      ["B", { kind: "make", what: "incognito" }],
      ["d", { kind: "make", what: "db" }],
      ["j", { kind: "move", to: "next" }],
      ["ArrowUp", { kind: "move", to: "prev" }],
      ["G", { kind: "move", to: "last" }],
      ["Enter", { kind: "choose" }],
      ["Tab", { kind: "machine", to: "next" }],
      ["Shift+Tab", { kind: "machine", to: "prev" }],
      ["x", { kind: "close" }],
      ["?", { kind: "help" }],
    ];
    for (const [k, want] of table)
      expect(emptyTabKey(press(k), ALL), k).toStrictEqual(want);
  });

  it("無い種類の字・修飾キーを重ねたもの・変換中のキー・空のタブを作ったまま押し続けた Enter は受けない", () => {
    for (const [k, e] of presses("b B"))
      expect(emptyTabKey(e, ["terminal", "db"]), k).toBeNull();
    for (const [k, e] of presses("Ctrl+t Cmd+x Alt+Tab Ctrl+d"))
      expect(emptyTabKey(e, ALL), k).toBeNull();
    for (const k of ["t", "Enter"])
      for (const e of composing(k)) expect(emptyTabKey(e, ALL), k).toBeNull();
    expect(emptyTabKey(press("Enter", { repeat: true }), ALL)).toBeNull();
  });

  it("`?` の一覧の表のキーは、どれも判定が受ける。判定が受ける字は、どれも表にある", () => {
    const table = placeKeys().emptyTab.rows.flatMap((r) => r.probes);
    for (const p of table) expect(emptyTabKey(press(p), ALL), p).not.toBeNull();
    for (const k of "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ?")
      if (emptyTabKey(press(k), ALL) !== null) expect(table).toContain(k);
  });

  it("マシンの一覧は、j k・矢印で選び、Enter で決め、Esc で閉じる。ほかは受けない", () => {
    const table: [string, MachineListKey][] = [
      ["j ArrowDown", { kind: "move", to: "next" }],
      ["k ArrowUp", { kind: "move", to: "prev" }],
      ["Enter", { kind: "choose" }],
      ["Escape", { kind: "close" }],
    ];
    for (const [keys, want] of table)
      for (const [k, e] of presses(keys))
        expect(machineListKey(e), k).toStrictEqual(want);
    for (const [k, e] of presses("t Ctrl+j"))
      expect(machineListKey(e), k).toBeNull();
    for (const e of composing("Enter")) expect(machineListKey(e)).toBeNull();
  });
}
