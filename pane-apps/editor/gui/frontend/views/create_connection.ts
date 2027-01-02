import { createSignal, onCleanup, type Accessor } from "solid-js";

import type { AppPort, CloseAnswer } from "#desktop/features/apps/port.ts";
import { CloseAsk } from "../features/close_ask.ts";
import { FrameBatch } from "../features/frame_batch.ts";
import { SendQueue } from "../features/send_queue.ts";
import type { ToEditor } from "../../schema/wire.ts";
import { onNextFrame } from "./next_frame.ts";

/** 動いている shj とのやりとり。 */
export interface Connection {
  /** つながっているか */
  up: Accessor<boolean>;
  send(m: ToEditor): void;
  /** Pane を閉じる頼みを shj に回す。ready は、話せる版の shj だと分かっているか */
  askClose(ready: boolean): CloseAnswer;
  /**
   * つなぐ。呼んだ部品が外れたら切る。take は、届いたものを、1 回の描画につき 1 回までに分けて受ける。last は、切る前に最後に送るもの
   * （外れるときに send したものは、送る前に切れて届かない）
   */
  start(on: {
    up(): void;
    /** 届いたものを、描画を待たずに受けて、take に回す分を返す。無ければ、全部を take に回す */
    first?(ms: readonly unknown[]): readonly unknown[];
    take(ms: readonly unknown[]): void;
    last(): readonly ToEditor[];
  }): void;
}

/**
 * port の先の shj とやりとりする口を作る。つながっていない間に送ったものは捨てる（つながるたびに、shj から全部をもらい直す）。
 * start は、Solid の部品の中で呼ぶ（部品が外れると切る）。
 */
export function createConnection(port: AppPort): Connection {
  const [up, setUp] = createSignal(false);
  const { send } = new SendQueue((ms) => port.send(ms), up);
  const closing = new CloseAsk(() => send({ t: "close" }));
  return {
    up,
    send,
    askClose: (ready) => closing.ask(up() && ready),
    start: (on) => {
      const batch = new FrameBatch((ms) => {
        closing.reset();
        on.take(ms);
      }, onNextFrame);
      const stop = port.start({
        onUp: () => {
          setUp(true);
          on.up();
        },
        onDown: () => {
          setUp(false);
          closing.reset();
        },
        onMessages: (ms) => {
          const rest = on.first ? on.first(ms) : ms;
          if (rest.length > 0) batch.put(rest);
        },
        onExit: () => setUp(false),
      });
      onCleanup(() => {
        const last = on.last();
        if (last.length > 0) port.send(last);
        stop();
        batch.stop();
      });
    },
  };
}
