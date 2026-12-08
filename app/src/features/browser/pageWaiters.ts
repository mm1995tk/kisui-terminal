// Browser tab のページ（子の webview）ができるのを待つ人の記録（#617）。画面（BrowserArea）がページを作り終えた・作れなかったと知らせ、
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
