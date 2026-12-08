// 出していないブラウザのタブのページ（子の webview）を作ってもらい、作り終えるのを待つ（#616）。
// 次の起動で Detached Window に開き直す Browser tab は、ページがあってから移す。ページは画面（BrowserArea）が作り、作り終えた・
// 作れなかったことを settle で知らせる。「一度出した」（pages.ts の viewed）ではなく、作り終えたことを見る：出しているタブでも、
// 作っている途中なら、まだページは無い。
// 画面にも Tauri にも触らない。

import type { BrowserTab } from "./tabs.ts";

/** ページを作り終えるのを待つ人。 */
export class PagePreparer {
  /** ページを作り終えたタブの id */
  private readonly made = new Set<string>();
  private readonly waiting = new Map<string, ((ok: boolean) => void)[]>();
  private readonly deps: {
    /** タブ id のページを作ってほしい（画面に頼む） */
    ask: (id: string) => void;
    /** タブ id のページを作り終えた・作れなかった（頼みを下げる） */
    settled: (id: string) => void;
    /** 待つ時間の上限（ミリ秒）。過ぎたら、作れなかったことにする */
    timeoutMs: number;
  };

  constructor(deps: PagePreparer["deps"]) {
    this.deps = deps;
  }

  /** タブ t のページを作ってもらう。作り終えたら（もうあれば、すぐ）true、作れなかった・待ちきれなければ false。 */
  prepare(t: Pick<BrowserTab, "id" | "made">): Promise<boolean> {
    if (t.made === true || this.made.has(t.id)) return Promise.resolve(true);
    const id = t.id;
    return new Promise((resolve) => {
      const timer = setTimeout(
        () => this.settle(id, false),
        this.deps.timeoutMs,
      );
      const list = this.waiting.get(id) ?? [];
      list.push((ok) => {
        clearTimeout(timer);
        resolve(ok);
      });
      this.waiting.set(id, list);
      this.deps.ask(id);
    });
  }

  /** タブ id のページを作り終えた（ok）・作れなかった。作ったわけ（出した・頼んだ）を問わず、画面が知らせる。 */
  settle(id: string, ok: boolean): void {
    if (ok) this.made.add(id);
    else this.made.delete(id);
    this.deps.settled(id);
    const list = this.waiting.get(id);
    this.waiting.delete(id);
    list?.forEach((done) => done(ok));
  }

  /** 閉じたタブを忘れる（alive は開いているタブの id）。 */
  forget(alive: ReadonlySet<string>): void {
    for (const id of [...this.made]) if (!alive.has(id)) this.made.delete(id);
  }
}
