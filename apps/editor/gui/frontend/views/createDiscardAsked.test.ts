import { expect, it } from "vitest";

import type { AppHandlers, AppPort } from "#desktop/features/apps/port.ts";

const { createRoot, createSignal, onMount } = await import("solid-js");
const { createConnection } = await import("./createConnection.ts");
const { createDiscardAsked } = await import("./createDiscardAsked.ts");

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
