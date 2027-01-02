// 今出しているタブの種類（種類の違うペインを並べたタブでは、キーを向けているペインの種類）の決め方。リーダーの `a` で開く App の Dialog は、これで決まる。
// コマンドと画面は、run.ts の shownTabKind を通して、ここを呼ぶ。
// どの種類に Dialog があるかを持つのは、App の登録表（registry/views.tsx）。
// DOM には触らない。

import type { PageRef, TabRef } from "../workspaces/model.ts";

/** タブの種類。empty は、まだ Pane の無い空のタブ。 */
export type TabKind = "terminal" | PageRef["kind"];

/** 出している中身 shown（workspaces/controller.ts の shownContent）の、タブの種類。何も出していなければ undefined。 */
export const tabKindOf = (shown: TabRef | undefined): TabKind | undefined =>
  shown?.kind === "term" ? "terminal" : shown?.kind;

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("tabKindOf（出している中身の、タブの種類）", () => {
    it("ターミナルのタブは terminal", () => {
      expect(
        tabKindOf({ kind: "term", target: "pc", ws: "w1", title: "" }),
      ).toBe("terminal");
    });

    it("ページのタブは、そのページの種類", () => {
      expect(tabKindOf({ kind: "browser", id: "b1" })).toBe("browser");
      expect(
        tabKindOf({ kind: "db", id: "d1", target: "pc", connection: "main" }),
      ).toBe("db");
      expect(tabKindOf({ kind: "empty", id: "e1", target: "pc" })).toBe(
        "empty",
      );
    });

    it("何も出していなければ undefined", () => {
      expect(tabKindOf(undefined)).toBeUndefined();
    });
  });
}
