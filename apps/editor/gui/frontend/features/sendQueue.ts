// shj に送るものを、送る前にためる列。

import type { ToEditor } from "../../schema/wire.ts";

/** 人が打ったものか。 */
const typed = (m: ToEditor): boolean =>
  m.t === "key" || m.t === "keyup" || m.t === "text" || m.t === "paste";

/** 初めの attach を待って取っておく時間（ms）と、件数。 */
export const EARLY_MS = 2000;
export const EARLY_MAX = 64;

/**
 * 続けて送るものを、1 回にまとめて送る。つながっていない間は捨てる（つながったら、最初から全部をもらう）。
 * 初めの attach を送るまでに打ったものだけは、取っておいて attach のすぐ後に送る：エディタを開いてすぐ打った字は、もうエディタに
 * 向いているのに、まだつながっていないことがある。長く待つか、たくさん打ったら、全部捨てる（見えないまま打ったものでファイルを
 * 変えない。一部だけを送ると、キーの意味が変わる）。
 */
export class SendQueue {
  private readonly post: (ms: readonly ToEditor[]) => void;
  private readonly up: () => boolean;
  private readonly now: () => number;
  private readonly from: number;
  private queue: ToEditor[] = [];
  /** 初めの attach を送ったか */
  private attached = false;
  /** 初めの attach より前に打ったもの。捨てたら undefined */
  private early?: ToEditor[] = [];

  /** post は、まとめたものを送る。up は、shj とつながっているか。 */
  constructor(
    post: (ms: readonly ToEditor[]) => void,
    up: () => boolean,
    now: () => number = () => performance.now(),
  ) {
    this.post = post;
    this.up = up;
    this.now = now;
    this.from = now();
  }

  readonly send = (m: ToEditor): void => {
    if (!this.attached && typed(m)) {
      const early = this.keep();
      early?.push(m);
      if (early && early.length > EARLY_MAX) this.early = undefined;
      return;
    }
    if (!this.up()) return;
    if (this.queue.length === 0) queueMicrotask(() => this.flush());
    this.queue.push(m);
  };

  /** 取っておいているもの。長く待ったら捨てて undefined。 */
  private keep(): ToEditor[] | undefined {
    if (this.now() - this.from > EARLY_MS) this.early = undefined;
    return this.early;
  }

  private flush(): void {
    const ms = this.queue;
    this.queue = [];
    if (!this.up()) return;
    if (!this.attached && ms.some((m) => m.t === "attach")) {
      ms.push(...(this.keep() ?? []));
      this.attached = true;
      this.early = undefined;
    }
    this.post(ms);
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function setup() {
    const s = { up: true, now: 0, posted: [] as string[][] };
    const { send } = new SendQueue(
      (ms) => s.posted.push(ms.map((m) => m.t)),
      () => s.up,
      () => s.now,
    );
    return { s, send };
  }

  describe("SendQueue", () => {
    it("続けて送ったものを、順に 1 回で送る", async () => {
      const { s, send } = setup();
      send({ t: "attach" });
      send({ t: "leave" });
      expect(s.posted).toStrictEqual([]);
      await Promise.resolve();
      send({ t: "close" });
      await Promise.resolve();
      expect(s.posted).toStrictEqual([["attach", "leave"], ["close"]]);
    });

    it("つながっていない間のものは捨て、つながった後に送らない", async () => {
      const { s, send } = setup();
      send({ t: "leave" });
      s.up = false; // 送る前に切れた
      send({ t: "leave" });
      await Promise.resolve();
      s.up = true;
      send({ t: "attach" });
      await Promise.resolve();
      expect(s.posted).toStrictEqual([["attach"]]);
    });

    it("初めの attach より前に打ったものは、つながる前のものも、attach の後に送る", async () => {
      const { s, send } = setup();
      s.up = false;
      send({ t: "paste", text: "a" });
      send({ t: "leave" });
      s.up = true;
      send({ t: "text", text: "b" });
      send({ t: "size" } as never);
      await Promise.resolve();
      send({ t: "attach" });
      send({ t: "focus", on: true });
      await Promise.resolve();
      send({ t: "text", text: "c" });
      await Promise.resolve();
      s.up = false; // つなぎ直す間のものは、画面が古いので捨てる
      send({ t: "text", text: "d" });
      s.up = true;
      send({ t: "attach" });
      await Promise.resolve();
      expect(s.posted).toStrictEqual([
        ["size"],
        ["attach", "focus", "paste", "text"],
        ["text"],
        ["attach"],
      ]);
    });

    it("長く待ったか、たくさん打ったら、attach の前に打ったものを全部捨てる", async () => {
      for (const [n, wait] of [
        [1, EARLY_MS + 1],
        [EARLY_MAX + 1, 0],
      ] as const) {
        const { s, send } = setup();
        for (let i = 0; i < n; i++) send({ t: "text", text: "a" });
        s.now = wait;
        send({ t: "text", text: "b" });
        send({ t: "attach" });
        await Promise.resolve();
        send({ t: "text", text: "c" });
        await Promise.resolve();
        expect(s.posted).toStrictEqual([["attach"], ["text"]]);
      }
    });
  });
}
