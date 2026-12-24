// shj に送るものを、送る前にためる列。

import type { ToEditor } from "./wire.ts";

/** 続けて送るものを、1 回にまとめて送る。つながっていない間は捨てる（つながったら、最初から全部をもらう）。 */
export class SendQueue {
  private readonly post: (ms: readonly ToEditor[]) => void;
  private readonly up: () => boolean;
  private queue: ToEditor[] = [];

  /** post は、まとめたものを送る。up は、shj とつながっているか。 */
  constructor(post: (ms: readonly ToEditor[]) => void, up: () => boolean) {
    this.post = post;
    this.up = up;
  }

  readonly send = (m: ToEditor): void => {
    if (!this.up()) return;
    if (this.queue.length === 0) queueMicrotask(() => this.flush());
    this.queue.push(m);
  };

  private flush(): void {
    const ms = this.queue;
    this.queue = [];
    if (this.up()) this.post(ms);
  }
}
