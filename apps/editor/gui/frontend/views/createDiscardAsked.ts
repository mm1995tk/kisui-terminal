import { createEffect, on } from "solid-js";

import type { ToEditor } from "../../schema/wire.ts";
import type { AppHandlers, AppPort } from "#desktop/features/apps/port.ts";

/** 変更を捨てて閉じてよいかを kisui が聞いている間かを、shj に知らせる（その間、shj は自動で保存しない）。 */
export interface DiscardAsked {
  /** attach を送った。shj は、聞いていないと思っている */
  attached(): void;
  /**
   * この画面が外れる前に、最後に送るもの。聞き終わったことを知らせる画面がもう無いので、聞いている途中でも、終わったことにする
   * （しないと、別の Tab に移った後の shj が、自動で保存しないままになる）。聞き終わったのと外れるのが続けて起きると、send した分は
   * 送る前に捨てられるので、つないでから一度でも聞いていれば、いつも返す（2 度届いても害は無い）
   */
  last(): readonly ToEditor[];
}

/** asked が変わるたびに send で知らせる。Solid の部品の中で呼ぶ。 */
export function createDiscardAsked(
  asked: () => boolean,
  send: (m: ToEditor) => void,
): DiscardAsked {
  /** shj に、聞いていると知らせてあるか */
  let told = false;
  /** 最後の attach の後に、聞いていると一度でも知らせたか */
  let everTold = false;
  const tell = (now: boolean) => {
    if (now === told) return;
    told = now;
    everTold ||= now;
    send({ t: "discardAsked", on: now });
  };
  createEffect(on(asked, tell, { defer: true }));
  return {
    attached: () => {
      told = false;
      everTold = false;
      tell(asked());
    },
    last: () => (everTold ? [{ t: "discardAsked", on: false }] : []),
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const { createRoot, createSignal, onMount } = await import("solid-js");
  const { createConnection } = await import("./createConnection.ts");

  const ASKED = { t: "discardAsked", on: true };
  const OVER = { t: "discardAsked", on: false };

  /** shj とつないだ画面。sent は、切るまでに shj に送ったもの */
  function screen(first: boolean) {
    const sent: unknown[] = [];
    let shj!: AppHandlers;
    let up = true;
    const port: AppPort = {
      start: (h) => {
        shj = h;
        return () => (up = false);
      },
      send: (ms) => void (up && sent.push(...ms)),
    };
    const [asked, setAsked] = createSignal(first);
    const leave = createRoot((dispose) => {
      const { send, start } = createConnection(port);
      const discard = createDiscardAsked(asked, send);
      onMount(() =>
        start({ up: discard.attached, take: () => {}, last: discard.last }),
      );
      return dispose;
    });
    return { sent, setAsked, leave, attach: () => shj.onUp() };
  }
  const settle = () => new Promise(setImmediate);

  it("聞き始めたことと聞き終わったことを、shj に知らせる。つなぎ直したら、聞いている間だけ、また知らせる", async () => {
    const s = screen(false);
    s.attach();
    await settle();
    expect(s.sent).toStrictEqual([]);
    s.setAsked(true);
    await settle();
    s.attach();
    await settle();
    expect(s.sent).toStrictEqual([ASKED, ASKED]);
    s.setAsked(false);
    await settle();
    s.leave();
    expect(s.sent).toStrictEqual([ASKED, ASKED, OVER, OVER]);
  });

  it("聞き終わったすぐ後に画面が外れても、聞き終わったことが届く", async () => {
    const s = screen(true);
    s.attach();
    await settle();
    s.setAsked(false);
    s.leave();
    await settle();
    expect(s.sent).toStrictEqual([ASKED, OVER]);
  });

  it("聞いていなければ、画面が外れるときに何も送らない", async () => {
    const s = screen(false);
    s.attach();
    await settle();
    s.leave();
    expect(s.sent).toStrictEqual([]);
  });

  it("聞いている間に画面が外れたら、聞き終わったと、切る前に知らせる", async () => {
    const s = screen(true);
    s.attach();
    await settle();
    s.leave();
    s.setAsked(false);
    await settle();
    expect(s.sent).toStrictEqual([ASKED, OVER]);
  });
}
