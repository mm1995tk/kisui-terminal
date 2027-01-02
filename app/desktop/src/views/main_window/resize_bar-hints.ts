// Resize bar（resize_bar.tsx。#706）に出す中身の決まり。DOM を使わない。
import { T } from "../../i18n/index.ts";
import type { KeyHint } from "#support/ui/components/key_guide/key_guide.tsx";
import type { ResizeScope } from "./pane_resize.ts";

/** Resize bar の中身を決める、リサイズモードの今の状態。 */
export interface ResizeBarState {
  scope: ResizeScope;
  /** panes：Tab で回れる境目が 2 つ以上あるか */
  canPick: boolean;
  /** panes：境目ではなく、浮かせた Pane の大きさを変えるか */
  float: boolean;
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
  return {
    title: T("resizeBar.title.panes"),
    what: T(s.float ? "resizeBar.what.float" : "resizeBar.what.panes"),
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const keys = (s: ResizeBarState) =>
    resizeBarContent(s).hints.map((h) => h.keys.join(" "));

  describe("resizeBarContent（Resize bar の今効くキー。#706）", () => {
    const panes: ResizeBarState = {
      scope: "panes",
      canPick: false,
      float: false,
      picked: false,
      tabsShown: false,
    };

    it("タブのリサイズモード：境目が 1 つなら Tab を、選ぶまでは = を出さない", () => {
      expect(keys(panes)).toStrictEqual(["h j k l", "Esc"]);
      expect(keys({ ...panes, canPick: true })).toStrictEqual([
        "h j k l",
        "Tab",
        "Esc",
      ]);
      expect(keys({ ...panes, canPick: true, picked: true })).toStrictEqual([
        "h j k l",
        "Tab",
        "=",
        "Esc",
      ]);
    });

    it("Sidebar resize：段に分けていなければ j k を出さない", () => {
      const s: ResizeBarState = { ...panes, scope: "sidebar" };
      expect(keys(s)).toStrictEqual(["h l", "=", "Esc"]);
      expect(keys({ ...s, tabsShown: true })).toStrictEqual([
        "h l",
        "j k",
        "=",
        "Esc",
      ]);
    });

    it("見出しは、どの境目を動かしているかで変わる", () => {
      const titles = (["panes", "sidebar"] as const).map(
        (scope) => resizeBarContent({ ...panes, scope }).title,
      );
      expect(titles).toStrictEqual(["Resize mode", "Sidebar resize"]);
    });
  });
}
