// 「コピーしました」の短い表示。画面は toast.tsx の CopiedToast、出して消す仕組みは timed_notice.ts。

/** コピーに成功したとき（write が true を返したとき）だけ「コピーしました」を出す。 */
export async function copyAndNotify(
  write: () => Promise<boolean>,
  notify: () => void,
): Promise<void> {
  if (await write()) notify();
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("copyAndNotify", () => {
    it("書けたら知らせる", async () => {
      let n = 0;
      await copyAndNotify(
        async () => true,
        () => n++,
      );
      expect(n).toBe(1);
    });

    it("書けなかったら知らせない", async () => {
      let n = 0;
      await copyAndNotify(
        async () => false,
        () => n++,
      );
      expect(n).toBe(0);
    });
  });
}
