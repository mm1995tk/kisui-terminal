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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** 待っている処理（native 側への頼み・返事）が済むまで待つ。 */
  async function settle(): Promise<void> {
    for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
  }

  describe("Batcher", () => {
    it("送っている間に頼まれた分は溜めて、済んだら次の 1 回でまとめて送る。順は変えない", async () => {
      const batches: number[][] = [];
      let release: (() => void) | undefined;
      const b = new Batcher<number>(async (batch) => {
        batches.push(batch);
        await new Promise<void>((r) => (release = r));
      });
      b.push(1);
      b.push(2);
      b.push(3);
      await settle();
      // 最初の 1 つはすぐ送る。残りは、済むまで送らない（native 側への頼みは 1 つずつ）
      expect(batches).toStrictEqual([[1]]);
      release!();
      await settle();
      expect(batches).toStrictEqual([[1], [2, 3]]);
      release!();
      await settle();
      b.push(4);
      await settle();
      expect(batches).toStrictEqual([[1], [2, 3], [4]]);
    });

    it("送るのに失敗しても止まらず、失敗した分を知らせる", async () => {
      const failed: number[][] = [];
      const sent: number[][] = [];
      const b = new Batcher<number>(
        async (batch) => {
          if (batch.includes(1)) throw new Error("no");
          sent.push(batch);
        },
        (batch) => failed.push(batch),
      );
      b.push(1);
      b.push(2);
      await settle();
      expect(failed).toStrictEqual([[1]]);
      expect(sent).toStrictEqual([[2]]);
    });
  });
}
