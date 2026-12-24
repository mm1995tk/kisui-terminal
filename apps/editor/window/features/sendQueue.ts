// shj に送るものを、送る前にためる列。

import type { ToEditor } from "./wire.ts";

/** 人が打ったものか。 */
const typed = (m: ToEditor): boolean =>
  m.t === "key" || m.t === "keyup" || m.t === "text" || m.t === "paste";

/**
 * 続けて送るものを、1 回にまとめて送る。つながっていない間は捨てる（つながったら、最初から全部をもらう）。
 * 初めの attach を送るまでに打ったものだけは、取っておいて attach のすぐ後に送る：エディタを開いてすぐ打った字は、もうエディタに
 * 向いているのに、まだつながっていないことがある。
 */
export class SendQueue {
  private readonly post: (ms: readonly ToEditor[]) => void;
  private readonly up: () => boolean;
  private queue: ToEditor[] = [];
  /** 初めの attach より前に打ったもの。attach を送った後は undefined */
  private early?: ToEditor[] = [];

  /** post は、まとめたものを送る。up は、shj とつながっているか。 */
  constructor(post: (ms: readonly ToEditor[]) => void, up: () => boolean) {
    this.post = post;
    this.up = up;
  }

  readonly send = (m: ToEditor): void => {
    if (this.early && typed(m)) {
      this.early.push(m);
      return;
    }
    if (!this.up()) return;
    if (this.queue.length === 0) queueMicrotask(() => this.flush());
    this.queue.push(m);
  };

  private flush(): void {
    const ms = this.queue;
    this.queue = [];
    if (!this.up()) return;
    if (this.early && ms.some((m) => m.t === "attach")) {
      ms.push(...this.early);
      this.early = undefined;
    }
    this.post(ms);
  }
}
