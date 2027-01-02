// 変更を捨てて閉じてよいかを kisui が聞いている間、shj は自動で保存しない。聞いている途中で画面が外れても、shj をそのままにしない。
import { createRoot, createSignal, onMount } from "solid-js";
import { expect, it } from "vitest";

import type { AppHandlers, AppPort } from "#desktop/features/apps/port.ts";
import { createConnection } from "../views/create_connection.ts";
import { createDiscardAsked } from "../views/create_discard_asked.ts";

const ASKED = { t: "discardAsked", on: true };
const OVER = { t: "discardAsked", on: false };

/** 送ったものが届くのを待つ。 */
const settle = () => new Promise(setImmediate);

/** shj とつないだ画面。first は、初めから聞いているか。sent は、切るまでに shj に届いたもの。 */
async function screen(first: boolean) {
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
  const attach = () => {
    shj.onUp();
    return settle();
  };
  await attach();
  return { sent, setAsked, leave, attach };
}

it("聞き始めたことと聞き終わったことを知らせる。つなぎ直したら、聞いている間だけ、また知らせる", async () => {
  const s = await screen(false);
  expect(s.sent).toStrictEqual([]);
  s.setAsked(true);
  await settle();
  await s.attach();
  expect(s.sent).toStrictEqual([ASKED, ASKED]);
  s.setAsked(false);
  await settle();
  s.leave();
  expect(s.sent).toStrictEqual([ASKED, ASKED, OVER, OVER]);
});

it("聞き終わったのと画面が外れるのが、どの順で続けて起きても、聞き終わったことが届く", async () => {
  const over = await screen(true);
  over.setAsked(false);
  over.leave();
  const left = await screen(true);
  left.leave();
  left.setAsked(false);
  await settle();
  expect(over.sent).toStrictEqual([ASKED, OVER]);
  expect(left.sent).toStrictEqual([ASKED, OVER]);
});

it("聞いていなければ、画面が外れるときに何も送らない", async () => {
  const s = await screen(false);
  s.leave();
  expect(s.sent).toStrictEqual([]);
});
