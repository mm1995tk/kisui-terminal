// 空のタブの画面（EmptyTab.tsx）のキー。画面の仕組み（Solid）に依らないので、node --test で確かめる。決まりは docs/key-design.md。
import { WHAT_KEYS } from "#apps/terminal/features/paneMap.ts";
import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import { isComposingKey } from "../../../features/commands/ime.ts";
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
