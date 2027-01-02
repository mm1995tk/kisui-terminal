// shj に送るものを、送る前にためる列。

import type { ToEditor } from "../../schema/wire.ts";

/** 人が打ったものか。 */
const typed = (m: ToEditor): boolean =>
  m.t === "key" || m.t === "keyup" || m.t === "text" || m.t === "paste";

/** 初めの attach を待って取っておく時間（ms）と、件数。 */
const EARLY_MS = 2000;
const EARLY_MAX = 64;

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
  const { expect, it } = import.meta.vitest;

  /** s.posted は、1 回ずつに送ったもの（字は中身、ほかは種類）。 */
  function setup() {
    const s = { up: true, now: 0, posted: [] as string[][] };
    const queue = new SendQueue(
      (ms) => s.posted.push(ms.map((m) => ("text" in m ? m.text : m.t))),
      () => s.up,
      () => s.now,
    );
    const type = (text: string, t: "text" | "paste" = "text") =>
      queue.send({ t, text });
    /** ts を続けて送り、送り終わるのを待つ。 */
    const send = async (...ts: ("attach" | "leave" | "close")[]) => {
      for (const t of ts) queue.send({ t });
      await Promise.resolve();
    };
    return { s, type, send };
  }

  it("続けて送ったものを、順に 1 回で送る", async () => {
    const { s, send } = setup();
    const sending = send("attach", "leave");
    expect(s.posted).toStrictEqual([]);
    await sending;
    await send("close");
    expect(s.posted).toStrictEqual([["attach", "leave"], ["close"]]);
  });

  it("つながっていない間のものと、送る前に切れたものは捨て、つながった後に送らない", async () => {
    const { s, send } = setup();
    const sending = send("leave");
    s.up = false;
    await sending;
    await send("leave");
    s.up = true;
    await send("attach");
    expect(s.posted).toStrictEqual([["attach"]]);
  });

  it("初めの attach より前に打ったものは、つながる前のものも、attach の後に送る", async () => {
    const { s, type, send } = setup();
    s.up = false;
    type("a", "paste");
    await send("leave");
    s.up = true;
    type("b");
    await send("leave");
    await send("attach", "close");
    type("c");
    await send();
    s.up = false; // つなぎ直す間のものは、画面が古いので捨てる
    type("d");
    s.up = true;
    await send("attach");
    expect(s.posted).toStrictEqual([
      ["leave"],
      ["attach", "close", "a", "b"],
      ["c"],
      ["attach"],
    ]);
  });

  it.each([
    ["長く待った", 1, EARLY_MS + 1],
    ["たくさん打った", EARLY_MAX + 1, 0],
  ])("%sら、attach の前に打ったものを全部捨てる", async (_, n, wait) => {
    const { s, type, send } = setup();
    for (let i = 0; i < n; i++) type("a");
    s.now = wait;
    type("b");
    await send("attach");
    type("c");
    await send();
    expect(s.posted).toStrictEqual([["attach"], ["c"]]);
  });
}
