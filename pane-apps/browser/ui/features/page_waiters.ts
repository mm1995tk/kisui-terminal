// Browser tab のページ（子の webview）ができるのを待つ人の記録（#617）。画面（pageViews）がページを作り終えた・作れなかったと知らせ、
// 作ったばかりのタブを Detached Window へ移す操作（features/workspaces/detach.ts の detachNew）が、それを待つ。Solid にも画面にも触らない。

/** 待つ人の記録を作る。 */
export function createPageWaiters() {
  /** ページを作り終えたタブの id（閉じたタブは forget で忘れる） */
  const opened = new Set<string>();
  /** ページができるのを待っている人（タブの id → 答えを返す関数） */
  const waiting = new Map<string, ((ok: boolean) => void)[]>();

  function settle(id: string, ok: boolean) {
    const ws = waiting.get(id);
    waiting.delete(id);
    for (const w of ws ?? []) w(ok);
  }

  return {
    /** タブ id のページを作り終えた。待っている人に、できたと答える。 */
    opened(id: string) {
      opened.add(id);
      settle(id, true);
    },
    /** タブ id のページを作れなかった（理由は、ページを作る側が伝える）。待っている人に、できなかったと答える。 */
    failed(id: string) {
      settle(id, false);
    },
    /**
     * タブ id のページができるのを待つ。できたら true。作れなかった・待つ間にタブが閉じられた（forget）・もうタブが無い（exists が false）
     * ときは false。先にできていれば、すぐ true。
     * ページを作るのは、画面が今出しているタブだけなので、出していないタブのページは、そのタブを出すまでできない（待ちはその間続く）。
     */
    wait(id: string, exists: boolean): Promise<boolean> {
      if (opened.has(id)) return Promise.resolve(true);
      if (!exists) return Promise.resolve(false);
      return new Promise((resolve) => {
        waiting.set(id, [...(waiting.get(id) ?? []), resolve]);
      });
    },
    /** 今あるタブの id（alive）にないタブを忘れる。そのタブのページを待っている人には、できなかったと答える。 */
    forget(alive: ReadonlySet<string>) {
      for (const id of [...opened]) if (!alive.has(id)) opened.delete(id);
      for (const id of [...waiting.keys()])
        if (!alive.has(id)) settle(id, false);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** 答えがまだ出ていないか（次の回しで見る）。 */
  const pending = async (p: Promise<boolean>): Promise<boolean> => {
    let done = false;
    void p.then(() => (done = true));
    await new Promise((r) => setTimeout(r, 0));
    return !done;
  };

  describe("ページができるのを待つ（#617）", () => {
    it("ページができたら、待っている人みんなに true を答える", async () => {
      const w = createPageWaiters();
      const a = w.wait("t1", true);
      const b = w.wait("t1", true);
      expect(await pending(a)).toBe(true);
      w.opened("t1");
      expect(await Promise.all([a, b])).toStrictEqual([true, true]);
    });

    it("ページを作れなかったら、false を答える", async () => {
      const w = createPageWaiters();
      const a = w.wait("t1", true);
      w.failed("t1");
      expect(await a).toBe(false);
    });

    it("待つ間にタブが閉じられたら（forget）、false を答える。ほかのタブの待ちは続く", async () => {
      const w = createPageWaiters();
      const a = w.wait("t1", true);
      const b = w.wait("t2", true);
      w.forget(new Set(["t2"]));
      expect(await a).toBe(false);
      expect(await pending(b)).toBe(true);
      w.opened("t2");
      expect(await b).toBe(true);
    });

    it("先にできていたタブには、すぐ true を答える。閉じて忘れたあとは、答えない", async () => {
      const w = createPageWaiters();
      w.opened("t1");
      expect(await w.wait("t1", true)).toBe(true);
      w.forget(new Set());
      expect(await w.wait("t1", false)).toBe(false);
    });

    it("もうタブが無ければ、待たずに false を答える", async () => {
      const w = createPageWaiters();
      expect(await w.wait("t1", false)).toBe(false);
    });
  });
}
