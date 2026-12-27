// リサイズモード（Cmd+R / Ctrl+Shift+R。#526）のキーの決まり。Main Window（ui/main-window/panes.ts・paneResize.ts）と、
// Detached Window（Detached Window の画面の page.tsx。#614）の両方が使う。キーは TUI の ui/tui/resize.go と同じ。
// DOM には触らない（node --test で確かめられる）。

import { shortcutCommand } from "#gui/features/commands/commands.ts";
import type { KeyLike } from "#gui/features/commands/guiKeys.ts";
import { isComposingKey } from "#gui/features/commands/ime.ts";
import type { Direction } from "#base/panes/tree.ts";

/** リサイズモードのキーの動き。 */
export type ResizeAction =
  | { kind: "nudge"; axis: "x" | "y"; sign: 1 | -1 } // 選んでいる Pane border を動かす。x は右・y は下が正
  | { kind: "select"; step: 1 | -1 } // 動かす Pane border を次・前へ替える（Tab・Shift+Tab）
  | { kind: "reset" }
  | { kind: "exit" }
  | { kind: "none" };

/** KeyboardEvent を TUI のキーの名前にする（ui/tui の ResizeKey が受ける形）。リサイズモードで使わない組み合わせは null。 */
export function resizeKeyName(e: KeyLike, mac = false): string | null {
  // かな漢字変換のキーは受けない（変換のための Enter・Esc で、リサイズモードを決めたり出たりしない）
  if (isComposingKey(e)) return null;
  // 入る・出るキー：コマンドの表の pane.resize の Shortcut（Mac は Cmd+R、それ以外は Ctrl+Shift+R）。Alt+R は端末（shj）に渡すので取らない
  if (shortcutCommand(e, mac)?.id === "pane.resize") return "mod+r";
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "ArrowLeft":
      return "left";
    case "ArrowRight":
      return "right";
    case "ArrowUp":
      return "up";
    case "ArrowDown":
      return "down";
    case "Escape":
      return "esc";
    case "Enter":
      return "enter";
    case "Tab":
      return e.shiftKey ? "shift+tab" : "tab";
  }
  return e.key.length === 1 ? e.key : null;
}

/** リサイズモードの h・j・k・l（nudge の軸と符号）が指す向き。 */
export function directionOf(axis: "x" | "y", sign: 1 | -1): Direction {
  if (axis === "x") return sign === 1 ? "right" : "left";
  return sign === 1 ? "down" : "up";
}

/**
 * Tab（step 1）・Shift+Tab（step -1）で次に選ぶ境目。order は回る順（先頭はサイドバー = null）、cur は今選んでいる境目。
 * Tab で選ぶ前（fromFocus。フォーカスしているペインの境目を動かしている間）は、どちら向きでも先頭（サイドバーの幅）を選ぶ。
 */
export function nextBorder(
  order: readonly (string | null)[],
  cur: string | null,
  step: number,
  fromFocus: boolean,
): string | null {
  if (fromFocus) return order[0] ?? null;
  const i = Math.max(0, order.indexOf(cur));
  return order[(i + step + order.length) % order.length];
}

/** リサイズモードで key（resizeKeyName の名前）を押したときの動き。 */
export function resizeAction(key: string): ResizeAction {
  switch (key) {
    case "left":
    case "h":
      return { kind: "nudge", axis: "x", sign: -1 };
    case "right":
    case "l":
      return { kind: "nudge", axis: "x", sign: 1 };
    case "up":
    case "k":
      return { kind: "nudge", axis: "y", sign: -1 };
    case "down":
    case "j":
      return { kind: "nudge", axis: "y", sign: 1 };
    case "tab":
      return { kind: "select", step: 1 };
    case "shift+tab":
      return { kind: "select", step: -1 };
    case "=":
      return { kind: "reset" };
    case "esc":
    case "enter":
    case "q":
    case "mod+r":
      return { kind: "exit" };
  }
  return { kind: "none" };
}
