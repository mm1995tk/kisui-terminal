// 今のターミナルのタブが、マシンの側で閉じられた（シェルが終わった：exit・Ctrl+D、`kisui tab close` など）あとに、
// 閉じたあとに出るタブへキーを向け直すかを決める。
// GUI の操作（サイドバーの ✕・コマンド tab.close）で閉じたときは、閉じる手順の本体が向け直す
// （features/workspaces/tabs/closing.ts の closeTermTabNow）。マシンの側で閉じたときは、一覧の知らせで記録から外れるだけで、
// 消えたターミナルの欄が持っていたキーが body に落ちたままになる。
import type { WorkspaceFocus } from "../../features/workspaces/rows.ts";
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";

/**
 * 今のキーの行き先。terminal は、ターミナルの欄（消えていく欄も含む）か、ターミナルの欄から body に落ちたもの。
 * other は、それ以外（Dialog・サイドバー・URL 欄・内蔵ブラウザのページ・SQL の入力欄など）。
 */
export type KeyPlace = "terminal" | "other";

/**
 * GUI のフォーカス（今のターミナルのタブ）が prev から next に変わったときに、キーを向け直すか。
 * 向け直すのは、prev のタブがマシンにもう無く（閉じられた）、キーがターミナルの欄にあった（terminal）ときだけ。
 * prev がまだあれば、ユーザーが移った（移る操作が向ける）。キーがほか（Dialog・サイドバー・ブラウザのタブを出しているときの
 * URL 欄やページ）にあれば、横取りしない（ブラウザのタブを出している間に、裏の最後に使ったターミナルが終わったときなど）。
 */
export function refocusAfterGone(
  prev: WorkspaceFocus | null | undefined,
  next: WorkspaceFocus | null,
  stillThere: (f: WorkspaceFocus) => boolean,
  key: KeyPlace,
): boolean {
  if (!prev) return false;
  if (next && next.target === prev.target && next.id === prev.id) return false;
  if (stillThere(prev)) return false;
  return key === "terminal";
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const f = (id: string) => ({ target: "local", id: id as WorkspaceId });
  const gone = () => false;
  const there = () => true;

  describe("refocusAfterGone", () => {
    it("今のタブがマシンで閉じられ、キーがターミナルの欄にあったら、向け直す（Ctrl+D でシェルを終えた）", () => {
      expect(refocusAfterGone(f("a"), f("b"), gone, "terminal")).toBe(true);
    });
    it("ターミナルのタブが無くなった（ブラウザのタブ・空の画面を出す）ときも、向け直す", () => {
      expect(refocusAfterGone(f("a"), null, gone, "terminal")).toBe(true);
    });
    it("前のタブがまだあれば（ユーザーが移った）、向け直さない", () => {
      expect(refocusAfterGone(f("a"), f("b"), there, "terminal")).toBe(false);
    });
    it("キーが Dialog・サイドバー・ブラウザのタブの URL 欄やページにあれば、横取りしない", () => {
      expect(refocusAfterGone(f("a"), f("b"), gone, "other")).toBe(false);
    });
    it("フォーカスが変わっていない・前が無ければ、何もしない", () => {
      expect(refocusAfterGone(f("a"), f("a"), gone, "terminal")).toBe(false);
      expect(refocusAfterGone(undefined, f("a"), gone, "terminal")).toBe(false);
      expect(refocusAfterGone(null, f("a"), gone, "terminal")).toBe(false);
    });
  });
}
