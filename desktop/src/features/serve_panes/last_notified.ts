// 最後に OS の通知を出したペインを覚える（リーダーの `i g`。OS の通知を押したときと同じに、そのペインを前に出す）。
// 覚えるのは今画面にあるペインだけ。ペインがなくなったら（別のワークスペースへ移った・閉じた）忘れる。

let last: { id: symbol; focus: () => void } | undefined;

/** いま通知を出したペインを覚える。返す関数は、そのペインが無くなったときに呼ぶ（まだ最後のペインなら忘れる）。 */
export function rememberNotified(focus: () => void): () => void {
  const id = Symbol("notified");
  last = { id, focus };
  return () => {
    if (last?.id === id) last = undefined;
  };
}

/** 最後に通知を出したペインを前に出す（別のタブ・別のワークスペースのものでも）。覚えていなければ何もせず false。 */
export function focusLastNotified(): boolean {
  if (!last) return false;
  last.focus();
  return true;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("最後に通知を出したペイン", () => {
    it("覚えていなければ何もしない", () => {
      expect(focusLastNotified()).toBe(false);
    });

    it("最後に通知を出したペインを前に出す", () => {
      const calls: string[] = [];
      const forgetA = rememberNotified(() => calls.push("a"));
      const forgetB = rememberNotified(() => calls.push("b"));
      expect(focusLastNotified()).toBe(true);
      expect(calls).toStrictEqual(["b"]);
      // 古いペインが無くなっても、最後のペインは忘れない
      forgetA();
      expect(focusLastNotified()).toBe(true);
      // 最後のペインが無くなれば忘れる
      forgetB();
      expect(focusLastNotified()).toBe(false);
    });
  });
}
