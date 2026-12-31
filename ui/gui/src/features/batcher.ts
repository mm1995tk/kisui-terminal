// native 側への頼みを、順を保ってまとめて送る。Detached Window の中継（タブの並び・ターミナル・DB）が使う。

/**
 * 順を保って、まとめて送る。送っている間に頼まれた分は溜めて、済んだら次の 1 回で送る（1 つずつ別々に送ると、届く順が
 * 入れ替わりうる。1 つずつ待つと、溜まった分だけ遅れる）。send が失敗しても止まらない（失敗した分は failed に渡す）。
 */
export class Batcher<M> {
  private readonly send: (batch: M[]) => Promise<void>;
  private readonly failed: (batch: M[], e: unknown) => void;
  private queue: M[] = [];
  private sending = false;

  constructor(
    send: (batch: M[]) => Promise<void>,
    failed: (batch: M[], e: unknown) => void = () => {},
  ) {
    this.send = send;
    this.failed = failed;
  }

  push(m: M): void {
    this.queue.push(m);
    if (!this.sending) void this.drain();
  }

  private async drain(): Promise<void> {
    this.sending = true;
    try {
      while (this.queue.length > 0) {
        const batch = this.queue;
        this.queue = [];
        try {
          await this.send(batch);
        } catch (e) {
          this.failed(batch, e);
        }
      }
    } finally {
      this.sending = false;
    }
  }
}
