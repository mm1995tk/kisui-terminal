// Resize bar（ResizeBar.tsx。#706）に出す中身の決まり。DOM を使わないので node --test で確かめられる。
import { T } from "../../i18n/index.ts";
import type { KeyHint } from "../components/KeyHints.tsx";
import type { ResizeScope } from "./paneResize.ts";

/** Resize bar の中身を決める、リサイズモードの今の状態。 */
export interface ResizeBarState {
  scope: ResizeScope;
  /** panes：Tab で回れる境目が 2 つ以上あるか */
  canPick: boolean;
  /** panes：Tab で境目を選んだあとか（選ぶまでは = が効かない） */
  picked: boolean;
  /** sidebar：タブの段とその下の欄の境目が出ているか（j k が効くか） */
  tabsShown: boolean;
}

/** Resize bar の見出し・動かしている境目の説明・今効くキー。 */
export function resizeBarContent(s: ResizeBarState): {
  title: string;
  what: string;
  hints: KeyHint[];
} {
  const reset = { keys: ["="], label: T("resizeBar.keys.reset") };
  const exit = { keys: ["Esc"], label: T("resizeBar.keys.exit") };
  if (s.scope === "sidebar")
    return {
      title: T("resizeBar.title.sidebar"),
      what: T("resizeBar.what.sidebar"),
      hints: [
        { keys: ["h", "l"], label: T("resizeBar.keys.width") },
        ...(s.tabsShown
          ? [{ keys: ["j", "k"], label: T("resizeBar.keys.tabsHeight") }]
          : []),
        reset,
        exit,
      ],
    };
  if (s.scope === "tree")
    return {
      title: T("resizeBar.title.tree"),
      what: T("resizeBar.what.tree"),
      hints: [
        { keys: ["j", "k"], label: T("resizeBar.keys.move") },
        reset,
        exit,
      ],
    };
  return {
    title: T("resizeBar.title.panes"),
    what: T("resizeBar.what.panes"),
    hints: [
      { keys: ["h", "j", "k", "l"], label: T("resizeBar.keys.move") },
      ...(s.canPick
        ? [{ keys: ["Tab"], label: T("resizeBar.keys.next") }]
        : []),
      ...(s.picked ? [reset] : []),
      exit,
    ],
  };
}
